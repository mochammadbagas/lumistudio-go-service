package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mochammadbagas/lumistudio-go-service/internal/middleware"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/storage"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

const (
	multipartOverhead  int64 = 64 << 10
	multipartMemoryCap int64 = 4 << 20
)

type AdminLandingHandler struct {
	svc     service.LandingSectionServiceInterface
	storage storage.Storage
}

func NewAdminLandingHandler(svc service.LandingSectionServiceInterface, store ...storage.Storage) *AdminLandingHandler {
	var s storage.Storage
	if len(store) > 0 {
		s = store[0]
	}
	return &AdminLandingHandler{svc: svc, storage: s}
}

// ListSections handles GET /api/v1/admin/landing/sections
func (h *AdminLandingHandler) ListSections(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAdmin(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list landing sections", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "LIST_ERROR", "failed to retrieve landing sections")
		return
	}
	utils.JSON(w, http.StatusOK, items)
}

// GetSection handles GET /api/v1/admin/landing/sections/{key}
func (h *AdminLandingHandler) GetSection(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(chi.URLParam(r, "key"))
	item, err := h.svc.GetByKeyAdmin(r.Context(), key)
	if err != nil {
		if errors.Is(err, service.ErrInvalidLandingSectionKey) {
			utils.ErrorCode(w, http.StatusNotFound, "LANDING_SECTION_NOT_FOUND", err.Error())
			return
		}
		slog.ErrorContext(r.Context(), "failed to fetch landing section", slog.String("key", key), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "FETCH_ERROR", "failed to fetch landing section")
		return
	}
	utils.JSON(w, http.StatusOK, item)
}

// UpdateSection handles PUT /api/v1/admin/landing/sections/{key}
func (h *AdminLandingHandler) UpdateSection(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(chi.URLParam(r, "key"))

	var input models.UpdateLandingSectionInput
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.HandleDecodeError(w, err)
		return
	}

	adminUserID := middleware.GetUserIDFromContext(r.Context())
	if adminUserID == "" {
		utils.ErrorCode(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	item, orphanedURLs, err := h.svc.UpdateByKey(r.Context(), key, input.Value, adminUserID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidLandingSectionKey) {
			utils.ErrorCode(w, http.StatusNotFound, "LANDING_SECTION_NOT_FOUND", err.Error())
			return
		}
		var valErr utils.ValidationErrors
		if errors.As(err, &valErr) {
			utils.ValidationError(w, err)
			return
		}
		slog.ErrorContext(r.Context(), "failed to update landing section", slog.String("key", key), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "UPDATE_ERROR", "failed to update landing section")
		return
	}

	if h.storage != nil {
		for _, orphanURL := range orphanedURLs {
			if isOwnedLandingAsset(orphanURL, "credential") ||
				isOwnedLandingAsset(orphanURL, "service_card") ||
				isOwnedLandingAsset(orphanURL, "client_logo") {
				if delErr := h.storage.Delete(r.Context(), orphanURL); delErr != nil {
					slog.WarnContext(r.Context(), "failed to delete orphaned landing asset", slog.String("old_url", orphanURL), slog.Any("error", delErr))
				}
			}
		}
	}

	utils.JSON(w, http.StatusOK, item)
}

// UploadHeroMascot handles POST /api/v1/admin/landing/hero/mascot
func (h *AdminLandingHandler) UploadHeroMascot(w http.ResponseWriter, r *http.Request) {
	h.handleDirectUpload(w, r, "hero_mascot", 5<<20, false, nil, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetHeroMascot(ctx, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"mascotImageUrl": fileURL}
	})
}

// DeleteHeroMascot handles DELETE /api/v1/admin/landing/hero/mascot
func (h *AdminLandingHandler) DeleteHeroMascot(w http.ResponseWriter, r *http.Request) {
	h.handleDirectDelete(w, r, "hero_mascot", "hero mascot deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearHeroMascot(ctx, adminID)
	})
}

// UploadAboutMascot handles POST /api/v1/admin/landing/about/mascot
func (h *AdminLandingHandler) UploadAboutMascot(w http.ResponseWriter, r *http.Request) {
	h.handleDirectUpload(w, r, "about_mascot", 5<<20, false, nil, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetAboutMascot(ctx, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"mascotImageUrl": fileURL}
	})
}

// DeleteAboutMascot handles DELETE /api/v1/admin/landing/about/mascot
func (h *AdminLandingHandler) DeleteAboutMascot(w http.ResponseWriter, r *http.Request) {
	h.handleDirectDelete(w, r, "about_mascot", "about mascot deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearAboutMascot(ctx, adminID)
	})
}

