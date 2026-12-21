package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type AdminProjectHandler struct {
	projectSvc service.ProjectServiceInterface
}

func NewAdminProjectHandler(projectSvc service.ProjectServiceInterface) *AdminProjectHandler {
	return &AdminProjectHandler{
		projectSvc: projectSvc,
	}
}

// List handles GET /api/v1/admin/projects
func (h *AdminProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := parseProjectFilter(r, 20)

	projects, total, err := h.projectSvc.ListAdmin(r.Context(), filter)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list admin projects", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "LIST_ERROR", "failed to retrieve projects")
		return
	}

	pagination := utils.BuildPagination(filter.Page, filter.PerPage, total)
	utils.JSON(w, http.StatusOK, utils.PaginatedResponse{
		Data:       projects,
		Pagination: pagination,
	})
}

// Get handles GET /api/v1/admin/projects/{id}
func (h *AdminProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if !utils.IsValidULID(id) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_ID", "invalid project ID, must be a 26-character ULID")
		return
	}

	project, err := h.projectSvc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			utils.ErrorCode(w, http.StatusNotFound, "NOT_FOUND", "project not found")
			return
		}
		slog.ErrorContext(r.Context(), "failed to fetch project by ID", slog.String("id", id), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "FETCH_ERROR", "failed to fetch project")
		return
	}

	utils.JSON(w, http.StatusOK, project)
}

// Create handles POST /api/v1/admin/projects
func (h *AdminProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CreateProjectInput
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.HandleDecodeError(w, err)
		return
	}

	project, err := h.projectSvc.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrProjectSlugExists) {
			utils.ErrorCode(w, http.StatusConflict, "SLUG_EXISTS", err.Error())
			return
		}
		if errors.Is(err, service.ErrMediaNotFound) {
			utils.ErrorCode(w, http.StatusBadRequest, "MEDIA_NOT_FOUND", "specified banner or mobile banner media does not exist")
			return
		}
		utils.ValidationError(w, err)
		return
	}

	utils.JSON(w, http.StatusCreated, project)
}

// Update handles PUT /api/v1/admin/projects/{id}
func (h *AdminProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if !utils.IsValidULID(id) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_ID", "invalid project ID, must be a 26-character ULID")
		return
	}

	var input models.UpdateProjectInput
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.HandleDecodeError(w, err)
		return
	}

	project, err := h.projectSvc.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			utils.ErrorCode(w, http.StatusNotFound, "NOT_FOUND", "project not found")
			return
		}
		if errors.Is(err, service.ErrProjectSlugExists) {
			utils.ErrorCode(w, http.StatusConflict, "SLUG_EXISTS", err.Error())
			return
		}
		if errors.Is(err, service.ErrMediaNotFound) {
			utils.ErrorCode(w, http.StatusBadRequest, "MEDIA_NOT_FOUND", "specified banner or mobile banner media does not exist")
			return
		}
		utils.ValidationError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, project)
}

// Delete handles DELETE /api/v1/admin/projects/{id}
func (h *AdminProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if !utils.IsValidULID(id) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_ID", "invalid project ID, must be a 26-character ULID")
		return
	}

	if err := h.projectSvc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			utils.ErrorCode(w, http.StatusNotFound, "NOT_FOUND", "project not found")
			return
		}
		slog.ErrorContext(r.Context(), "failed to delete project", slog.String("id", id), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "DELETE_ERROR", "failed to delete project")
		return
	}

	utils.JSON(w, http.StatusOK, map[string]string{
		"message": "project deleted successfully",
	})
}

// Reorder handles PUT /api/v1/admin/projects/reorder
func (h *AdminProjectHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	var input models.ReorderProjectsInput
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.HandleDecodeError(w, err)
		return
	}

	if err := h.projectSvc.Reorder(r.Context(), input); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			utils.ErrorCode(w, http.StatusNotFound, "NOT_FOUND", "one or more projects not found")
			return
		}
		utils.ValidationError(w, err)
		return
	}

	utils.JSON(w, http.StatusOK, map[string]string{
		"message": "projects reordered successfully",
	})
}
