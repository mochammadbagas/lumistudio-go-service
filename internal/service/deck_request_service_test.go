package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
)

type memDeckRequestRepo struct {
	items      []models.DeckRequest
	createErr  error
	lastFilter models.DeckRequestFilter
}

func (m *memDeckRequestRepo) Create(ctx context.Context, req *models.DeckRequest) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.items = append(m.items, *req)
	return nil
}

func (m *memDeckRequestRepo) GetByID(ctx context.Context, id string) (*models.DeckRequest, error) {
	for i := range m.items {
		if m.items[i].ID == id {
			cp := m.items[i]
			return &cp, nil
		}
	}
	return nil, repository.ErrDeckRequestNotFound
}

func (m *memDeckRequestRepo) UpdateEmailStatus(ctx context.Context, id string, status string) error {
	for i := range m.items {
		if m.items[i].ID == id {
			m.items[i].EmailStatus = status
			return nil
		}
	}
	return repository.ErrDeckRequestNotFound
}

func (m *memDeckRequestRepo) HasRecentByEmail(ctx context.Context, email string, since time.Time) (bool, error) {
	for _, item := range m.items {
		if strings.EqualFold(item.Email, strings.TrimSpace(email)) && !item.CreatedAt.Before(since) {
			return true, nil
		}
	}
	return false, nil
}

func (m *memDeckRequestRepo) ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error) {
	m.lastFilter = filter
	return m.items, int64(len(m.items)), nil
}

type stubDeckLandingRepo struct {
	record *models.LandingSectionRecord
	err    error
}

func (s *stubDeckLandingRepo) List(ctx context.Context) ([]models.LandingSectionRecord, error) {
	return nil, nil
}

func (s *stubDeckLandingRepo) GetByKey(ctx context.Context, key string) (*models.LandingSectionRecord, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.record == nil {
		return nil, repository.ErrLandingSectionNotFound
	}
	return s.record, nil
}

func (s *stubDeckLandingRepo) Upsert(ctx context.Context, record *models.LandingSectionRecord) error {
	return nil
}

type stubDeckSettingSvc struct {
	email string
}

func (s *stubDeckSettingSvc) ListAdmin(ctx context.Context) ([]models.SettingItem, error) {
	return nil, nil
}
func (s *stubDeckSettingSvc) GetByKeyAdmin(ctx context.Context, key string) (*models.SettingItem, error) {
	return nil, nil
}
func (s *stubDeckSettingSvc) UpdateByKey(ctx context.Context, key string, rawValue json.RawMessage, adminUserID string) (*models.SettingItem, error) {
	return nil, nil
}
func (s *stubDeckSettingSvc) GetPublicSettings(ctx context.Context) (*models.PublicSettingsResponse, error) {
	return &models.PublicSettingsResponse{
		SocialLinks: models.SocialLinksSetting{Email: s.email},
	}, nil
}
func (s *stubDeckSettingSvc) GetMaintenanceMode(ctx context.Context) (models.MaintenanceModeSetting, error) {
	return models.MaintenanceModeSetting{}, nil
}
func (s *stubDeckSettingSvc) UploadAsset(ctx context.Context, slot, fileURL, adminUserID string) (string, error) {
	return "", nil
}
func (s *stubDeckSettingSvc) DeleteAsset(ctx context.Context, slot, adminUserID string) (string, error) {
	return "", nil
}

type recordingMailer struct {
	deckCalls   int
	notifyCalls int
	lastDeckURL string
	lastAdmin   string
	lastStatus  string
	deckErr     error
	notifyErr   error
}

func (r *recordingMailer) SendResetPasswordEmail(ctx context.Context, toEmail, resetLink string) error {
	return nil
}
func (r *recordingMailer) SendVerificationEmail(ctx context.Context, toEmail, verifyLink string) error {
	return nil
}
func (r *recordingMailer) SendEmailChangeEmail(ctx context.Context, toNewEmail, confirmLink string) error {
	return nil
}
func (r *recordingMailer) SendEmailChangeAlert(ctx context.Context, toOldEmail, newEmail string) error {
	return nil
}
func (r *recordingMailer) SendPortfolioDeckEmail(ctx context.Context, toEmail, recipientName, deckDownloadURL string) error {
	r.deckCalls++
	r.lastDeckURL = deckDownloadURL
	return r.deckErr
}
func (r *recordingMailer) SendDeckRequestNotificationEmail(ctx context.Context, toAdminEmail, name, email, company, timeline, emailStatus string) error {
	r.notifyCalls++
	r.lastAdmin = toAdminEmail
	r.lastStatus = emailStatus
	return r.notifyErr
}

func makeDeckSectionRecord(deckURL *string) *models.LandingSectionRecord {
	raw, _ := json.Marshal(models.DeckSection{DeckFileUrl: deckURL})
	return &models.LandingSectionRecord{
		SectionKey:   models.LandingSectionDeckSection,
		SectionValue: raw,
	}
}

