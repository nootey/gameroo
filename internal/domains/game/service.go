package game

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gameroo/internal/apperr"
	"gameroo/internal/database"
	"gameroo/internal/igdb"
	"gameroo/internal/utils"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	historyVersion = 1
	// The local date can be ahead of UTC by this much, so "tomorrow" can be valid.
	maxTimeZone = 14 * time.Hour
)

var (
	errGameNotFound        = apperr.New(apperr.KindNotFound, "game not found")
	errPlaythroughNotFound = apperr.New(apperr.KindNotFound, "playthrough not found")
	errNameTaken           = apperr.New(apperr.KindConflict, "you already have a game with this name")
	errHasDLCs             = apperr.New(apperr.KindConflict, "this game has DLCs, delete them first")
	errBaseWithDLCs        = apperr.New(apperr.KindValidation, "this game has DLCs, so it cannot be a DLC")
	errInvalidBaseGame     = apperr.New(apperr.KindValidation, "the base game must be one of your games and not a DLC")
	errBaseWithDemos       = apperr.New(apperr.KindValidation, "this game has demo runs, so it cannot be a DLC")
	errDemoOfDLC           = apperr.New(apperr.KindValidation, "a DLC cannot have a demo run")
	errDemoStatus          = apperr.New(apperr.KindValidation, "a demo run must be completed or dropped")
)

type GameServiceInterface interface {
	ImportHistory(ctx context.Context, userID int64, history *History) (*ImportResult, error)
	ListPlaythroughs(ctx context.Context, userID int64) ([]Playthrough, error)
	GetStats(ctx context.Context, userID int64) (*StatsResponse, error)
	GetGame(ctx context.Context, userID, gameID int64) (*Details, error)
	ListGames(ctx context.Context, userID int64) ([]Game, error)
	CreateGame(ctx context.Context, userID int64, req GameRequest) (int64, error)
	UpdateGame(ctx context.Context, userID, gameID int64, req GameRequest) error
	DeleteGame(ctx context.Context, userID, gameID int64) error
	CreatePlaythrough(ctx context.Context, userID, gameID int64, req PlaythroughRequest) error
	UpdatePlaythrough(ctx context.Context, userID, playthroughID int64, req PlaythroughRequest) error
	DeletePlaythrough(ctx context.Context, userID, playthroughID int64) error
}

var _ GameServiceInterface = (*GameService)(nil)

type GameService struct {
	db      *sql.DB
	queries *database.Queries
}

func NewGameService(db *sql.DB, queries *database.Queries) *GameService {
	return &GameService{
		db:      db,
		queries: queries,
	}
}

// ListPlaythroughs returns the full history, newest first. One person's history is small, so it has no pages and the
// client can search and sort all of it.
func (s *GameService) ListPlaythroughs(ctx context.Context, userID int64) ([]Playthrough, error) {
	rows, err := s.queries.ListPlaythroughs(ctx, userID)
	if err != nil {
		return nil, err
	}

	playthroughs := make([]Playthrough, len(rows))
	for i, row := range rows {
		playthroughs[i] = toPlaythrough(row)
	}
	return playthroughs, nil
}

func toPlaythrough(row database.ListPlaythroughsRow) Playthrough {
	p := Playthrough{
		ID:       row.ID,
		GameID:   row.GameID,
		Name:     row.Name,
		Platform: Platform(row.Platform),
		Status:   Status(row.Status),
		EndedOn:  row.EndedOn.Format(time.DateOnly),
		IsDemo:   row.IsDemo,
	}
	if row.ParentName.Valid {
		p.ParentName = &row.ParentName.String
	}
	if row.Score.Valid {
		p.Score = &row.Score.Float64
	}
	if row.Label.Valid {
		p.Label = &row.Label.String
	}
	p.CoverURL = toCoverURL(row.CoverID)
	return p
}

func toCoverURL(coverID sql.NullString) *string {
	if !coverID.Valid {
		return nil
	}
	address := igdb.CoverURL(coverID.String)
	return &address
}

