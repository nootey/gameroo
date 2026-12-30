//go:build integration

package game_test

import (
	"errors"
	"fmt"
	"gameroo/internal/apperr"
	"gameroo/internal/database"
	"gameroo/internal/domains/game"
	"gameroo/internal/igdb"
	"gameroo/mocks"
	"gameroo/tests/integration"
	"strings"
	"testing"
	"time"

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
	score := float64(11)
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
		"future date":        func(h *game.History) { h.Games[1].Playthroughs[0].Date = futureDate() },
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
	s.InDelta(9, *list[0].Score, 0)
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

func (s *GameServiceTestSuite) TestDecimalScores() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	for i, score := range []float64{8.3, 7.9, 8.8} {
		req := runRequest()
		req.EndedOn, req.Score = fmt.Sprintf("2026-01-0%d", i+1), &score
		s.Require().NoError(s.TC.Services.GameService.CreatePlaythrough(s.Ctx, userID, gameID, req))
	}

	details := s.getGame(userID, gameID)
	s.InDelta(8.8, *details.Score, 0)
	s.InDelta(-0.4, *details.Runs[1].ScoreChange, 0)
	s.InDelta(0.9, *details.Runs[2].ScoreChange, 0)

	stats, err := s.TC.Services.GameService.GetStats(s.Ctx, userID)
	s.Require().NoError(err)
	s.InDelta(25.0/3, *stats.Total.AverageScore, 0.0001)
	s.Equal([10]int{6: 1, 7: 2}, stats.Total.Scores)
}

func (s *GameServiceTestSuite) TestGetStats_NoGames() {
	stats, err := s.TC.Services.GameService.GetStats(s.Ctx, s.seedUser("test@example.com"))

	s.Require().NoError(err)
	s.Equal(&game.StatsResponse{Years: []game.YearStats{}}, stats)
}

func (s *GameServiceTestSuite) TestGetGame() {
	userID := s.seedUser("test@example.com")
	h := history()
	seven := float64(7)
	replay := playthrough("run-4", "2024-04-30")
	replay.Score = &seven
	h.Games[1].Playthroughs = append(h.Games[1].Playthroughs, replay)
	s.importHistory(userID, h)

	details, err := s.TC.Services.GameService.GetGame(s.Ctx, userID, s.gameID(userID, "Elden Ring"))

	s.Require().NoError(err)
	s.InDelta(7, *details.Score, 0)
	s.Nil(details.Parent)
	s.Nil(details.Critics)
	s.Nil(details.CoverURL)
	s.Require().Len(details.DLCs, 1)
	s.Require().Len(details.Runs, 3)
	s.Nil(details.Runs[0].ScoreChange)
	s.Nil(details.Runs[0].DaysSinceLast)
	s.Nil(details.Runs[1].ScoreChange)
	s.Equal(476, *details.Runs[1].DaysSinceLast)
	s.InDelta(-3, *details.Runs[2].ScoreChange, 0)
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
	client.EXPECT().SearchGames(mock.Anything, mock.Anything).Return(nil, errors.New("down")).Twice()

	s.Require().Error(game.NewDetailsSync(s.TC.Queries, client, zap.NewNop()).Sync(s.Ctx))

	due, err := s.TC.Queries.ListGamesToSync(s.Ctx, database.ListGamesToSyncParams{BatchSize: 10})
	s.Require().NoError(err)
	s.Len(due, 2)
}