func TestDeckRequestService_Submit_Success(t *testing.T) {
	url := "https://cdn.example.com/private/deck-2026.pdf"
	repo := &memDeckRequestRepo{}
	landingRepo := &stubDeckLandingRepo{record: makeDeckSectionRecord(&url)}
	settings := &stubDeckSettingSvc{email: "hello@lumistd.com"}
	mail := &recordingMailer{}

	svc := NewDeckRequestService(repo, landingRepo, settings, mail, "fallback@example.com")
	req, err := svc.Submit(context.Background(), models.CreateDeckRequestInput{
		Name:     "Budi Santoso",
		Email:    "Budi@Example.com",
		Company:  "PT Kreatif",
		Timeline: "1 – 2 Months",
	}, "127.0.0.1")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if req.EmailStatus != models.DeckRequestEmailStatusSent {
		t.Errorf("expected email_status 'sent', got %q", req.EmailStatus)
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected 1 stored lead, got %d", len(repo.items))
	}
	if mail.deckCalls != 1 || mail.lastDeckURL != url {
		t.Errorf("expected 1 deck email with URL %q, got calls=%d url=%q", url, mail.deckCalls, mail.lastDeckURL)
	}
	if mail.notifyCalls != 1 || mail.lastAdmin != "hello@lumistd.com" || mail.lastStatus != "sent" {
		t.Errorf("unexpected notification call: calls=%d admin=%q status=%q", mail.notifyCalls, mail.lastAdmin, mail.lastStatus)
	}
}

func TestDeckRequestService_Submit_EmailFailureRetainsLead(t *testing.T) {
	url := "https://cdn.example.com/private/deck-2026.pdf"
	repo := &memDeckRequestRepo{}
	landingRepo := &stubDeckLandingRepo{record: makeDeckSectionRecord(&url)}
	mail := &recordingMailer{deckErr: errors.New("smtp timeout")}

	svc := NewDeckRequestService(repo, landingRepo, nil, mail, "admin@lumistd.com")
	req, err := svc.Submit(context.Background(), models.CreateDeckRequestInput{
		Name:  "Siti",
		Email: "siti@example.com",
	}, "10.0.0.1")

	if err != nil {
		t.Fatalf("expected lead submission to succeed despite email error, got: %v", err)
	}
	if req.EmailStatus != models.DeckRequestEmailStatusFailed {
		t.Errorf("expected returned email_status 'failed', got %q", req.EmailStatus)
	}
	if len(repo.items) != 1 || repo.items[0].EmailStatus != models.DeckRequestEmailStatusFailed {
		t.Fatalf("expected persisted lead with email_status 'failed', got %+v", repo.items)
	}
	if mail.notifyCalls != 1 || mail.lastAdmin != "admin@lumistd.com" || mail.lastStatus != "failed" {
		t.Errorf("expected fallback admin notification with failed status, got calls=%d admin=%q status=%q", mail.notifyCalls, mail.lastAdmin, mail.lastStatus)
	}
}

func TestDeckRequestService_Submit_NoDeckFileReturnsError(t *testing.T) {
	repo := &memDeckRequestRepo{}
	landingRepo := &stubDeckLandingRepo{record: nil}
	mail := &recordingMailer{}

	svc := NewDeckRequestService(repo, landingRepo, nil, mail, "admin@lumistd.com")
	_, err := svc.Submit(context.Background(), models.CreateDeckRequestInput{
		Name:  "Andi",
		Email: "andi@example.com",
	}, "")

	if !errors.Is(err, ErrDeckFileNotConfigured) {
		t.Fatalf("expected ErrDeckFileNotConfigured, got: %v", err)
	}
	if len(repo.items) != 0 {
		t.Errorf("expected no lead stored when deck file is missing")
	}
	if mail.deckCalls != 0 || mail.notifyCalls != 0 {
		t.Errorf("expected no emails sent when deck file is missing")
	}
}

func TestDeckRequestService_ListAdmin(t *testing.T) {
	repo := &memDeckRequestRepo{
		items: []models.DeckRequest{
			{ID: "01HZYX1234567890ABCDEFGHJK", Name: "Budi", Email: "budi@example.com", EmailStatus: "sent"},
		},
	}
	svc := NewDeckRequestService(repo, &stubDeckLandingRepo{}, nil, &recordingMailer{}, "")

	filter := models.DeckRequestFilter{Page: 2, PerPage: 10, Search: "budi", EmailStatus: "sent"}
	items, total, err := svc.ListAdmin(context.Background(), filter)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 item, got total=%d len=%d", total, len(items))
	}
	if repo.lastFilter != filter {
		t.Errorf("expected filter %+v to be forwarded, got %+v", filter, repo.lastFilter)
	}
}

func TestDeckRequestService_EmailCooldown(t *testing.T) {
	deckURL := "https://cdn.example.com/deck.pdf"
	rawDeck, _ := json.Marshal(models.DeckSection{DeckFileUrl: &deckURL})
	repo := &memDeckRequestRepo{}
	mail := &recordingMailer{}
	svc := NewDeckRequestService(repo, &stubDeckLandingRepo{
		record: &models.LandingSectionRecord{
			SectionKey:   models.LandingSectionDeckSection,
			SectionValue: rawDeck,
		},
	}, &stubDeckSettingSvc{email: "studio@example.com"}, mail, "admin@example.com")

	input := models.CreateDeckRequestInput{
		Name:  "Siti",
		Email: "siti@example.com",
	}
	if _, err := svc.Submit(context.Background(), input, "127.0.0.1"); err != nil {
		t.Fatalf("first submit failed: %v", err)
	}
	if _, err := svc.Submit(context.Background(), input, "127.0.0.2"); !errors.Is(err, ErrDeckRequestCooldown) {
		t.Fatalf("expected ErrDeckRequestCooldown on second submit within cooldown, got %v", err)
	}
	if mail.deckCalls != 1 {
		t.Fatalf("expected only 1 visitor email sent, got %d", mail.deckCalls)
	}
}