// UploadFounderPhoto handles POST /api/v1/admin/landing/founder/photo
func (h *AdminLandingHandler) UploadFounderPhoto(w http.ResponseWriter, r *http.Request) {
	h.handleDirectUpload(w, r, "founder_photo", 5<<20, false, nil, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetFounderPhoto(ctx, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"photoUrl": fileURL}
	})
}

// DeleteFounderPhoto handles DELETE /api/v1/admin/landing/founder/photo
func (h *AdminLandingHandler) DeleteFounderPhoto(w http.ResponseWriter, r *http.Request) {
	h.handleDirectDelete(w, r, "founder_photo", "founder photo deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearFounderPhoto(ctx, adminID)
	})
}

// UploadCredentialLogo handles POST /api/v1/admin/landing/founder/credentials/{index}/logo
func (h *AdminLandingHandler) UploadCredentialLogo(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(strings.TrimSpace(chi.URLParam(r, "index")))
	if err != nil || idx < 0 {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CREDENTIAL_INDEX", "credential index must be a non-negative integer")
		return
	}
	preCheck := func(ctx context.Context) error {
		return h.svc.ValidateCredentialIndex(ctx, idx)
	}
	h.handleDirectUpload(w, r, "credential", 5<<20, false, preCheck, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetCredentialLogo(ctx, idx, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]any{"index": idx, "logoUrl": fileURL}
	})
}

// DeleteCredentialLogo handles DELETE /api/v1/admin/landing/founder/credentials/{index}/logo
func (h *AdminLandingHandler) DeleteCredentialLogo(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(strings.TrimSpace(chi.URLParam(r, "index")))
	if err != nil || idx < 0 {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CREDENTIAL_INDEX", "credential index must be a non-negative integer")
		return
	}
	h.handleDirectDelete(w, r, "credential", "credential logo deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearCredentialLogo(ctx, idx, adminID)
	})
}

// UploadAmbientImage handles POST /api/v1/admin/landing/ambient/{slot}
func (h *AdminLandingHandler) UploadAmbientImage(w http.ResponseWriter, r *http.Request) {
	slot := strings.TrimSpace(chi.URLParam(r, "slot"))
	if !models.IsValidAmbientSlot(slot) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_AMBIENT_SLOT", "invalid ambient slot; allowed: 1, 2")
		return
	}
	h.handleDirectUpload(w, r, "ambient_"+slot, 5<<20, false, nil, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetAmbientImage(ctx, slot, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"slot": slot, "url": fileURL}
	})
}

// DeleteAmbientImage handles DELETE /api/v1/admin/landing/ambient/{slot}
func (h *AdminLandingHandler) DeleteAmbientImage(w http.ResponseWriter, r *http.Request) {
	slot := strings.TrimSpace(chi.URLParam(r, "slot"))
	if !models.IsValidAmbientSlot(slot) {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_AMBIENT_SLOT", "invalid ambient slot; allowed: 1, 2")
		return
	}
	h.handleDirectDelete(w, r, "ambient_"+slot, "ambient image deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearAmbientImage(ctx, slot, adminID)
	})
}

// UploadServiceCardImage handles POST /api/v1/admin/landing/services/cards/{key}/image
func (h *AdminLandingHandler) UploadServiceCardImage(w http.ResponseWriter, r *http.Request) {
	cardKey := strings.TrimSpace(chi.URLParam(r, "key"))
	if cardKey == "" {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SERVICE_CARD_KEY", "service card key is required")
		return
	}
	preCheck := func(ctx context.Context) error {
		return h.svc.ValidateServiceCardKey(ctx, cardKey)
	}
	h.handleDirectUpload(w, r, "service_card", 5<<20, false, preCheck, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetServiceCardImage(ctx, cardKey, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"key": cardKey, "imageUrl": fileURL}
	})
}

// DeleteServiceCardImage handles DELETE /api/v1/admin/landing/services/cards/{key}/image
func (h *AdminLandingHandler) DeleteServiceCardImage(w http.ResponseWriter, r *http.Request) {
	cardKey := strings.TrimSpace(chi.URLParam(r, "key"))
	if cardKey == "" {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SERVICE_CARD_KEY", "service card key is required")
		return
	}
	h.handleDirectDelete(w, r, "service_card", "service card image deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearServiceCardImage(ctx, cardKey, adminID)
	})
}