func (s *GameServiceTestSuite) TestDetailsSync_SkipsBadGames() {
	userID := s.seedUser("test@example.com")
	// More than one batch, so the last game is behind the bad ones.
	for i := range 30 {
		s.createGame(userID, fmt.Sprintf("Filler %d!", i), nil)
	}
	knownID := s.createGame(userID, "Known", nil)
	_, err := s.TC.DB.ExecContext(s.Ctx,
		`INSERT INTO game_details (game_id, igdb_id, synced_at) VALUES ($1, 5, NOW() - INTERVAL '2 days')`, knownID)
	s.Require().NoError(err)
	hadesID := s.createGame(userID, "Hades", nil)
	client := mocks.NewMockIGDBInterface(s.T())
	client.EXPECT().SearchGames(mock.Anything, "Filler 0!").Return(nil, errors.New("bad name")).Once()
	client.EXPECT().SearchGames(mock.Anything, "Filler 1!").
		Return([]igdb.Game{{ID: 1, Name: "Filler 1", Summary: "bad \x00 text"}}, nil).Once()
	client.EXPECT().GamesByID(mock.Anything, []int64{5}).Return(nil, errors.New("bad answer")).Twice()
	client.EXPECT().SearchGames(mock.Anything, "Hades").
		Return([]igdb.Game{{ID: 7, Name: "Hades", Cover: igdb.Cover{ImageID: "co7"}}}, nil).Once()
	client.EXPECT().SearchGames(mock.Anything, mock.Anything).Return(nil, nil)

	s.Require().NoError(game.NewDetailsSync(s.TC.Queries, client, zap.NewNop()).Sync(s.Ctx))

	s.NotNil(s.getGame(userID, hadesID).CoverURL)
	due, err := s.TC.Queries.ListGamesToSync(s.Ctx, database.ListGamesToSyncParams{BatchSize: 10})
	s.Require().NoError(err)
	names := make([]string, len(due))
	for i, row := range due {
		names[i] = row.Name
	}
	s.Equal([]string{"Filler 0!", "Filler 1!", "Known"}, names)
}

func (s *GameServiceTestSuite) TestDetailsSync_OlderRunChangesTheMatch() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Resident Evil 4", nil)
	client := mocks.NewMockIGDBInterface(s.T())
	client.EXPECT().SearchGames(mock.Anything, "Resident Evil 4").Return([]igdb.Game{
		{ID: 1, Name: "Resident Evil 4", FirstReleaseDate: 1105401600, RatingCount: 1700},
		{ID: 2, Name: "Resident Evil 4", FirstReleaseDate: 1679616000, RatingCount: 700, Type: igdb.TypeRemake},
	}, nil).Twice()
	sync := game.NewDetailsSync(s.TC.Queries, client, zap.NewNop())
	s.Require().NoError(sync.Sync(s.Ctx))
	s.Equal("2023-03-24", *s.getGame(userID, gameID).ReleasedOn)
	run := runRequest()
	run.EndedOn = "2010-01-01"

	s.Require().NoError(s.TC.Services.GameService.CreatePlaythrough(s.Ctx, userID, gameID, run))
	s.Require().NoError(sync.Sync(s.Ctx))

	s.Equal("2005-01-11", *s.getGame(userID, gameID).ReleasedOn)
}

func (s *GameServiceTestSuite) TestPlaythroughs_FirstDateDropsDetails() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	service := s.TC.Services.GameService
	first, second := runRequest(), runRequest()
	second.EndedOn = "2026-02-01"
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, first))

	s.saveDetails(gameID)
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, second))
	runs := s.getGame(userID, gameID).Runs
	first.Label, second.EndedOn = "Heat 16", "2026-03-01"
	s.Require().NoError(service.UpdatePlaythrough(s.Ctx, userID, runs[0].ID, first))
	s.Require().NoError(service.UpdatePlaythrough(s.Ctx, userID, runs[1].ID, second))
	s.NotNil(s.getGame(userID, gameID).CoverURL, "the first date is the same, so the details stay")

	first.EndedOn = "2025-01-01"
	s.Require().NoError(service.UpdatePlaythrough(s.Ctx, userID, runs[0].ID, first))
	s.Nil(s.getGame(userID, gameID).CoverURL)

	s.saveDetails(gameID)
	s.Require().NoError(service.DeletePlaythrough(s.Ctx, userID, runs[0].ID))
	s.Nil(s.getGame(userID, gameID).CoverURL)
}

func (s *GameServiceTestSuite) TestImportHistory_NewRunsDropDetails() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Elden Ring", nil)
	s.saveDetails(gameID)

	s.importHistory(userID, history())
	s.Nil(s.getGame(userID, gameID).CoverURL)

	s.saveDetails(gameID)
	s.importHistory(userID, history())
	s.NotNil(s.getGame(userID, gameID).CoverURL, "nothing is new, so the details stay")
}

func (s *GameServiceTestSuite) TestPlaythroughs_TomorrowAheadOfUTC() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	req := runRequest()
	req.EndedOn = time.Now().UTC().Add(14 * time.Hour).Format(time.DateOnly)

	s.Require().NoError(s.TC.Services.GameService.CreatePlaythrough(s.Ctx, userID, gameID, req))
}

