package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

// AdminDeckRequestHandler handles admin lead listing endpoints for portfolio deck requests.
type AdminDeckRequestHandler struct {
	deckRequestSvc service.DeckRequestServiceInterface
}

// NewAdminDeckRequestHandler constructs an AdminDeckRequestHandler.
func NewAdminDeckRequestHandler(deckRequestSvc service.DeckRequestServiceInterface) *AdminDeckRequestHandler {
	return &AdminDeckRequestHandler{
		deckRequestSvc: deckRequestSvc,
	}
}

// List handles GET /api/v1/admin/deck-requests
func (h *AdminDeckRequestHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page := 1
	if p, err := strconv.Atoi(strings.TrimSpace(q.Get("page"))); err == nil && p > 0 {
		page = p
	}

	perPage := 20
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		if l, err := strconv.Atoi(rawLimit); err == nil && l > 0 {
			perPage = l
		}
	} else if rawPerPage := strings.TrimSpace(q.Get("per_page")); rawPerPage != "" {
		if l, err := strconv.Atoi(rawPerPage); err == nil && l > 0 {
			perPage = l
		}
	}
	if perPage > 100 {
		perPage = 100
	}

	emailStatus := strings.TrimSpace(q.Get("email_status"))
	if emailStatus != "" && !models.IsValidDeckRequestEmailStatus(emailStatus) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_EMAIL_STATUS", "email_status must be 'sent' or 'failed'")
		return
	}

	filter := models.DeckRequestFilter{
		Page:        page,
		PerPage:     perPage,
		Search:      strings.TrimSpace(q.Get("search")),
		EmailStatus: emailStatus,
	}

	items, total, err := h.deckRequestSvc.ListAdmin(r.Context(), filter)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list deck requests", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "LIST_ERROR", "failed to retrieve deck requests")
		return
	}

	utils.JSON(w, http.StatusOK, utils.PaginatedResponse{
		Data:       items,
		Pagination: utils.BuildPagination(page, perPage, total),
	})
}