// UploadClientBrandLogo handles POST /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo
func (h *AdminLandingHandler) UploadClientBrandLogo(w http.ResponseWriter, r *http.Request) {
	groupKey := strings.TrimSpace(chi.URLParam(r, "groupKey"))
	brandKey := strings.TrimSpace(chi.URLParam(r, "brandKey"))
	if groupKey == "" || brandKey == "" {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CLIENT_BRAND_KEY", "groupKey and brandKey are required")
		return
	}
	preCheck := func(ctx context.Context) error {
		return h.svc.ValidateClientBrandKey(ctx, groupKey, brandKey)
	}
	h.handleDirectUpload(w, r, "client_logo", 5<<20, false, preCheck, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetClientBrandLogo(ctx, groupKey, brandKey, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"groupKey": groupKey, "brandKey": brandKey, "logoUrl": fileURL}
	})
}

// DeleteClientBrandLogo handles DELETE /api/v1/admin/landing/clients/groups/{groupKey}/brands/{brandKey}/logo
func (h *AdminLandingHandler) DeleteClientBrandLogo(w http.ResponseWriter, r *http.Request) {
	groupKey := strings.TrimSpace(chi.URLParam(r, "groupKey"))
	brandKey := strings.TrimSpace(chi.URLParam(r, "brandKey"))
	if groupKey == "" || brandKey == "" {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CLIENT_BRAND_KEY", "groupKey and brandKey are required")
		return
	}
	h.handleDirectDelete(w, r, "client_logo", "client brand logo deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearClientBrandLogo(ctx, groupKey, brandKey, adminID)
	})
}

// UploadDeckFile handles POST /api/v1/admin/landing/deck/file
func (h *AdminLandingHandler) UploadDeckFile(w http.ResponseWriter, r *http.Request) {
	h.handleDirectUpload(w, r, "deck_file", 25<<20, true, nil, func(ctx context.Context, fileURL, adminID string) (string, error) {
		return h.svc.SetDeckFile(ctx, fileURL, adminID)
	}, func(fileURL string) any {
		return map[string]string{"deckFileUrl": fileURL}
	})
}

// DeleteDeckFile handles DELETE /api/v1/admin/landing/deck/file
func (h *AdminLandingHandler) DeleteDeckFile(w http.ResponseWriter, r *http.Request) {
	h.handleDirectDelete(w, r, "deck_file", "deck file deleted successfully", func(ctx context.Context, adminID string) (string, error) {
		return h.svc.ClearDeckFile(ctx, adminID)
	})
}

func (h *AdminLandingHandler) handleDirectUpload(
	w http.ResponseWriter,
	r *http.Request,
	prefix string,
	maxSize int64,
	isPDF bool,
	preCheckFn func(ctx context.Context) error,
	persistFn func(ctx context.Context, fileURL, adminID string) (oldURL string, err error),
	respFn func(fileURL string) any,
) {
	adminUserID := middleware.GetUserIDFromContext(r.Context())
	if adminUserID == "" {
		utils.ErrorCode(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if h.storage == nil {
		utils.ErrorCode(w, http.StatusInternalServerError, "STORAGE_UNAVAILABLE", "file storage is not configured")
		return
	}

	if preCheckFn != nil {
		if err := preCheckFn(r.Context()); err != nil {
			if errors.Is(err, service.ErrInvalidCredentialIndex) {
				utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CREDENTIAL_INDEX", err.Error())
				return
			}
			if errors.Is(err, service.ErrInvalidAmbientSlot) {
				utils.ErrorCode(w, http.StatusBadRequest, "INVALID_AMBIENT_SLOT", err.Error())
				return
			}
			if errors.Is(err, service.ErrInvalidServiceCardKey) {
				utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SERVICE_CARD_KEY", err.Error())
				return
			}
			if errors.Is(err, service.ErrInvalidClientBrandKey) {
				utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CLIENT_BRAND_KEY", err.Error())
				return
			}
			slog.ErrorContext(r.Context(), "failed landing upload pre-check", slog.String("prefix", prefix), slog.Any("error", err))
			utils.ErrorCode(w, http.StatusInternalServerError, "FETCH_ERROR", "failed to validate upload target")
			return
		}
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxSize+multipartOverhead)
	if err := r.ParseMultipartForm(multipartMemoryCap); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			utils.ErrorCode(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "uploaded file exceeds maximum allowed size")
			return
		}
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_MULTIPART", "invalid multipart form payload")
		return
	}
	if r.MultipartForm != nil {
		defer func() {
			_ = r.MultipartForm.RemoveAll()
		}()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		utils.ErrorCode(w, http.StatusBadRequest, "FILE_REQUIRED", "file field is required")
		return
	}
	defer file.Close()

	if header.Size > maxSize {
		utils.ErrorCode(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "uploaded file exceeds maximum allowed size")
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_FILE", "failed to read file header")
		return
	}

	mimeType, ok := validateLandingAssetFile(ext, buf[:n], isPDF)
	if !ok {
		utils.ErrorCode(w, http.StatusBadRequest, "INVALID_MIME", "invalid file type or spoofed content")
		return
	}

	seeker, ok := file.(io.Seeker)
	if !ok {
		utils.ErrorCode(w, http.StatusInternalServerError, "STREAM_ERROR", "file stream does not support seek")
		return
	}
	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		utils.ErrorCode(w, http.StatusInternalServerError, "STREAM_ERROR", "failed to process file stream")
		return
	}

	uniqueName := fmt.Sprintf("landing_%s_%s%s", prefix, utils.NewULID(), ext)
	fileURL, err := h.storage.Upload(r.Context(), file, uniqueName, mimeType)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to upload landing asset", slog.String("prefix", prefix), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "UPLOAD_ERROR", "failed to upload asset")
		return
	}

	oldURL, err := persistFn(r.Context(), fileURL, adminUserID)
	if err != nil {
		if delErr := h.storage.Delete(r.Context(), fileURL); delErr != nil {
			slog.WarnContext(r.Context(), "failed to rollback uploaded landing asset", slog.String("file_url", fileURL), slog.Any("error", delErr))
		}
		if errors.Is(err, service.ErrInvalidCredentialIndex) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CREDENTIAL_INDEX", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidAmbientSlot) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_AMBIENT_SLOT", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidServiceCardKey) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SERVICE_CARD_KEY", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidClientBrandKey) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CLIENT_BRAND_KEY", err.Error())
			return
		}
		slog.ErrorContext(r.Context(), "failed to persist landing asset", slog.String("prefix", prefix), slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "UPDATE_ERROR", "failed to save landing asset")
		return
	}

	if oldURL != "" && oldURL != fileURL && isOwnedLandingAsset(oldURL, prefix) {
		if delErr := h.storage.Delete(r.Context(), oldURL); delErr != nil {
			slog.WarnContext(r.Context(), "failed to delete old landing asset", slog.String("old_url", oldURL), slog.Any("error", delErr))
		}
	}

	utils.JSON(w, http.StatusOK, respFn(fileURL))
}