func (s *GameServiceTestSuite) TestCreateGame() {
	userID := s.seedUser("test@example.com")

	baseID := s.createGame(userID, " Hades ", nil)
	dlcID := s.createGame(userID, "Hades DLC", &baseID)

	games, err := s.TC.Services.GameService.ListGames(s.Ctx, userID)
	s.Require().NoError(err)
	s.Equal([]game.Game{{ID: baseID, Name: "Hades"}, {ID: dlcID, Name: "Hades DLC", ParentID: &baseID}}, games)
}

func (s *GameServiceTestSuite) TestCreateGame_Invalid() {
	userID, otherID := s.seedUser("test@example.com"), s.seedUser("other@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	dlcID := s.createGame(userID, "Hades DLC", &baseID)
	foreignID := s.createGame(otherID, "Hades", nil)
	tests := map[string]struct {
		req  game.GameRequest
		kind apperr.Kind
	}{
		"no name":               {game.GameRequest{Name: "  "}, apperr.KindValidation},
		"long name":             {game.GameRequest{Name: strings.Repeat("é", 256)}, apperr.KindValidation},
		"name taken":            {game.GameRequest{Name: "HADES"}, apperr.KindConflict},
		"DLC of a DLC":          {game.GameRequest{Name: "New", ParentID: &dlcID}, apperr.KindValidation},
		"DLC of a foreign game": {game.GameRequest{Name: "New", ParentID: &foreignID}, apperr.KindValidation},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			_, err := s.TC.Services.GameService.CreateGame(s.Ctx, userID, tt.req)

			s.requireKind(tt.kind, err)
		})
	}
}

func (s *GameServiceTestSuite) TestUpdateGame() {
	userID := s.seedUser("test@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	gameID := s.createGame(userID, "Hades DCL", nil)
	s.saveDetails(gameID)

	s.Require().NoError(s.TC.Services.GameService.UpdateGame(s.Ctx, userID, gameID, game.GameRequest{Name: "Hades DCL"}))
	s.NotNil(s.getGame(userID, gameID).CoverURL, "nothing changed, so the details stay")

	s.Require().NoError(s.TC.Services.GameService.UpdateGame(s.Ctx, userID, gameID, game.GameRequest{Name: "Hades DLC", ParentID: &baseID}))
	details := s.getGame(userID, gameID)
	s.Equal("Hades DLC", details.Name)
	s.Equal(&game.GameRef{ID: baseID, Name: "Hades"}, details.Parent)
	s.Nil(details.CoverURL, "the details can be of another game now")
}

func (s *GameServiceTestSuite) TestUpdateGame_Invalid() {
	userID, otherID := s.seedUser("test@example.com"), s.seedUser("other@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	s.createGame(userID, "Hades DLC", &baseID)
	celesteID := s.createGame(userID, "Celeste", nil)
	service := s.TC.Services.GameService

	s.requireKind(apperr.KindNotFound, service.UpdateGame(s.Ctx, otherID, baseID, game.GameRequest{Name: "Mine"}))
	s.requireKind(apperr.KindValidation, service.UpdateGame(s.Ctx, userID, baseID, game.GameRequest{Name: ""}))
	s.requireKind(apperr.KindConflict, service.UpdateGame(s.Ctx, userID, celesteID, game.GameRequest{Name: "hades"}))
	s.requireKind(apperr.KindValidation,
		service.UpdateGame(s.Ctx, userID, celesteID, game.GameRequest{Name: "Celeste", ParentID: &celesteID}))
	s.requireKind(apperr.KindValidation,
		service.UpdateGame(s.Ctx, userID, baseID, game.GameRequest{Name: "Hades", ParentID: &celesteID}))
	s.Equal("Hades", s.getGame(userID, baseID).Name)
}

func (s *GameServiceTestSuite) TestDeleteGame() {
	userID, otherID := s.seedUser("test@example.com"), s.seedUser("other@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	dlcID := s.createGame(userID, "Hades DLC", &baseID)
	service := s.TC.Services.GameService
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, baseID, runRequest()))

	s.requireKind(apperr.KindNotFound, service.DeleteGame(s.Ctx, otherID, dlcID))
	s.requireKind(apperr.KindConflict, service.DeleteGame(s.Ctx, userID, baseID))
	s.Len(s.rows(userID), 1)

	s.Require().NoError(service.DeleteGame(s.Ctx, userID, dlcID))
	s.Require().NoError(service.DeleteGame(s.Ctx, userID, baseID))
	s.Empty(s.rows(userID))
	s.requireKind(apperr.KindNotFound, service.DeleteGame(s.Ctx, userID, baseID))
}

func (s *GameServiceTestSuite) TestPlaythroughs() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	service := s.TC.Services.GameService
	replay := runRequest()
	replay.Status, replay.EndedOn, replay.Score, replay.Label = game.StatusReplayed, "2026-02-01", nil, " Heat 16 "

	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, runRequest()))
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, replay))
	s.Equal([]string{"Hades||pc|completed|2026-01-01|9|", "Hades||pc|replayed|2026-02-01||Heat 16"}, s.rows(userID))

	runs := s.getGame(userID, gameID).Runs
	replay.Platform, replay.Label = game.PlatformPS, ""
	s.Require().NoError(service.UpdatePlaythrough(s.Ctx, userID, runs[1].ID, replay))
	s.Require().NoError(service.DeletePlaythrough(s.Ctx, userID, runs[0].ID))
	s.Equal([]string{"Hades||ps|replayed|2026-02-01||"}, s.rows(userID))
}