func (s *GameService) GetGame(ctx context.Context, userID, gameID int64) (*Details, error) {
	row, err := s.queries.GetGame(ctx, database.GetGameParams{ID: gameID, UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errGameNotFound
	}
	if err != nil {
		return nil, err
	}
	runs, err := s.queries.ListGameRuns(ctx, gameID)
	if err != nil {
		return nil, err
	}
	dlcs, err := s.queries.ListGameDLCs(ctx, sql.NullInt64{Int64: gameID, Valid: true})
	if err != nil {
		return nil, err
	}

	details := toDetails(row)
	details.Runs, details.Score = toRuns(runs)
	for _, dlc := range dlcs {
		details.DLCs = append(details.DLCs, GameRef{ID: dlc.ID, Name: dlc.Name})
	}
	return details, nil
}

func toDetails(row database.GetGameRow) *Details {
	details := &Details{
		ID:       row.ID,
		Name:     row.Name,
		DLCs:     []GameRef{},
		CoverURL: toCoverURL(row.CoverID),
	}
	if row.ParentID.Valid {
		details.Parent = &GameRef{ID: row.ParentID.Int64, Name: row.ParentName.String}
	}
	if row.Url.Valid {
		details.URL = &row.Url.String
	}
	if row.Summary.Valid {
		details.Summary = &row.Summary.String
	}
	if row.ReleasedOn.Valid {
		date := row.ReleasedOn.Time.Format(time.DateOnly)
		details.ReleasedOn = &date
	}
	if row.CriticScore.Valid {
		details.Critics = &Rating{Score: row.CriticScore.Float64, Count: row.CriticCount}
	}
	if row.UserScore.Valid {
		details.Players = &Rating{Score: row.UserScore.Float64, Count: row.UserCount}
	}
	return details
}

// toRuns also returns the score of the last run that has one.
func toRuns(rows []database.ListGameRunsRow) (runs []Run, lastScore *float64) {
	runs = make([]Run, len(rows))
	for i, row := range rows {
		run := Run{
			ID:       row.ID,
			Platform: Platform(row.Platform),
			Status:   Status(row.Status),
			EndedOn:  row.EndedOn.Format(time.DateOnly),
			IsDemo:   row.IsDemo,
		}
		if row.Label.Valid {
			run.Label = &row.Label.String
		}
		if i > 0 {
			days := int(row.EndedOn.Sub(rows[i-1].EndedOn).Hours() / 24)
			run.DaysSinceLast = &days
		}
		if row.Score.Valid {
			run.Score = &row.Score.Float64
			if lastScore != nil {
				change := math.Round((*run.Score-*lastScore)*10) / 10
				run.ScoreChange = &change
			}
			lastScore = run.Score
		}
		runs[i] = run
	}
	return runs, lastScore
}

// ListGames returns all games and DLCs by name, also those with no runs.
func (s *GameService) ListGames(ctx context.Context, userID int64) ([]Game, error) {
	rows, err := s.queries.ListGames(ctx, userID)
	if err != nil {
		return nil, err
	}

	games := make([]Game, len(rows))
	for i, row := range rows {
		games[i] = Game{ID: row.ID, Name: row.Name}
		if row.ParentID.Valid {
			games[i].ParentID = &row.ParentID.Int64
		}
	}
	return games, nil
}

func (s *GameService) CreateGame(ctx context.Context, userID int64, req GameRequest) (int64, error) {
	name, err := validateName(req.Name)
	if err != nil {
		return 0, err
	}
	parentID, err := s.findBaseGame(ctx, userID, req.ParentID)
	if err != nil {
		return 0, err
	}

	id, err := s.queries.CreateGame(ctx, database.CreateGameParams{UserID: userID, ParentID: parentID, Name: name})
	if utils.IsUniqueViolation(err) {
		return 0, errNameTaken
	}
	return id, err
}

// UpdateGame drops the IGDB details when the name or the base game changes, because the match can be wrong then. The
// next sync finds them again.
func (s *GameService) UpdateGame(ctx context.Context, userID, gameID int64, req GameRequest) error {
	name, err := validateName(req.Name)
	if err != nil {
		return err
	}
	current, err := s.queries.GetGame(ctx, database.GetGameParams{ID: gameID, UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return errGameNotFound
	}
	if err != nil {
		return err
	}
	parentID, err := s.findBaseGame(ctx, userID, req.ParentID)
	if err != nil {
		return err
	}
	if parentID.Valid {
		if parentID.Int64 == gameID {
			return errInvalidBaseGame
		}
		dlcs, err := s.queries.ListGameDLCs(ctx, sql.NullInt64{Int64: gameID, Valid: true})
		if err != nil {
			return err
		}
		if len(dlcs) > 0 {
			return errBaseWithDLCs
		}
		runs, err := s.queries.ListGameRuns(ctx, gameID)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(runs, func(run database.ListGameRunsRow) bool { return run.IsDemo }) {
			return errBaseWithDemos
		}
	}

	err = utils.InTx(ctx, s.db, func(tx *sql.Tx) error {
		q := s.queries.WithTx(tx)
		params := database.UpdateGameParams{ID: gameID, UserID: userID, Name: name, ParentID: parentID}
		if err := q.UpdateGame(ctx, params); err != nil {
			return err
		}
		if name == current.Name && parentID == current.ParentID {
			return nil
		}
		return q.DeleteGameDetails(ctx, []int64{gameID})
	})
	if utils.IsUniqueViolation(err) {
		return errNameTaken
	}
	return err
}

// DeleteGame also deletes the runs of the game. It does not delete a game that still has DLCs.
func (s *GameService) DeleteGame(ctx context.Context, userID, gameID int64) error {
	deleted, err := s.queries.DeleteGame(ctx, database.DeleteGameParams{ID: gameID, UserID: userID})
	if utils.IsForeignKeyViolation(err) {
		return errHasDLCs
	}
	if err != nil {
		return err
	}
	if deleted == 0 {
		return errGameNotFound
	}
	return nil
}

// findBaseGame checks that the parent is a game of this user and not a DLC. No parent gives no value.
func (s *GameService) findBaseGame(ctx context.Context, userID int64, parentID *int64) (sql.NullInt64, error) {
	if parentID == nil {
		return sql.NullInt64{}, nil
	}
	parent, err := s.queries.GetGame(ctx, database.GetGameParams{ID: *parentID, UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return sql.NullInt64{}, errInvalidBaseGame
	}
	if err != nil {
		return sql.NullInt64{}, err
	}
	if parent.ParentID.Valid {
		return sql.NullInt64{}, errInvalidBaseGame
	}
	return sql.NullInt64{Int64: parent.ID, Valid: true}, nil
}

func (s *GameService) CreatePlaythrough(ctx context.Context, userID, gameID int64, req PlaythroughRequest) error {
	run, err := toRunParams(req)
	if err != nil {
		return err
	}
	if err := s.checkDemo(ctx, userID, gameID, req); err != nil {
		return err
	}

	return s.changeRuns(ctx, gameID, errGameNotFound, func(q *database.Queries) (int64, error) {
		return q.CreatePlaythrough(ctx, database.CreatePlaythroughParams{
			GameID: gameID, UserID: userID, Platform: run.Platform, Status: run.Status,
			EndedOn: run.EndedOn, Score: run.Score, Label: run.Label, IsDemo: run.IsDemo,
		})
	})
}

func (s *GameService) UpdatePlaythrough(ctx context.Context, userID, playthroughID int64, req PlaythroughRequest) error {
	params, err := toRunParams(req)
	if err != nil {
		return err
	}
	params.ID, params.UserID = playthroughID, userID
	gameID, err := s.findGameOfRun(ctx, userID, playthroughID)
	if err != nil {
		return err
	}
	if err := s.checkDemo(ctx, userID, gameID, req); err != nil {
		return err
	}

	return s.changeRuns(ctx, gameID, errPlaythroughNotFound, func(q *database.Queries) (int64, error) {
		return q.UpdatePlaythrough(ctx, params)
	})
}

func (s *GameService) DeletePlaythrough(ctx context.Context, userID, playthroughID int64) error {
	gameID, err := s.findGameOfRun(ctx, userID, playthroughID)
	if err != nil {
		return err
	}

	return s.changeRuns(ctx, gameID, errPlaythroughNotFound, func(q *database.Queries) (int64, error) {
		return q.DeletePlaythrough(ctx, database.DeletePlaythroughParams{ID: playthroughID, UserID: userID})
	})
}

// checkDemo stops a demo run of a DLC.
func (s *GameService) checkDemo(ctx context.Context, userID, gameID int64, req PlaythroughRequest) error {
	if !req.IsDemo {
		return nil
	}
	game, err := s.queries.GetGame(ctx, database.GetGameParams{ID: gameID, UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return errGameNotFound
	}
	if err != nil {
		return err
	}
	if game.ParentID.Valid {
		return errDemoOfDLC
	}
	return nil
}

func (s *GameService) findGameOfRun(ctx context.Context, userID, playthroughID int64) (int64, error) {
	gameID, err := s.queries.GetPlaythroughGame(ctx, database.GetPlaythroughGameParams{ID: playthroughID, UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errPlaythroughNotFound
	}
	return gameID, err
}

// changeRuns drops the IGDB details when the first day of play changes, because it picks between versions with the same
// name. A change of no rows gives the notFound error.
func (s *GameService) changeRuns(
	ctx context.Context, gameID int64, notFound error, change func(q *database.Queries) (int64, error),
) error {
	before, err := s.queries.ListGameRuns(ctx, gameID)
	if err != nil {
		return err
	}

	return utils.InTx(ctx, s.db, func(tx *sql.Tx) error {
		q := s.queries.WithTx(tx)
		changed, err := change(q)
		if err != nil {
			return err
		}
		if changed == 0 {
			return notFound
		}
		after, err := q.ListGameRuns(ctx, gameID)
		if err != nil {
			return err
		}
		if firstPlayed(before).Equal(firstPlayed(after)) {
			return nil
		}
		return q.DeleteGameDetails(ctx, []int64{gameID})
	})
}

// firstPlayed takes runs with the oldest first. It returns the zero time when there are none.
func firstPlayed(runs []database.ListGameRunsRow) time.Time {
	if len(runs) == 0 {
		return time.Time{}
	}
	return runs[0].EndedOn
}

// toRunParams checks the request and returns its values, with no IDs.
func toRunParams(req PlaythroughRequest) (database.UpdatePlaythroughParams, error) {
	var params database.UpdatePlaythroughParams

	run := HistoryPlaythrough{Platform: req.Platform, Status: req.Status, Date: req.EndedOn, Score: req.Score}
	if err := validatePlaythrough(run); err != nil {
		return params, apperr.New(apperr.KindValidation, err.Error())
	}
	if req.IsDemo && !req.Status.ValidForDemo() {
		return params, errDemoStatus
	}
	label := strings.TrimSpace(req.Label)
	if utf8.RuneCountInString(label) > maxLabelLength {
		return params, apperr.New(apperr.KindValidation, fmt.Sprintf("the note must have at most %d characters", maxLabelLength))
	}
	date, err := time.Parse(time.DateOnly, req.EndedOn)
	if err != nil {
		return params, err
	}

	params.Platform = string(req.Platform)
	params.Status = string(req.Status)
	params.EndedOn = date
	params.IsDemo = req.IsDemo
	params.Label = sql.NullString{String: label, Valid: label != ""}
	if req.Score != nil {
		params.Score = sql.NullFloat64{Float64: *req.Score, Valid: true}
	}
	return params, nil
}

func validateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.New(apperr.KindValidation, "the name is required")
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", apperr.New(apperr.KindValidation, fmt.Sprintf("the name must have at most %d characters", maxNameLength))
	}
	return name, nil
}

// GetStats returns the stats for all time and for each year, oldest first.
func (s *GameService) GetStats(ctx context.Context, userID int64) (*StatsResponse, error) {
	rows, err := s.queries.CountPlaythroughs(ctx, userID)
	if err != nil {
		return nil, err
	}

	stats := &StatsResponse{Years: []YearStats{}}
	for _, row := range rows {
		last := len(stats.Years) - 1
		if last < 0 || stats.Years[last].Year != int(row.Year) {
			stats.Years = append(stats.Years, YearStats{Year: int(row.Year)})
			last++
		}
		addCount(&stats.Total, row)
		addCount(&stats.Years[last].Stats, row)
	}

	setRates(&stats.Total)
	for i := range stats.Years {
		setRates(&stats.Years[i].Stats)
	}
	return stats, nil
}

func addCount(stats *Stats, row database.CountPlaythroughsRow) {
	total := int(row.Total)
	switch status := Status(row.Status); {
	case status == StatusPaused || status == StatusDropped:
		stats.Unfinished += total
		return
	case status == StatusReplayed:
		stats.Replays += total
	case row.IsDemo:
		stats.Demos += total
	case row.IsDlc:
		stats.DLCs += total
	default:
		stats.Games += total
	}

	stats.Played += total
	if row.Score.Valid {
		stats.Scores[int(row.Score.Float64)-minScore] += total
		// This is the sum for now. setRates divides it.
		if stats.AverageScore == nil {
			stats.AverageScore = new(float64)
		}
		*stats.AverageScore += row.Score.Float64 * float64(total)
	}
}

func setRates(stats *Stats) {
	if entries := stats.Played + stats.Unfinished; entries > 0 {
		stats.CompletionRate = float64(stats.Played) / float64(entries)
		stats.BailRate = float64(stats.Unfinished) / float64(entries)
	}

	if stats.AverageScore != nil {
		scored := 0
		for _, count := range stats.Scores {
			scored += count
		}
		*stats.AverageScore /= float64(scored)
	}
}

// ImportHistory adds the games and playthroughs that the user does not have yet. It never changes existing rows, so a
// second import of the same file adds nothing.
func (s *GameService) ImportHistory(ctx context.Context, userID int64, history *History) (*ImportResult, error) {
	if err := validateHistory(history); err != nil {
		return nil, fmt.Errorf("invalid history: %w", err)
	}

	names, err := s.queries.ListGameNames(ctx, userID)
	if err != nil {
		return nil, err
	}
	imported, err := s.queries.ListImportedPlaythroughs(ctx, userID)
	if err != nil {
		return nil, err
	}

	idByName := make(map[string]int64, len(names))
	for _, row := range names {
		idByName[strings.ToLower(row.Name)] = row.ID
	}
	gameByImportID := make(map[string]int64, len(imported))
	for _, row := range imported {
		gameByImportID[row.ImportID] = row.GameID
	}

	idByKey := make(map[string]int64, len(history.Games))
	var newGames, newDLCs []HistoryGame
	for _, g := range history.Games {
		if id, ok := findGame(g, gameByImportID, idByName); ok {
			idByKey[g.Key] = id
			continue
		}
		if g.Type == TypeDLC {
			newDLCs = append(newDLCs, g)
		} else {
			newGames = append(newGames, g)
		}
	}

	result := &ImportResult{Games: len(newGames), DLCs: len(newDLCs)}
	err = utils.InTx(ctx, s.db, func(tx *sql.Tx) error {
		q := s.queries.WithTx(tx)

		if err := createGames(ctx, q, userID, newGames, idByKey); err != nil {
			return err
		}
		if err := createDLCs(ctx, q, userID, newDLCs, idByKey); err != nil {
			return err
		}

		params, skipped, err := playthroughParams(history, idByKey, gameByImportID)
		if err != nil {
			return err
		}
		added, err := q.ImportPlaythroughs(ctx, params)
		if err != nil {
			return err
		}
		result.Playthroughs = int(added)
		result.SkippedPlaythroughs = skipped
		// New runs can change the first day of play.
		return q.DeleteGameDetails(ctx, params.GameIds)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// findGame looks at the imported playthroughs first, so a game that the user renamed is still found.
func findGame(g HistoryGame, gameByImportID, idByName map[string]int64) (int64, bool) {
	for _, p := range g.Playthroughs {
		if id, ok := gameByImportID[p.ID]; ok {
			return id, true
		}
	}
	id, ok := idByName[strings.ToLower(g.Name)]
	return id, ok
}

func createGames(ctx context.Context, q *database.Queries, userID int64, games []HistoryGame, idByKey map[string]int64) error {
	params := database.CreateGamesParams{UserID: userID}
	keyByName := make(map[string]string, len(games))
	for _, g := range games {
		params.Names = append(params.Names, g.Name)
		keyByName[g.Name] = g.Key
	}

	rows, err := q.CreateGames(ctx, params)
	if err != nil {
		return err
	}
	for _, row := range rows {
		idByKey[keyByName[row.Name]] = row.ID
	}
	return nil
}

func createDLCs(ctx context.Context, q *database.Queries, userID int64, dlcs []HistoryGame, idByKey map[string]int64) error {
	params := database.CreateDLCsParams{UserID: userID}
	keyByName := make(map[string]string, len(dlcs))
	for _, g := range dlcs {
		params.ParentIds = append(params.ParentIds, idByKey[g.Parent])
		params.Names = append(params.Names, g.Name)
		keyByName[g.Name] = g.Key
	}

	rows, err := q.CreateDLCs(ctx, params)
	if err != nil {
		return err
	}
	for _, row := range rows {
		idByKey[keyByName[row.Name]] = row.ID
	}
	return nil
}

func playthroughParams(
	history *History, idByKey, gameByImportID map[string]int64,
) (params database.ImportPlaythroughsParams, skipped int, err error) {
	for _, g := range history.Games {
		for _, p := range g.Playthroughs {
			if _, ok := gameByImportID[p.ID]; ok {
				skipped++
				continue
			}
			date, err := time.Parse(time.DateOnly, p.Date)
			if err != nil {
				return params, 0, err
			}
			var score float64
			if p.Score != nil {
				score = *p.Score
			}
			params.GameIds = append(params.GameIds, idByKey[g.Key])
			params.ImportIds = append(params.ImportIds, p.ID)
			params.Platforms = append(params.Platforms, string(p.Platform))
			params.Statuses = append(params.Statuses, string(p.Status))
			params.Dates = append(params.Dates, date)
			params.Scores = append(params.Scores, score)
			params.Labels = append(params.Labels, p.Label)
		}
	}
	return params, skipped, nil
}

func validateHistory(history *History) error {
	if history.Version != historyVersion {
		return fmt.Errorf("version %d is not supported", history.Version)
	}
	if len(history.Games) == 0 {
		return errors.New("no games")
	}

	typeByKey := make(map[string]Type, len(history.Games))
	names := make(map[string]struct{}, len(history.Games))
	for _, g := range history.Games {
		name := strings.ToLower(g.Name)
		if g.Key == "" || g.Name == "" {
			return fmt.Errorf("game %q has no key or no name", g.Key+g.Name)
		}
		_, sameKey := typeByKey[g.Key]
		_, sameName := names[name]
		if sameKey || sameName {
			return fmt.Errorf("game %q is in the file twice", g.Name)
		}
		typeByKey[g.Key] = g.Type
		names[name] = struct{}{}
	}

	playthroughs := make(map[string]struct{})
	for _, g := range history.Games {
		switch g.Type {
		case TypeGame:
			if g.Parent != "" {
				return fmt.Errorf("game %q has a parent", g.Name)
			}
		case TypeDLC:
			if typeByKey[g.Parent] != TypeGame {
				return fmt.Errorf("DLC %q has no game", g.Name)
			}
		default:
			return fmt.Errorf("game %q has an unknown type %q", g.Name, g.Type)
		}
		for _, p := range g.Playthroughs {
			if _, ok := playthroughs[p.ID]; ok || p.ID == "" {
				return fmt.Errorf("game %q has a playthrough with a missing or repeated id %q", g.Name, p.ID)
			}
			playthroughs[p.ID] = struct{}{}
			if err := validatePlaythrough(p); err != nil {
				return fmt.Errorf("game %q: %w", g.Name, err)
			}
		}
	}
	return nil
}

func validatePlaythrough(p HistoryPlaythrough) error {
	if !p.Platform.Valid() {
		return fmt.Errorf("unknown platform %q", p.Platform)
	}
	if !p.Status.Valid() {
		return fmt.Errorf("unknown status %q", p.Status)
	}
	date, err := time.Parse(time.DateOnly, p.Date)
	if err != nil {
		return fmt.Errorf("bad date %q", p.Date)
	}
	if date.After(time.Now().Add(maxTimeZone)) {
		return fmt.Errorf("date %q is in the future", p.Date)
	}
	if p.Score != nil {
		if *p.Score < minScore || *p.Score > maxScore {
			return fmt.Errorf("score %g is not between %d and %d", *p.Score, minScore, maxScore)
		}
		if *p.Score != math.Round(*p.Score*10)/10 {
			return fmt.Errorf("score %g has more than one decimal", *p.Score)
		}
	}
	return nil
}
