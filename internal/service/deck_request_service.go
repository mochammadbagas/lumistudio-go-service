package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/mailer"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

const (
	defaultDeckMailTimeout   = 10 * time.Second
	defaultDeckEmailCooldown = 5 * time.Minute
)

// ErrDeckFileNotConfigured is returned when no portfolio deck PDF has been uploaded yet.
var ErrDeckFileNotConfigured = errors.New("portfolio deck file is not configured")

// ErrDeckRequestCooldown is returned when the same email recently submitted a deck request.
var ErrDeckRequestCooldown = errors.New("a deck request for this email was submitted recently; please wait before trying again")

// DeckRequestServiceInterface defines the contract for portfolio deck lead submissions.
type DeckRequestServiceInterface interface {
	Submit(ctx context.Context, input models.CreateDeckRequestInput, ipAddress string) (*models.DeckRequest, error)
	ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error)
}

// DeckRequestService orchestrates saving deck leads and sending transactional emails.
type DeckRequestService struct {
	deckRequestRepo    repository.DeckRequestRepository
	landingSectionRepo repository.LandingSectionRepository
	settingSvc         SettingServiceInterface
	mailer             mailer.Mailer
	adminEmail         string
	mailTimeout        time.Duration
}

// NewDeckRequestService constructs a DeckRequestService with a 10-second email timeout.
func NewDeckRequestService(
	deckRequestRepo repository.DeckRequestRepository,
	landingSectionRepo repository.LandingSectionRepository,
	settingSvc SettingServiceInterface,
	mailSvc mailer.Mailer,
	adminEmail string,
) *DeckRequestService {
	return &DeckRequestService{
		deckRequestRepo:    deckRequestRepo,
		landingSectionRepo: landingSectionRepo,
		settingSvc:         settingSvc,
		mailer:             mailSvc,
		adminEmail:         strings.TrimSpace(adminEmail),
		mailTimeout:        defaultDeckMailTimeout,
	}
}

// Submit validates and persists a deck request lead first, then sends the PDF download email
// to the visitor and a notification email to the studio with a bounded timeout.
// If sending the visitor email fails, email_status is updated to "failed" and the lead is retained.
func (s *DeckRequestService) Submit(ctx context.Context, input models.CreateDeckRequestInput, ipAddress string) (*models.DeckRequest, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	deckURL, err := s.resolveDeckFileURL(ctx)
	if err != nil {
		return nil, err
	}

	since := time.Now().UTC().Add(-defaultDeckEmailCooldown)
	recent, err := s.deckRequestRepo.HasRecentByEmail(ctx, input.Email, since)
	if err != nil {
		return nil, err
	}
	if recent {
		return nil, ErrDeckRequestCooldown
	}

	var ipPtr *string
	if trimmedIP := strings.TrimSpace(ipAddress); trimmedIP != "" {
		ipPtr = &trimmedIP
	}

	req := &models.DeckRequest{
		ID:          utils.NewULID(),
		Name:        input.Name,
		Email:       input.Email,
		Company:     input.Company,
		Timeline:    input.Timeline,
		EmailStatus: models.DeckRequestEmailStatusSent,
		IPAddress:   ipPtr,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.deckRequestRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	timeout := s.mailTimeout
	if timeout <= 0 {
		timeout = defaultDeckMailTimeout
	}

	mailCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := s.mailer.SendPortfolioDeckEmail(mailCtx, req.Email, req.Name, deckURL); err != nil {
		slog.ErrorContext(ctx, "failed to send portfolio deck email to visitor",
			slog.String("deck_request_id", req.ID),
			slog.String("email", req.Email),
			slog.Any("error", err),
		)
		req.EmailStatus = models.DeckRequestEmailStatusFailed
		if updateErr := s.deckRequestRepo.UpdateEmailStatus(ctx, req.ID, models.DeckRequestEmailStatusFailed); updateErr != nil {
			slog.ErrorContext(ctx, "failed to update deck request email_status to failed",
				slog.String("deck_request_id", req.ID),
				slog.Any("error", updateErr),
			)
		}
	}

	notifyEmail := s.resolveStudioNotificationEmail(ctx)
	if notifyEmail != "" {
		notifyCtx, notifyCancel := context.WithTimeout(ctx, timeout)
		defer notifyCancel()
		if err := s.mailer.SendDeckRequestNotificationEmail(
			notifyCtx,
			notifyEmail,
			req.Name,
			req.Email,
			req.Company,
			req.Timeline,
			req.EmailStatus,
		); err != nil {
			slog.ErrorContext(ctx, "failed to send deck request notification email to studio",
				slog.String("deck_request_id", req.ID),
				slog.Any("error", err),
			)
		}
	}

	return req, nil
}

// ListAdmin returns paginated deck request leads for the admin CMS.
func (s *DeckRequestService) ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error) {
	return s.deckRequestRepo.ListAdmin(ctx, filter)
}

func (s *DeckRequestService) resolveDeckFileURL(ctx context.Context) (string, error) {
	rec, err := s.landingSectionRepo.GetByKey(ctx, models.LandingSectionDeckSection)
	if err != nil {
		if errors.Is(err, repository.ErrLandingSectionNotFound) {
			return "", ErrDeckFileNotConfigured
		}
		return "", err
	}

	var section models.DeckSection
	if err := json.Unmarshal(rec.SectionValue, &section); err != nil {
		slog.ErrorContext(ctx, "failed to unmarshal deck_section JSON", slog.Any("error", err))
		return "", ErrDeckFileNotConfigured
	}

	if section.DeckFileUrl == nil || strings.TrimSpace(*section.DeckFileUrl) == "" {
		return "", ErrDeckFileNotConfigured
	}

	return strings.TrimSpace(*section.DeckFileUrl), nil
}

func (s *DeckRequestService) resolveStudioNotificationEmail(ctx context.Context) string {
	if s.settingSvc != nil {
		settings, err := s.settingSvc.GetPublicSettings(ctx)
		if err == nil && strings.TrimSpace(settings.SocialLinks.Email) != "" {
			return strings.TrimSpace(settings.SocialLinks.Email)
		}
	}
	return s.adminEmail
}
