//go:build integration

package game_test

import (
	"errors"
	"gameroo/internal/apperr"
	"gameroo/internal/database"
	"gameroo/internal/domains/game"
	"gameroo/internal/igdb"
	"gameroo/mocks"
	"gameroo/tests/integration"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

type GameServiceTestSuite struct {
	integration.ServiceIntegrationSuite
}

func TestIntegrationGameServiceTestSuite(t *testing.T) {
	suite.Run(t, new(GameServiceTestSuite))
}

func (s *GameServiceTestSuite) TestImportHistory() {
	userID := s.seedUser("test@example.com")

	result := s.importHistory(userID, history())

	s.Equal(&game.ImportResult{Games: 1, DLCs: 1, Playthroughs: 3}, result)
	s.Equal([]string{
		"Elden Ring||pc|completed|2023-01-01|10|",
		"Elden Ring||ps|paused|2024-04-21||Level 1",
		"Elden Ring - Shadow of the Erdtree|Elden Ring|pc|replayed|2024-07-01|9|",
	}, s.rows(userID))
}

func (s *GameServiceTestSuite) TestImportHistory_TwiceAddsNothing() {
	userID := s.seedUser("test@example.com")
	s.importHistory(userID, history())
	before := s.rows(userID)

	result := s.importHistory(userID, history())

	s.Equal(&game.ImportResult{SkippedPlaythroughs: 3}, result)
	s.Equal(before, s.rows(userID))
}

func (s *GameServiceTestSuite) TestImportHistory_KeepsRenamedGame() {
	userID := s.seedUser("test@example.com")
	s.importHistory(userID, history())
	_, err := s.TC.DB.ExecContext(s.Ctx, `UPDATE games SET name = 'My Elden Ring' WHERE name = 'Elden Ring'`)
	s.Require().NoError(err)
	h := history()
	h.Games[1].Playthroughs = append(h.Games[1].Playthroughs, playthrough("new", "2026-01-01"))

	result := s.importHistory(userID, h)

	s.Equal(&game.ImportResult{Playthroughs: 1, SkippedPlaythroughs: 3}, result)
	s.Contains(s.rows(userID), "My Elden Ring||pc|completed|2026-01-01||")
}

func (s *GameServiceTestSuite) TestImportHistory_AddsToExistingGameByName() {
	userID := s.seedUser("test@example.com")
	_, err := s.TC.Queries.CreateGames(s.Ctx, database.CreateGamesParams{UserID: userID, Names: []string{"ELDEN RING"}})
	s.Require().NoError(err)

	result := s.importHistory(userID, history())

	s.Equal(&game.ImportResult{DLCs: 1, Playthroughs: 3}, result)
}

func (s *GameServiceTestSuite) TestImportHistory_KeepsUsersApart() {
	first := s.seedUser("first@example.com")
	second := s.seedUser("second@example.com")
	s.importHistory(first, history())

	result := s.importHistory(second, history())

	s.Equal(&game.ImportResult{Games: 1, DLCs: 1, Playthroughs: 3}, result)
	s.Equal(s.rows(first), s.rows(second))
}

func (s *GameServiceTestSuite) TestImportHistory_InvalidFileAddsNothing() {
	userID := s.seedUser("test@example.com")
	score := int16(11)
	tests := map[string]func(h *game.History){
		"version":            func(h *game.History) { h.Version = 2 },
		"no games":           func(h *game.History) { h.Games = nil },
		"no name":            func(h *game.History) { h.Games[0].Name = "" },
		"unknown type":       func(h *game.History) { h.Games[1].Type = "mod" },
		"game with a parent": func(h *game.History) { h.Games[1].Parent = "dlc" },
		"DLC with no game":   func(h *game.History) { h.Games[0].Parent = "missing" },
		"repeated name":      func(h *game.History) { h.Games[0].Name = "elden ring" },
		"repeated id":        func(h *game.History) { h.Games[0].Playthroughs[0].ID = "run-1" },
		"platform":           func(h *game.History) { h.Games[1].Playthroughs[0].Platform = "xbox" },
		"status":             func(h *game.History) { h.Games[1].Playthroughs[0].Status = "done" },
		"date":               func(h *game.History) { h.Games[1].Playthroughs[0].Date = "2024-02-30" },
		"score":              func(h *game.History) { h.Games[1].Playthroughs[0].Score = &score },
	}
	for name, change := range tests {
		s.Run(name, func() {
			h := history()
			change(h)

			_, err := s.TC.Services.GameService.ImportHistory(s.Ctx, userID, h)

			s.Require().ErrorContains(err, "invalid history")
			s.Empty(s.rows(userID))
		})
	}
}

func (s *GameServiceTestSuite) TestListPlaythroughs() {
	userID := s.seedUser("test@example.com")
	s.importHistory(userID, history())
	s.importHistory(s.seedUser("other@example.com"), history())

	list, err := s.TC.Services.GameService.ListPlaythroughs(s.Ctx, userID)

	s.Require().NoError(err)
	s.Require().Len(list, 3)
	s.Equal("Elden Ring - Shadow of the Erdtree", list[0].Name)
	s.Equal("Elden Ring", *list[0].ParentName)
	s.Equal("2024-07-01", list[0].EndedOn)
	s.Equal(int16(9), *list[0].Score)
	s.Nil(list[0].Label)
	s.Nil(list[1].ParentName)
	s.Nil(list[1].Score)
	s.Equal("Level 1", *list[1].Label)
	s.Equal("2023-01-01", list[2].EndedOn)
}

func (s *GameServiceTestSuite) TestGetStats() {
	userID := s.seedUser("test@example.com")
	s.importHistory(userID, history())
	s.importHistory(s.seedUser("other@example.com"), history())

	stats, err := s.TC.Services.GameService.GetStats(s.Ctx, userID)

	s.Require().NoError(err)
	total, ten, nine := 9.5, 10.0, 9.0
	s.Equal(&game.StatsResponse{
		Total: game.Stats{
			Played: 2, Games: 1, Replays: 1, Unfinished: 1, AverageScore: &total,
			CompletionRate: 2.0 / 3, BailRate: 1.0 / 3, Scores: [10]int{8: 1, 9: 1},
		},
		Years: []game.YearStats{
			{Year: 2023, Stats: game.Stats{
				Played: 1, Games: 1, AverageScore: &ten, CompletionRate: 1, Scores: [10]int{9: 1},
			}},
			{Year: 2024, Stats: game.Stats{
				Played: 1, Replays: 1, Unfinished: 1, AverageScore: &nine,
				CompletionRate: 0.5, BailRate: 0.5, Scores: [10]int{8: 1},
			}},
		},
	}, stats)
}

func (s *GameServiceTestSuite) TestGetStats_NoGames() {
	stats, err := s.TC.Services.GameService.GetStats(s.Ctx, s.seedUser("test@example.com"))

	s.Require().NoError(err)
	s.Equal(&game.StatsResponse{Years: []game.YearStats{}}, stats)
}

func (s *GameServiceTestSuite) TestGetGame() {
	userID := s.seedUser("test@example.com")
	h := history()
	seven := int16(7)
	replay := playthrough("run-4", "2024-04-30")
	replay.Score = &seven
	h.Games[1].Playthroughs = append(h.Games[1].Playthroughs, replay)
	s.importHistory(userID, h)

	details, err := s.TC.Services.GameService.GetGame(s.Ctx, userID, s.gameID(userID, "Elden Ring"))

	s.Require().NoError(err)
	s.Equal(int16(7), *details.Score)
	s.Nil(details.Parent)
	s.Nil(details.Critics)
	s.Nil(details.CoverURL)
	s.Require().Len(details.DLCs, 1)
	s.Require().Len(details.Runs, 3)
	s.Nil(details.Runs[0].ScoreChange)
	s.Nil(details.Runs[0].DaysSinceLast)
	s.Nil(details.Runs[1].ScoreChange)
	s.Equal(476, *details.Runs[1].DaysSinceLast)
	s.Equal(int16(-3), *details.Runs[2].ScoreChange)
	s.Equal(9, *details.Runs[2].DaysSinceLast)

	dlc, err := s.TC.Services.GameService.GetGame(s.Ctx, userID, details.DLCs[0].ID)
	s.Require().NoError(err)
	s.Equal(&game.GameRef{ID: details.ID, Name: "Elden Ring"}, dlc.Parent)
}

func (s *GameServiceTestSuite) TestGetGame_OfOtherUser() {
	owner := s.seedUser("owner@example.com")
	s.importHistory(owner, history())

	_, err := s.TC.Services.GameService.GetGame(s.Ctx, s.seedUser("other@example.com"), s.gameID(owner, "Elden Ring"))

	var appErr *apperr.Error
	s.Require().ErrorAs(err, &appErr)
	s.Equal(apperr.KindNotFound, appErr.Kind)
}

func (s *GameServiceTestSuite) TestDetailsSync() {
	userID := s.seedUser("test@example.com")
	s.importHistory(userID, history())
	base := igdb.Game{
		ID: 5, Name: "Elden Ring", URL: "https://www.igdb.com/games/elden-ring", Summary: "Rise, Tarnished.",
		FirstReleaseDate: 1645747200, Cover: igdb.Cover{ImageID: "co4jni"},
		AggregatedRating: 95, AggregatedRatingCount: 20, Rating: 93, RatingCount: 1500,
	}
	client := mocks.NewMockIGDBInterface(s.T())
	client.EXPECT().SearchGames(mock.Anything, "Elden Ring").Return([]igdb.Game{base}, nil).Once()
	client.EXPECT().SearchGames(mock.Anything, "Elden Ring - Shadow of the Erdtree").Return(nil, nil).Twice()
	client.EXPECT().SearchGames(mock.Anything, "Shadow of the Erdtree").Return(nil, nil).Twice()
	sync := game.NewDetailsSync(s.TC.Queries, client, zap.NewNop())

	s.Require().NoError(sync.Sync(s.Ctx))
	s.Require().NoError(sync.Sync(s.Ctx), "nothing is due")

	gameID := s.gameID(userID, "Elden Ring")
	details, err := s.TC.Services.GameService.GetGame(s.Ctx, userID, gameID)
	s.Require().NoError(err)
	s.Equal("https://images.igdb.com/igdb/image/upload/t_cover_big/co4jni.jpg", *details.CoverURL)
	s.Equal("2022-02-25", *details.ReleasedOn)
	s.Equal(&game.Rating{Score: 9.5, Count: 20}, details.Critics)
	s.Equal(&game.Rating{Score: 9.3, Count: 1500}, details.Players)

	// A day later the known game comes by its ID, and the game with no match is searched again.
	_, err = s.TC.DB.ExecContext(s.Ctx, `UPDATE game_details SET synced_at = synced_at - INTERVAL '2 days'`)
	s.Require().NoError(err)
	base.AggregatedRating = 90
	client.EXPECT().GamesByID(mock.Anything, []int64{5}).Return([]igdb.Game{base}, nil).Once()

	s.Require().NoError(sync.Sync(s.Ctx))

	details, err = s.TC.Services.GameService.GetGame(s.Ctx, userID, gameID)
	s.Require().NoError(err)
	s.InDelta(9.0, details.Critics.Score, 0.001)
}

func (s *GameServiceTestSuite) TestDetailsSync_ErrorKeepsGamesDue() {
	s.importHistory(s.seedUser("test@example.com"), history())
	client := mocks.NewMockIGDBInterface(s.T())
	client.EXPECT().SearchGames(mock.Anything, mock.Anything).Return(nil, errors.New("down")).Once()

	s.Require().Error(game.NewDetailsSync(s.TC.Queries, client, zap.NewNop()).Sync(s.Ctx))

	due, err := s.TC.Queries.ListGamesToSync(s.Ctx, 10)
	s.Require().NoError(err)
	s.Len(due, 2)
}

func (s *GameServiceTestSuite) gameID(userID int64, name string) int64 {
	games, err := s.TC.Queries.ListGameNames(s.Ctx, userID)
	s.Require().NoError(err)
	for _, g := range games {
		if g.Name == name {
			return g.ID
		}
	}
	s.FailNow("no game " + name)
	return 0
}

// The DLC comes before its game, as it can in a file sorted by key.
func history() *game.History {
	ten, nine := int16(10), int16(9)
	return &game.History{Version: 1, Games: []game.HistoryGame{
		{
			Key: "dlc", Name: "Elden Ring - Shadow of the Erdtree", Type: game.TypeDLC, Parent: "base",
			Playthroughs: []game.HistoryPlaythrough{
				{ID: "run-3", Platform: game.PlatformPC, Date: "2024-07-01", Score: &nine, Status: game.StatusReplayed},
			},
		},
		{
			Key: "base", Name: "Elden Ring", Type: game.TypeGame,
			Playthroughs: []game.HistoryPlaythrough{
				{ID: "run-1", Platform: game.PlatformPC, Date: "2023-01-01", Score: &ten, Status: game.StatusCompleted},
				{ID: "run-2", Platform: game.PlatformPS, Date: "2024-04-21", Status: game.StatusPaused, Label: "Level 1"},
			},
		},
	}}
}

func playthrough(id, date string) game.HistoryPlaythrough {
	return game.HistoryPlaythrough{ID: id, Platform: game.PlatformPC, Date: date, Status: game.StatusCompleted}
}

func (s *GameServiceTestSuite) importHistory(userID int64, h *game.History) *game.ImportResult {
	result, err := s.TC.Services.GameService.ImportHistory(s.Ctx, userID, h)
	s.Require().NoError(err)
	return result
}

func (s *GameServiceTestSuite) seedUser(email string) int64 {
	role, err := s.TC.Queries.GetDefaultRole(s.Ctx)
	s.Require().NoError(err)
	user, err := s.TC.Queries.CreateUser(s.Ctx, database.CreateUserParams{
		Email: email, Password: "hash", DisplayName: email, RoleID: role.ID,
	})
	s.Require().NoError(err)
	return user.ID
}

func (s *GameServiceTestSuite) rows(userID int64) []string {
	rows, err := s.TC.DB.QueryContext(s.Ctx, `
		SELECT CONCAT_WS('|', g.name, COALESCE(parent.name, ''), p.platform, p.status, p.ended_on,
			COALESCE(p.score::text, ''), COALESCE(p.label, ''))
		FROM playthroughs p
		JOIN games g ON g.id = p.game_id
		LEFT JOIN games parent ON parent.id = g.parent_id
		WHERE g.user_id = $1
		ORDER BY p.ended_on`, userID)
	s.Require().NoError(err)
	defer func() { _ = rows.Close() }()

	var result []string
	for rows.Next() {
		var row string
		s.Require().NoError(rows.Scan(&row))
		result = append(result, row)
	}
	s.Require().NoError(rows.Err())
	return result
}
