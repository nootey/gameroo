package game_test

import (
	"gameroo/config"
	"gameroo/internal/apperr"
	"gameroo/internal/domains/game"
	"gameroo/internal/middleware"
	"gameroo/internal/sessions"
	"gameroo/mocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"
)

const testUserID = int64(42)

type GameHandlerTestSuite struct {
	suite.Suite
	router      *chi.Mux
	sessionID   string
	mockService *mocks.MockGameServiceInterface
}

func TestGameHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(GameHandlerTestSuite))
}

func (suite *GameHandlerTestSuite) SetupTest() {
	suite.Require().NoError(config.Load())
	cfg := config.Get()

	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(suite.T()).Addr()})
	auth := middleware.NewAuthMiddleware(sessions.NewStore(rdb, cfg.Session), cfg, zap.NewNop())
	sessionID, _, err := auth.CreateLoginSession(suite.T().Context(), testUserID, false)
	suite.Require().NoError(err)
	suite.sessionID = sessionID

	suite.mockService = mocks.NewMockGameServiceInterface(suite.T())
	handler := game.NewGameHandler(suite.mockService, apperr.NewResponder(zap.NewNop()))
	suite.router = chi.NewRouter()
	suite.router.With(auth.WebClientAuthentication).Mount("/games", handler.Routes())
	suite.router.Mount("/open", handler.Routes())
}

func (suite *GameHandlerTestSuite) get(path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: suite.sessionID})
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	return w
}

func (suite *GameHandlerTestSuite) TestListPlaythroughs() {
	parent, score := "Elden Ring", int16(9)
	suite.mockService.EXPECT().ListPlaythroughs(mock.Anything, testUserID).Return([]game.Playthrough{{
		ID: 1, GameID: 2, Name: "Shadow of the Erdtree", ParentName: &parent, Platform: game.PlatformPC,
		Status: game.StatusCompleted, EndedOn: "2024-07-01", Score: &score,
	}}, nil).Once()

	w := suite.get("/games/playthroughs")

	suite.Equal(http.StatusOK, w.Code)
	suite.JSONEq(`[{"id":1,"game_id":2,"name":"Shadow of the Erdtree","parent_name":"Elden Ring","platform":"pc",
		"status":"completed","ended_on":"2024-07-01","score":9,"label":null,"cover_url":null}]`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestGetStats() {
	stats := game.Stats{Played: 1, Games: 1, CompletionRate: 1, Scores: [10]int{9: 1}}
	suite.mockService.EXPECT().GetStats(mock.Anything, testUserID).
		Return(&game.StatsResponse{Total: stats, Years: []game.YearStats{{Year: 2024, Stats: stats}}}, nil).Once()

	w := suite.get("/games/stats")

	suite.Equal(http.StatusOK, w.Code)
	fields := `"played":1,"games":1,"dlcs":0,"replays":0,"unfinished":0,"average_score":null,"completion_rate":1,
		"bail_rate":0,"scores":[0,0,0,0,0,0,0,0,0,1]`
	suite.JSONEq(`{"total":{`+fields+`},"years":[{"year":2024,`+fields+`}]}`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestGetGame() {
	suite.mockService.EXPECT().GetGame(mock.Anything, testUserID, int64(7)).
		Return(&game.Details{ID: 7, Name: "Hades", DLCs: []game.GameRef{}, Runs: []game.Run{}}, nil).Once()

	w := suite.get("/games/7")

	suite.Equal(http.StatusOK, w.Code)
	suite.JSONEq(`{"id":7,"name":"Hades","parent":null,"dlcs":[],"url":null,"cover_url":null,"summary":null,
		"released_on":null,"score":null,"critics":null,"players":null,"runs":[]}`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestGetGame_InvalidID() {
	suite.Equal(http.StatusBadRequest, suite.get("/games/abc").Code)
}

func (suite *GameHandlerTestSuite) TestServiceError() {
	suite.mockService.EXPECT().ListPlaythroughs(mock.Anything, testUserID).Return(nil, assert.AnError).Once()
	suite.mockService.EXPECT().GetStats(mock.Anything, testUserID).Return(nil, assert.AnError).Once()

	suite.Equal(http.StatusInternalServerError, suite.get("/games/playthroughs").Code)
	suite.Equal(http.StatusInternalServerError, suite.get("/games/stats").Code)
}

func (suite *GameHandlerTestSuite) TestNoUser() {
	suite.Equal(http.StatusUnauthorized, suite.get("/open/playthroughs").Code)
	suite.Equal(http.StatusUnauthorized, suite.get("/open/stats").Code)
	suite.Equal(http.StatusUnauthorized, suite.get("/open/7").Code)
}
