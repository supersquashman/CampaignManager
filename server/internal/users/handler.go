package users

import (
	"net/http"

	"campaign/internal/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (handler *Handler) Register(router *http.ServeMux) {
	router.HandleFunc("GET /api/users", handler.list)
}

func (handler *Handler) list(writer http.ResponseWriter, request *http.Request) {
	summaries, failure := handler.service.Summaries(request.Context())
	if failure != nil {
		httpx.WriteFailure(writer, failure)
		return
	}
	httpx.JSON(writer, http.StatusOK, summaries)
}