func (h *AdminLandingHandler) handleDirectDelete(
	w http.ResponseWriter,
	r *http.Request,
	expectedPrefix string,
	successMessage string,
	clearFn func(ctx context.Context, adminID string) (oldURL string, err error),
) {
	adminUserID := middleware.GetUserIDFromContext(r.Context())
	if adminUserID == "" {
		utils.ErrorCode(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	oldURL, err := clearFn(r.Context(), adminUserID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentialIndex) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CREDENTIAL_INDEX", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidAmbientSlot) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_AMBIENT_SLOT", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidServiceCardKey) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_SERVICE_CARD_KEY", err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidClientBrandKey) {
			utils.ErrorCode(w, http.StatusBadRequest, "INVALID_CLIENT_BRAND_KEY", err.Error())
			return
		}
		slog.ErrorContext(r.Context(), "failed to delete landing asset", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "DELETE_ERROR", "failed to delete asset")
		return
	}

	if oldURL != "" && h.storage != nil && isOwnedLandingAsset(oldURL, expectedPrefix) {
		if delErr := h.storage.Delete(r.Context(), oldURL); delErr != nil {
			slog.WarnContext(r.Context(), "failed to delete old landing asset from storage", slog.String("old_url", oldURL), slog.Any("error", delErr))
		}
	}

	utils.JSON(w, http.StatusOK, map[string]string{
		"message": successMessage,
	})
}

func isOwnedLandingAsset(fileURL, expectedPrefix string) bool {
	if expectedPrefix == "" {
		return false
	}
	key := storage.ExtractKey(fileURL)
	return strings.HasPrefix(key, "landing_"+expectedPrefix+"_")
}

func validateLandingAssetFile(ext string, header []byte, isPDF bool) (string, bool) {
	if isPDF {
		if ext == ".pdf" && bytes.HasPrefix(header, []byte("%PDF-")) {
			return "application/pdf", true
		}
		return "", false
	}

	detected := http.DetectContentType(header)
	switch detected {
	case "image/jpeg":
		if ext == ".jpg" || ext == ".jpeg" {
			return detected, true
		}
	case "image/png":
		if ext == ".png" {
			return detected, true
		}
	case "image/webp":
		if ext == ".webp" {
			return detected, true
		}
	case "image/gif":
		if ext == ".gif" {
			return detected, true
		}
	}
	return "", false
}