func (s *GameServiceTestSuite) TestPlaythroughs_OfOtherUser() {
	userID, otherID := s.seedUser("test@example.com"), s.seedUser("other@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	service := s.TC.Services.GameService
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, runRequest()))
	runID := s.getGame(userID, gameID).Runs[0].ID
	before := s.rows(userID)

	s.requireKind(apperr.KindNotFound, service.CreatePlaythrough(s.Ctx, otherID, gameID, runRequest()))
	s.requireKind(apperr.KindNotFound, service.UpdatePlaythrough(s.Ctx, otherID, runID, runRequest()))
	s.requireKind(apperr.KindNotFound, service.DeletePlaythrough(s.Ctx, otherID, runID))
	s.Equal(before, s.rows(userID))
}

func (s *GameServiceTestSuite) TestPlaythroughs_Invalid() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	low, long := 0.9, 8.25
	tests := map[string]func(r *game.PlaythroughRequest){
		"platform": func(r *game.PlaythroughRequest) { r.Platform = "xbox" },
		"status":   func(r *game.PlaythroughRequest) { r.Status = "" },
		"date":     func(r *game.PlaythroughRequest) { r.EndedOn = "2026-02-30" },
		"future":   func(r *game.PlaythroughRequest) { r.EndedOn = futureDate() },
		"score":    func(r *game.PlaythroughRequest) { r.Score = &low },
		"decimals": func(r *game.PlaythroughRequest) { r.Score = &long },
		"label":    func(r *game.PlaythroughRequest) { r.Label = strings.Repeat("a", 101) },
	}
	for name, change := range tests {
		s.Run(name, func() {
			req := runRequest()
			change(&req)

			s.requireKind(apperr.KindValidation, s.TC.Services.GameService.CreatePlaythrough(s.Ctx, userID, gameID, req))
			s.requireKind(apperr.KindValidation, s.TC.Services.GameService.UpdatePlaythrough(s.Ctx, userID, 1, req))
		})
	}
}

func (s *GameServiceTestSuite) TestDemoRuns() {
	userID := s.seedUser("test@example.com")
	gameID := s.createGame(userID, "Hades", nil)
	service := s.TC.Services.GameService
	demo, dropped, full := runRequest(), runRequest(), runRequest()
	seven := 7.0
	demo.IsDemo, demo.Score = true, &seven
	dropped.IsDemo, dropped.Status, dropped.EndedOn, dropped.Score = true, game.StatusDropped, "2026-01-02", nil
	full.EndedOn = "2026-01-03"
	for _, req := range []game.PlaythroughRequest{demo, dropped, full} {
		s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, gameID, req))
	}

	runs := s.getGame(userID, gameID).Runs
	s.Require().Len(runs, 3)
	s.Equal([]bool{true, true, false}, []bool{runs[0].IsDemo, runs[1].IsDemo, runs[2].IsDemo})
	list, err := service.ListPlaythroughs(s.Ctx, userID)
	s.Require().NoError(err)
	s.Equal([]bool{false, true, true}, []bool{list[0].IsDemo, list[1].IsDemo, list[2].IsDemo})

	stats, err := service.GetStats(s.Ctx, userID)
	s.Require().NoError(err)
	average := 8.0
	s.Equal(game.Stats{
		Played: 2, Games: 1, Demos: 1, Unfinished: 1, AverageScore: &average,
		CompletionRate: 2.0 / 3, BailRate: 1.0 / 3, Scores: [10]int{6: 1, 8: 1},
	}, stats.Total)

	demo.IsDemo = false
	s.Require().NoError(service.UpdatePlaythrough(s.Ctx, userID, runs[0].ID, demo))
	s.False(s.getGame(userID, gameID).Runs[0].IsDemo)
}

