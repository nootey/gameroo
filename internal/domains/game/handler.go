package game

import (
	"encoding/json"
	"gameroo/internal/apperr"
	"gameroo/internal/middleware"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

var (
	errUnauthenticated      = apperr.New(apperr.KindUnauthorized, "unauthenticated")
	errInvalidGameID        = apperr.New(apperr.KindInvalid, "invalid game id")
	errInvalidPlaythroughID = apperr.New(apperr.KindInvalid, "invalid playthrough id")
	errInvalidBody          = apperr.New(apperr.KindInvalid, "invalid request body")
)

type GameHandler struct {
	service GameServiceInterface
	resp    *apperr.Responder
}

func NewGameHandler(srv GameServiceInterface, resp *apperr.Responder) *GameHandler {
	return &GameHandler{
		service: srv,
		resp:    resp,
	}
}

func (h *GameHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.ListGames)
	r.Post("/", h.CreateGame)
	r.Get("/playthroughs", h.ListPlaythroughs)
	r.Put("/playthroughs/{id}", h.UpdatePlaythrough)
	r.Delete("/playthroughs/{id}", h.DeletePlaythrough)
	r.Get("/stats", h.GetStats)
	r.Get("/{id}", h.GetGame)
	r.Put("/{id}", h.UpdateGame)
	r.Delete("/{id}", h.DeleteGame)
	r.Post("/{id}/playthroughs", h.CreatePlaythrough)
	return r
}

func (h *GameHandler) ListPlaythroughs(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}

	playthroughs, err := h.service.ListPlaythroughs(r.Context(), userID)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, playthroughs)
}

func (h *GameHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}

	stats, err := h.service.GetStats(r.Context(), userID)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, stats)
}

func (h *GameHandler) GetGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	gameID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidGameID)
		return
	}

	details, err := h.service.GetGame(r.Context(), userID, gameID)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, details)
}

func (h *GameHandler) ListGames(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}

	games, err := h.service.ListGames(r.Context(), userID)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusOK, games)
}

func (h *GameHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	var req GameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.resp.Error(w, r, errInvalidBody)
		return
	}

	id, err := h.service.CreateGame(r.Context(), userID, req)
	if err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.JSON(w, http.StatusCreated, CreateGameResponse{
		SuccessResponse: apperr.SuccessResponse{Title: "Success", Message: "Game added."},
		ID:              id,
	})
}

func (h *GameHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	gameID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidGameID)
		return
	}
	var req GameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.resp.Error(w, r, errInvalidBody)
		return
	}

	if err := h.service.UpdateGame(r.Context(), userID, gameID, req); err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.Success(w, http.StatusOK, "Game saved.")
}

func (h *GameHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	gameID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidGameID)
		return
	}

	if err := h.service.DeleteGame(r.Context(), userID, gameID); err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.Success(w, http.StatusOK, "Game deleted.")
}

func (h *GameHandler) CreatePlaythrough(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	gameID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidGameID)
		return
	}
	var req PlaythroughRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.resp.Error(w, r, errInvalidBody)
		return
	}

	if err := h.service.CreatePlaythrough(r.Context(), userID, gameID, req); err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.Success(w, http.StatusCreated, "Run logged.")
}

func (h *GameHandler) UpdatePlaythrough(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	playthroughID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidPlaythroughID)
		return
	}
	var req PlaythroughRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.resp.Error(w, r, errInvalidBody)
		return
	}

	if err := h.service.UpdatePlaythrough(r.Context(), userID, playthroughID, req); err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.Success(w, http.StatusOK, "Run saved.")
}

func (h *GameHandler) DeletePlaythrough(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		h.resp.Error(w, r, errUnauthenticated)
		return
	}
	playthroughID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		h.resp.Error(w, r, errInvalidPlaythroughID)
		return
	}

	if err := h.service.DeletePlaythrough(r.Context(), userID, playthroughID); err != nil {
		h.resp.Error(w, r, err)
		return
	}

	h.resp.Success(w, http.StatusOK, "Run deleted.")
}
