package handlers

import (
	"log/slog"
	"net/http"

	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

// PublicLandingHandler handles public landing page aggregation endpoints.
type PublicLandingHandler struct {
	landingSvc service.LandingAggregatorServiceInterface
}

// NewPublicLandingHandler constructs a PublicLandingHandler.
func NewPublicLandingHandler(landingSvc service.LandingAggregatorServiceInterface) *PublicLandingHandler {
	return &PublicLandingHandler{
		landingSvc: landingSvc,
	}
}

// Get handles GET /api/v1/landing
func (h *PublicLandingHandler) Get(w http.ResponseWriter, r *http.Request) {
	landing, err := h.landingSvc.GetPublicLanding(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to retrieve landing content", slog.Any("error", err))
		utils.ErrorCode(w, http.StatusInternalServerError, "FETCH_ERROR", "failed to retrieve landing content")
		return
	}

	utils.JSON(w, http.StatusOK, landing)
}
