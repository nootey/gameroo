package game

import (
	"context"
	"database/sql"
	"gameroo/internal/database"
	"gameroo/internal/igdb"
	"time"

	"go.uber.org/zap"
)

const (
	syncInterval = 10 * time.Minute
	batchSize    = 25
	// IGDB ratings go to 100 and the scores here go to 10.
	ratingScale = 10
)

// DetailsSync is a background service. It gets covers and ratings for new games, and gets them again after a day.
type DetailsSync struct {
	queries *database.Queries
	igdb    igdb.IGDBInterface
	logger  *zap.Logger
}

func NewDetailsSync(queries *database.Queries, client igdb.IGDBInterface, logger *zap.Logger) *DetailsSync {
	return &DetailsSync{
		queries: queries,
		igdb:    client,
		logger:  logger,
	}
}

func (s *DetailsSync) Name() string {
	return "game-details-sync"
}

// Run never returns an error, because that would stop the app. A failed sync starts again at the next turn.
func (s *DetailsSync) Run(ctx context.Context) error {
	ticker := time.NewTicker(syncInterval)
	defer ticker.Stop()

	for {
		if err := s.Sync(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to sync game details", zap.Error(err))
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// Sync handles each game that is due once. A game that fails stays due for the next sync. When all games of a batch
// fail, the cause is not one bad game, so it stops.
func (s *DetailsSync) Sync(ctx context.Context) error {
	lastID := int64(0)
	for {
		games, err := s.queries.ListGamesToSync(ctx, database.ListGamesToSyncParams{AfterID: lastID, BatchSize: batchSize})
		if err != nil {
			return err
		}
		if len(games) == 0 {
			return nil
		}
		lastID = games[len(games)-1].ID

		if err := s.syncBatch(ctx, games); err != nil {
			return err
		}
	}
}

func (s *DetailsSync) syncBatch(ctx context.Context, games []database.ListGamesToSyncRow) error {
	known, knownErr := s.knownGames(ctx, games)

	var lastErr error
	failed := 0
	for i, game := range games {
		var err error
		if knownErr != nil {
			// One bad game can fail the request for all, so ask for each one.
			known, err = s.knownGames(ctx, games[i:i+1])
		}
		if err == nil {
			err = s.syncGame(ctx, game, known)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			s.logger.Warn("skipped a game in the details sync", zap.Int64("game_id", game.ID), zap.Error(err))
			lastErr = err
			failed++
		}
	}
	if failed == len(games) {
		return lastErr
	}
	s.logger.Info("synced game details", zap.Int("games", len(games)-failed), zap.Int("skipped", failed))
	return nil
}

func (s *DetailsSync) syncGame(ctx context.Context, game database.ListGamesToSyncRow, known map[int64]igdb.Game) error {
	match, ok := known[game.IgdbID.Int64]
	if !ok {
		var err error
		match, err = s.search(ctx, igdb.Query{Name: game.Name, IsDLC: game.IsDlc, FirstPlayed: game.FirstPlayed})
		if err != nil {
			return err
		}
	}
	return s.queries.SaveGameDetails(ctx, toDetailsParams(game.ID, match))
}

// search returns an empty game when IGDB has no match.
func (s *DetailsSync) search(ctx context.Context, query igdb.Query) (igdb.Game, error) {
	for _, term := range query.SearchTerms() {
		found, err := s.igdb.SearchGames(ctx, term)
		if err != nil {
			return igdb.Game{}, err
		}
		if best := igdb.BestMatch(query, found); best != nil {
			return *best, nil
		}
	}
	return igdb.Game{}, nil
}

// knownGames gets all games that already have a match in one request.
func (s *DetailsSync) knownGames(ctx context.Context, games []database.ListGamesToSyncRow) (map[int64]igdb.Game, error) {
	var ids []int64
	for _, game := range games {
		if game.IgdbID.Valid {
			ids = append(ids, game.IgdbID.Int64)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}

	found, err := s.igdb.GamesByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	known := make(map[int64]igdb.Game, len(found))
	for _, game := range found {
		known[game.ID] = game
	}
	return known, nil
}

func toDetailsParams(gameID int64, match igdb.Game) database.SaveGameDetailsParams {
	releaseDate := match.ReleaseDate()
	return database.SaveGameDetailsParams{
		GameID:      gameID,
		IgdbID:      match.ID,
		Url:         match.URL,
		CoverID:     match.Cover.ImageID,
		Summary:     match.Summary,
		ReleasedOn:  sql.NullTime{Time: releaseDate, Valid: !releaseDate.IsZero()},
		CriticScore: match.AggregatedRating / ratingScale,
		CriticCount: match.AggregatedRatingCount,
		UserScore:   match.Rating / ratingScale,
		UserCount:   match.RatingCount,
	}
}
