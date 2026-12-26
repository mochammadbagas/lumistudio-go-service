package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/mochammadbagas/lumistudio-go-service/internal/middleware"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

// PublicDeckRequestHandler handles public portfolio deck request form submissions.
type PublicDeckRequestHandler struct {
	deckRequestSvc service.DeckRequestServiceInterface
}

// NewPublicDeckRequestHandler constructs a PublicDeckRequestHandler.
func NewPublicDeckRequestHandler(deckRequestSvc service.DeckRequestServiceInterface) *PublicDeckRequestHandler {
	return &PublicDeckRequestHandler{
		deckRequestSvc: deckRequestSvc,
	}
}

// Create handles POST /api/v1/deck-requests
func (h *PublicDeckRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.CreateDeckRequestInput
	if err := utils.DecodeJSON(w, r, &input); err != nil {
		utils.HandleDecodeError(w, err)
		return
	}

	ip := middleware.GetClientIP(r)
	req, err := h.deckRequestSvc.Submit(r.Context(), input, ip)
	if err != nil {
		if errors.Is(err, service.ErrDeckFileNotConfigured) {
			utils.ErrorCode(w, http.StatusServiceUnavailable, "DECK_NOT_AVAILABLE", "portfolio deck is currently unavailable")
			return
		}
		if errors.Is(err, service.ErrDeckRequestCooldown) {
			utils.ErrorCode(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", err.Error())
			return
		}
		var verrs utils.ValidationErrors
		if errors.As(err, &verrs) {
			utils.ValidationError(w, verrs)
			return
		}
		slog.ErrorContext(r.Context(), "failed to submit deck request", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "SUBMIT_ERROR", "failed to submit deck request")
		return
	}

	utils.JSON(w, http.StatusCreated, map[string]string{
		"id":           req.ID,
		"email_status": req.EmailStatus,
		"message":      "deck request submitted successfully",
	})
}
