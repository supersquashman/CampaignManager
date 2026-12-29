package missions

import (
	"net/http"
	"strconv"

	"campaign/internal/httpx"
	"campaign/internal/users"
)

type Handler struct{ svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{svc: s} }

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/missions/{status}", h.list)
	mux.HandleFunc("POST /api/missions", h.create)
	mux.HandleFunc("PUT /api/missions/{id}", h.update)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	st, ok := ParseStatus(r.PathValue("status"))
	if !ok {
		httpx.Error(w, http.StatusNotFound, "unknown mission status")
		return
	}
	items, err := h.svc.List(r.Context(), st)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "could not load missions") //possibly remove?
		httpx.WriteFailure(w, err)                                                // logs the cause
		return
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var draft Mission
	if err := httpx.DecodeJSON(w, r, &draft); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	actor, _ := users.FromContext(r.Context()) // always set behind auth.Require
	created, err := h.svc.Create(r.Context(), actor, draft)
	if err != nil {
		httpx.WriteFailure(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, created)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "unknown mission")
		return
	}
	var draft Mission
	if err := httpx.DecodeJSON(w, r, &draft); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	draft.ID = id
	actor, _ := users.FromContext(r.Context())
	updated, err := h.svc.Update(r.Context(), actor, draft)
	if err != nil {
		httpx.WriteFailure(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, updated)
}