func (s *GameServiceTestSuite) TestDemoRuns_Invalid() {
	userID := s.seedUser("test@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	dlcID := s.createGame(userID, "Hades DLC", &baseID)
	service := s.TC.Services.GameService
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, baseID, runRequest()))
	s.Require().NoError(service.CreatePlaythrough(s.Ctx, userID, dlcID, runRequest()))
	runID := s.getGame(userID, baseID).Runs[0].ID
	dlcRunID := s.getGame(userID, dlcID).Runs[0].ID
	demo := runRequest()
	demo.IsDemo = true

	for _, status := range []game.Status{game.StatusReplayed, game.StatusPaused} {
		s.Run(string(status), func() {
			req := demo
			req.Status = status
			s.requireKind(apperr.KindValidation, service.CreatePlaythrough(s.Ctx, userID, baseID, req))
			s.requireKind(apperr.KindValidation, service.UpdatePlaythrough(s.Ctx, userID, runID, req))
		})
	}
	s.requireKind(apperr.KindValidation, service.CreatePlaythrough(s.Ctx, userID, dlcID, demo))
	s.requireKind(apperr.KindValidation, service.UpdatePlaythrough(s.Ctx, userID, dlcRunID, demo))
	s.requireKind(apperr.KindNotFound, service.CreatePlaythrough(s.Ctx, s.seedUser("other@example.com"), baseID, demo))
}

func (s *GameServiceTestSuite) TestUpdateGame_WithDemoRunsIsNoDLC() {
	userID := s.seedUser("test@example.com")
	baseID := s.createGame(userID, "Hades", nil)
	gameID := s.createGame(userID, "Celeste", nil)
	demo := runRequest()
	demo.IsDemo = true
	s.Require().NoError(s.TC.Services.GameService.CreatePlaythrough(s.Ctx, userID, gameID, demo))

	err := s.TC.Services.GameService.UpdateGame(s.Ctx, userID, gameID, game.GameRequest{Name: "Celeste", ParentID: &baseID})

	s.requireKind(apperr.KindValidation, err)
}

// The date is too late in all time zones.
func futureDate() string {
	return time.Now().UTC().AddDate(0, 0, 2).Format(time.DateOnly)
}

func runRequest() game.PlaythroughRequest {
	score := float64(9)
	return game.PlaythroughRequest{
		Platform: game.PlatformPC, Status: game.StatusCompleted, EndedOn: "2026-01-01", Score: &score,
	}
}

func (s *GameServiceTestSuite) createGame(userID int64, name string, parentID *int64) int64 {
	id, err := s.TC.Services.GameService.CreateGame(s.Ctx, userID, game.GameRequest{Name: name, ParentID: parentID})
	s.Require().NoError(err)
	return id
}

func (s *GameServiceTestSuite) getGame(userID, gameID int64) *game.Details {
	details, err := s.TC.Services.GameService.GetGame(s.Ctx, userID, gameID)
	s.Require().NoError(err)
	return details
}

func (s *GameServiceTestSuite) saveDetails(gameID int64) {
	_, err := s.TC.DB.ExecContext(s.Ctx, `INSERT INTO game_details (game_id, cover_id) VALUES ($1, 'co1')`, gameID)
	s.Require().NoError(err)
}

func (s *GameServiceTestSuite) requireKind(kind apperr.Kind, err error) {
	var appErr *apperr.Error
	s.Require().ErrorAs(err, &appErr)
	s.Equal(kind, appErr.Kind)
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
	ten, nine := float64(10), float64(9)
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
