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
	"strings"
	"time"
)

const historyVersion = 1

var errGameNotFound = apperr.New(apperr.KindNotFound, "game not found")

type GameServiceInterface interface {
	ImportHistory(ctx context.Context, userID int64, history *History) (*ImportResult, error)
	ListPlaythroughs(ctx context.Context, userID int64) ([]Playthrough, error)
	GetStats(ctx context.Context, userID int64) (*StatsResponse, error)
	GetGame(ctx context.Context, userID, gameID int64) (*Details, error)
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
	}
	if row.ParentName.Valid {
		p.ParentName = &row.ParentName.String
	}
	if row.Score.Valid {
		p.Score = &row.Score.Int16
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
func toRuns(rows []database.ListGameRunsRow) (runs []Run, lastScore *int16) {
	runs = make([]Run, len(rows))
	for i, row := range rows {
		run := Run{
			ID:       row.ID,
			Platform: Platform(row.Platform),
			Status:   Status(row.Status),
			EndedOn:  row.EndedOn.Format(time.DateOnly),
		}
		if row.Label.Valid {
			run.Label = &row.Label.String
		}
		if i > 0 {
			days := int(row.EndedOn.Sub(rows[i-1].EndedOn).Hours() / 24)
			run.DaysSinceLast = &days
		}
		if row.Score.Valid {
			run.Score = &row.Score.Int16
			if lastScore != nil {
				change := *run.Score - *lastScore
				run.ScoreChange = &change
			}
			lastScore = run.Score
		}
		runs[i] = run
	}
	return runs, lastScore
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
	case row.IsDlc:
		stats.DLCs += total
	default:
		stats.Games += total
	}

	stats.Played += total
	if row.Score.Valid {
		stats.Scores[row.Score.Int16-minScore] += total
	}
}

func setRates(stats *Stats) {
	if entries := stats.Played + stats.Unfinished; entries > 0 {
		stats.CompletionRate = float64(stats.Played) / float64(entries)
		stats.BailRate = float64(stats.Unfinished) / float64(entries)
	}

	var scored, sum int
	for i, count := range stats.Scores {
		scored += count
		sum += (i + minScore) * count
	}
	if scored > 0 {
		average := float64(sum) / float64(scored)
		stats.AverageScore = &average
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
		return nil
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
			var score int16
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
	names := make(map[string]bool, len(history.Games))
	for _, g := range history.Games {
		name := strings.ToLower(g.Name)
		if g.Key == "" || g.Name == "" {
			return fmt.Errorf("game %q has no key or no name", g.Key+g.Name)
		}
		if _, ok := typeByKey[g.Key]; ok || names[name] {
			return fmt.Errorf("game %q is in the file twice", g.Name)
		}
		typeByKey[g.Key] = g.Type
		names[name] = true
	}

	playthroughs := make(map[string]bool)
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
			if p.ID == "" || playthroughs[p.ID] {
				return fmt.Errorf("game %q has a playthrough with a missing or repeated id %q", g.Name, p.ID)
			}
			playthroughs[p.ID] = true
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
	if _, err := time.Parse(time.DateOnly, p.Date); err != nil {
		return fmt.Errorf("bad date %q", p.Date)
	}
	if p.Score != nil && (*p.Score < minScore || *p.Score > maxScore) {
		return fmt.Errorf("score %d is not between %d and %d", *p.Score, minScore, maxScore)
	}
	return nil
}
