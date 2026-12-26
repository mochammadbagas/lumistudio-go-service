package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
	"github.com/mochammadbagas/lumistudio-go-service/internal/handlers"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/routes"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type stubDeckRequestSvc struct {
	submitResp *models.DeckRequest
	submitErr  error
	listItems  []models.DeckRequest
	listTotal  int64
	listErr    error
	lastFilter models.DeckRequestFilter
}

func (s *stubDeckRequestSvc) Submit(ctx context.Context, input models.CreateDeckRequestInput, ipAddress string) (*models.DeckRequest, error) {
	if s.submitErr != nil {
		return nil, s.submitErr
	}
	return s.submitResp, nil
}

func (s *stubDeckRequestSvc) ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error) {
	s.lastFilter = filter
	if s.listErr != nil {
		return nil, 0, s.listErr
	}
	return s.listItems, s.listTotal, nil
}

func TestDeckRequestEndpoints_PublicAndAdminRBAC(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:      "test-secret-deck-requests-key-12345",
		JWTAccessTTL:   15 * time.Minute,
		UploadDir:      t.TempDir(),
		AllowedOrigins: []string{"http://localhost:3000"},
	}

	userRepo := newTestUserRepo()
	readerID := utils.NewULID()
	guestID := utils.NewULID()

	_ = userRepo.Create(context.Background(), &models.User{
		ID: readerID, Username: "deck_reader", Email: "deck_reader@test.com",
		Role: models.RoleAdmin, Status: models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), readerID, models.RoleAdmin)
	userRepo.userPerms[readerID] = []string{"landing.read"}

	_ = userRepo.Create(context.Background(), &models.User{
		ID: guestID, Username: "deck_guest", Email: "deck_guest@test.com",
		Role: models.RoleUser, Status: models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), guestID, models.RoleUser)
	userRepo.userPerms[guestID] = []string{}

	stub := &stubDeckRequestSvc{
		submitResp: &models.DeckRequest{
			ID:          utils.NewULID(),
			Name:        "Budi",
			Email:       "budi@example.com",
			EmailStatus: models.DeckRequestEmailStatusSent,
			CreatedAt:   time.Now().UTC(),
		},
		listItems: []models.DeckRequest{
			{ID: utils.NewULID(), Name: "Budi", Email: "budi@example.com", EmailStatus: models.DeckRequestEmailStatusSent, CreatedAt: time.Now().UTC()},
		},
		listTotal: 1,
	}

	publicHandler := handlers.NewPublicDeckRequestHandler(stub)
	adminHandler := handlers.NewAdminDeckRequestHandler(stub)

	router := routes.Setup(
		cfg,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
		publicHandler,
		adminHandler,
		nil,
		userRepo,
	)

	readerToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, readerID, "deck_reader", "deck_reader@test.com", models.RoleAdmin, models.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccessToken reader: %v", err)
	}
	guestToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, guestID, "deck_guest", "deck_guest@test.com", models.RoleUser, models.RoleUser)
	if err != nil {
		t.Fatalf("GenerateAccessToken guest: %v", err)
	}

	// 1. Public POST /api/v1/deck-requests -> 201 Created
	body := bytes.NewBufferString(`{"name":"Budi","email":"budi@example.com","company":"Acme","timeline":"1 – 2 Months"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/deck-requests", body)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "198.51.100.10:12345"
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Public POST validation error -> 400 Bad Request
	verrs := make(utils.ValidationErrors)
	verrs.Add("email", utils.ErrCodeInvalidEmail, "must be a valid email address")
	stub.submitErr = verrs
	req400 := httptest.NewRequest(http.MethodPost, "/api/v1/deck-requests", bytes.NewBufferString(`{"name":"Budi","email":"invalid"}`))
	req400.Header.Set("Content-Type", "application/json")
	req400.RemoteAddr = "198.51.100.10:12345"
	rec400 := httptest.NewRecorder()
	router.ServeHTTP(rec400, req400)
	if rec400.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", rec400.Code, rec400.Body.String())
	}

	// 3. Public POST when deck file is not configured -> 503 Service Unavailable
	stub.submitErr = service.ErrDeckFileNotConfigured
	req503 := httptest.NewRequest(http.MethodPost, "/api/v1/deck-requests", bytes.NewBufferString(`{"name":"Budi","email":"budi@example.com"}`))
	req503.Header.Set("Content-Type", "application/json")
	req503.RemoteAddr = "198.51.100.10:12345"
	rec503 := httptest.NewRecorder()
	router.ServeHTTP(rec503, req503)
	if rec503.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 Service Unavailable, got %d: %s", rec503.Code, rec503.Body.String())
	}
	stub.submitErr = nil

	// 4. Public POST rate limit -> 429 Too Many Requests after 5 requests/minute from same IP
	var lastCode int
	for i := 0; i < 3; i++ {
		reqRL := httptest.NewRequest(http.MethodPost, "/api/v1/deck-requests", bytes.NewBufferString(`{"name":"Budi","email":"budi@example.com"}`))
		reqRL.Header.Set("Content-Type", "application/json")
		reqRL.RemoteAddr = "198.51.100.10:12345"
		recRL := httptest.NewRecorder()
		router.ServeHTTP(recRL, reqRL)
		lastCode = recRL.Code
	}
	if lastCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests after exceeding rate limit, got %d", lastCode)
	}

	// 5. Admin GET without auth -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/admin/deck-requests", nil)
	recUnauth := httptest.NewRecorder()
	router.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", recUnauth.Code)
	}

	// 6. Admin GET without landing.read -> 403
	reqForbid := httptest.NewRequest(http.MethodGet, "/api/v1/admin/deck-requests", nil)
	reqForbid.Header.Set("Authorization", "Bearer "+guestToken)
	recForbid := httptest.NewRecorder()
	router.ServeHTTP(recForbid, reqForbid)
	if recForbid.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden, got %d", recForbid.Code)
	}

	// 7. Admin GET with invalid email_status -> 400
	reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/admin/deck-requests?email_status=unknown", nil)
	reqBad.Header.Set("Authorization", "Bearer "+readerToken)
	recBad := httptest.NewRecorder()
	router.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d", recBad.Code)
	}

	// 8. Admin GET with landing.read -> 200 OK paginated
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/admin/deck-requests?page=1&limit=10&search=budi&email_status=sent", nil)
	reqOK.Header.Set("Authorization", "Bearer "+readerToken)
	recOK := httptest.NewRecorder()
	router.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", recOK.Code, recOK.Body.String())
	}
	var resp utils.PaginatedResponse
	if err := json.Unmarshal(recOK.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if stub.lastFilter.Search != "budi" || stub.lastFilter.EmailStatus != "sent" || stub.lastFilter.PerPage != 10 {
		t.Errorf("unexpected parsed filter: %+v", stub.lastFilter)
	}
}
