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
	"strings"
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
	return suite.send(http.MethodGet, path, "")
}

func (suite *GameHandlerTestSuite) send(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: sessions.CookieName, Value: suite.sessionID})
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	return w
}

func (suite *GameHandlerTestSuite) TestListPlaythroughs() {
	parent, score := "Elden Ring", 9.5
	suite.mockService.EXPECT().ListPlaythroughs(mock.Anything, testUserID).Return([]game.Playthrough{{
		ID: 1, GameID: 2, Name: "Shadow of the Erdtree", ParentName: &parent, Platform: game.PlatformPC,
		Status: game.StatusCompleted, EndedOn: "2024-07-01", Score: &score,
	}}, nil).Once()

	w := suite.get("/games/playthroughs")

	suite.Equal(http.StatusOK, w.Code)
	suite.JSONEq(`[{"id":1,"game_id":2,"name":"Shadow of the Erdtree","parent_name":"Elden Ring","platform":"pc",
		"status":"completed","ended_on":"2024-07-01","score":9.5,"label":null,"is_demo":false,"cover_url":null}]`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestGetStats() {
	stats := game.Stats{Played: 1, Games: 1, CompletionRate: 1, Scores: [10]int{9: 1}}
	suite.mockService.EXPECT().GetStats(mock.Anything, testUserID).
		Return(&game.StatsResponse{Total: stats, Years: []game.YearStats{{Year: 2024, Stats: stats}}}, nil).Once()

	w := suite.get("/games/stats")

	suite.Equal(http.StatusOK, w.Code)
	fields := `"played":1,"games":1,"dlcs":0,"demos":0,"replays":0,"unfinished":0,"average_score":null,"completion_rate":1,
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

func (suite *GameHandlerTestSuite) TestListGames() {
	parentID := int64(1)
	suite.mockService.EXPECT().ListGames(mock.Anything, testUserID).
		Return([]game.Game{{ID: 1, Name: "Hades"}, {ID: 2, Name: "Hades DLC", ParentID: &parentID}}, nil).Once()

	w := suite.get("/games")

	suite.Equal(http.StatusOK, w.Code)
	suite.JSONEq(`[{"id":1,"name":"Hades","parent_id":null},{"id":2,"name":"Hades DLC","parent_id":1}]`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestCreateGame() {
	parentID := int64(1)
	suite.mockService.EXPECT().CreateGame(mock.Anything, testUserID, game.GameRequest{Name: "Hades DLC", ParentID: &parentID}).
		Return(int64(2), nil).Once()

	w := suite.send(http.MethodPost, "/games", `{"name":"Hades DLC","parent_id":1}`)

	suite.Equal(http.StatusCreated, w.Code)
	suite.JSONEq(`{"title":"Success","message":"Game added.","id":2}`, w.Body.String())
}

func (suite *GameHandlerTestSuite) TestUpdateAndDeleteGame() {
	suite.mockService.EXPECT().UpdateGame(mock.Anything, testUserID, int64(7), game.GameRequest{Name: "Hades"}).Return(nil).Once()
	suite.mockService.EXPECT().DeleteGame(mock.Anything, testUserID, int64(7)).Return(nil).Once()

	suite.Equal(http.StatusOK, suite.send(http.MethodPut, "/games/7", `{"name":"Hades","parent_id":null}`).Code)
	suite.Equal(http.StatusOK, suite.send(http.MethodDelete, "/games/7", "").Code)
}

func (suite *GameHandlerTestSuite) TestWritePlaythroughs() {
	score := 8.5
	body := `{"platform":"pc","status":"completed","ended_on":"2026-01-01","score":8.5,"label":"Coop","is_demo":true}`
	req := game.PlaythroughRequest{
		Platform: game.PlatformPC, Status: game.StatusCompleted, EndedOn: "2026-01-01", Score: &score, Label: "Coop", IsDemo: true,
	}
	suite.mockService.EXPECT().CreatePlaythrough(mock.Anything, testUserID, int64(7), req).Return(nil).Once()
	suite.mockService.EXPECT().UpdatePlaythrough(mock.Anything, testUserID, int64(3), req).Return(nil).Once()
	suite.mockService.EXPECT().DeletePlaythrough(mock.Anything, testUserID, int64(3)).Return(nil).Once()

	suite.Equal(http.StatusCreated, suite.send(http.MethodPost, "/games/7/playthroughs", body).Code)
	suite.Equal(http.StatusOK, suite.send(http.MethodPut, "/games/playthroughs/3", body).Code)
	suite.Equal(http.StatusOK, suite.send(http.MethodDelete, "/games/playthroughs/3", "").Code)
}

func (suite *GameHandlerTestSuite) TestWrites_BadRequest() {
	tests := []struct{ method, path, body string }{
		{http.MethodPost, "/games", "{"},
		{http.MethodPut, "/games/7", "{"},
		{http.MethodPut, "/games/abc", "{}"},
		{http.MethodDelete, "/games/abc", ""},
		{http.MethodPost, "/games/7/playthroughs", "{"},
		{http.MethodPost, "/games/abc/playthroughs", "{}"},
		{http.MethodPut, "/games/playthroughs/3", "{"},
		{http.MethodPut, "/games/playthroughs/abc", "{}"},
		{http.MethodDelete, "/games/playthroughs/abc", ""},
	}
	for _, tt := range tests {
		suite.Equal(http.StatusBadRequest, suite.send(tt.method, tt.path, tt.body).Code, tt.method+" "+tt.path)
	}
}

func (suite *GameHandlerTestSuite) TestWrites_NoUser() {
	tests := []struct{ method, path string }{
		{http.MethodGet, "/open"},
		{http.MethodPost, "/open"},
		{http.MethodPut, "/open/7"},
		{http.MethodDelete, "/open/7"},
		{http.MethodPost, "/open/7/playthroughs"},
		{http.MethodPut, "/open/playthroughs/3"},
		{http.MethodDelete, "/open/playthroughs/3"},
	}
	for _, tt := range tests {
		suite.Equal(http.StatusUnauthorized, suite.send(tt.method, tt.path, "{}").Code, tt.method+" "+tt.path)
	}
}
