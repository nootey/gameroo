package game

import (
	"gameroo/internal/apperr"
	"gameroo/internal/middleware"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

var (
	errUnauthenticated = apperr.New(apperr.KindUnauthorized, "unauthenticated")
	errInvalidGameID   = apperr.New(apperr.KindInvalid, "invalid game id")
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
	r.Get("/playthroughs", h.ListPlaythroughs)
	r.Get("/stats", h.GetStats)
	r.Get("/{id}", h.GetGame)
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
