package game

import (
	"context"
	"gameroo/internal/database"
	"gameroo/internal/igdb"
	"time"

	"go.uber.org/zap"
)

const (
	syncInterval = 10 * time.Minute
	// Results are saved after each batch, so a stop in the middle loses little.
	syncBatch = 25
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

// Sync handles all games that are due.
func (s *DetailsSync) Sync(ctx context.Context) error {
	for {
		games, err := s.queries.ListGamesToSync(ctx, syncBatch)
		if err != nil {
			return err
		}
		if len(games) == 0 {
			return nil
		}

		details, err := s.findDetails(ctx, games)
		if err != nil {
			return err
		}
		if err := s.queries.SaveGameDetails(ctx, details); err != nil {
			return err
		}
		s.logger.Info("synced game details", zap.Int("games", len(games)))
	}
}

func (s *DetailsSync) findDetails(ctx context.Context, games []database.ListGamesToSyncRow) (database.SaveGameDetailsParams, error) {
	var params database.SaveGameDetailsParams

	known, err := s.knownGames(ctx, games)
	if err != nil {
		return params, err
	}

	for _, game := range games {
		match, ok := known[game.IgdbID.Int64]
		if !ok {
			match, err = s.search(ctx, igdb.Query{Name: game.Name, IsDLC: game.IsDlc, FirstPlayed: game.FirstPlayed})
			if err != nil {
				return params, err
			}
		}
		addDetails(&params, game.ID, match)
	}
	return params, nil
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

func addDetails(params *database.SaveGameDetailsParams, gameID int64, match igdb.Game) {
	releaseDate := ""
	if date := match.ReleaseDate(); !date.IsZero() {
		releaseDate = date.Format(time.DateOnly)
	}

	params.GameIds = append(params.GameIds, gameID)
	params.IgdbIds = append(params.IgdbIds, match.ID)
	params.Urls = append(params.Urls, match.URL)
	params.CoverIds = append(params.CoverIds, match.Cover.ImageID)
	params.Summaries = append(params.Summaries, match.Summary)
	params.ReleaseDates = append(params.ReleaseDates, releaseDate)
	params.CriticScores = append(params.CriticScores, match.AggregatedRating/ratingScale)
	params.CriticCounts = append(params.CriticCounts, match.AggregatedRatingCount)
	params.UserScores = append(params.UserScores, match.Rating/ratingScale)
	params.UserCounts = append(params.UserCounts, match.RatingCount)
}
