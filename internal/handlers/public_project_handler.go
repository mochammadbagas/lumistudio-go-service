package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type PublicProjectHandler struct {
	projectSvc service.ProjectServiceInterface
}

func NewPublicProjectHandler(projectSvc service.ProjectServiceInterface) *PublicProjectHandler {
	return &PublicProjectHandler{
		projectSvc: projectSvc,
	}
}

// List handles GET /api/v1/projects
func (h *PublicProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := parseProjectFilter(r, 10)

	projects, total, err := h.projectSvc.ListPublic(r.Context(), filter)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list public projects", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "LIST_ERROR", "failed to retrieve projects")
		return
	}

	pagination := utils.BuildPagination(filter.Page, filter.PerPage, total)
	utils.JSON(w, http.StatusOK, utils.PaginatedResponse{
		Data:       projects,
		Pagination: pagination,
	})
}

// Get handles GET /api/v1/projects/{slug}
func (h *PublicProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SLUG", "project slug is required")
		return
	}

	project, err := h.projectSvc.GetPublishedBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			utils.ErrorCode(w, http.StatusNotFound, "NOT_FOUND", "project not found")
			return
		}
		slog.ErrorContext(r.Context(), "failed to fetch project by slug", slog.String("slug", slug), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "FETCH_ERROR", "failed to fetch project")
		return
	}

	utils.JSON(w, http.StatusOK, project)
}

func parseProjectFilter(r *http.Request, defaultLimit int) models.ProjectFilter {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	limitStr := q.Get("limit")
	if limitStr == "" {
		limitStr = q.Get("per_page")
	}
	limit, _ := strconv.Atoi(limitStr)
	if limit < 1 || limit > 100 {
		limit = defaultLimit
	}

	filter := models.ProjectFilter{
		Page:     page,
		PerPage:  limit,
		Search:   strings.TrimSpace(q.Get("search")),
		Category: strings.TrimSpace(q.Get("category")),
		Status:   strings.TrimSpace(q.Get("status")),
	}

	featuredStr := q.Get("featured")
	if featuredStr == "" {
		featuredStr = q.Get("is_featured")
	}
	if featuredStr != "" {
		v := featuredStr == "true" || featuredStr == "1"
		filter.IsFeatured = &v
	}

	return filter
}
