package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
	"github.com/mochammadbagas/lumistudio-go-service/internal/handlers"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/routes"
)

type stubLandingAggregatorSvc struct {
	resp *models.PublicLandingResponse
	err  error
}

func (s *stubLandingAggregatorSvc) GetPublicLanding(ctx context.Context) (*models.PublicLandingResponse, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.resp, nil
}

func (s *stubLandingAggregatorSvc) InvalidateCache() {}

func TestPublicLandingHandler_Get(t *testing.T) {
	defaults := models.DefaultLandingSectionsMap()
	stub := &stubLandingAggregatorSvc{
		resp: &models.PublicLandingResponse{
			Hero:             defaults[models.LandingSectionHero].(models.HeroSection),
			About:            defaults[models.LandingSectionAbout].(models.AboutSection),
			FounderProfile:   defaults[models.LandingSectionFounderProfile].(models.FounderProfileSection),
			ServicesSection:  defaults[models.LandingSectionServicesSection].(models.ServicesSection),
			NumbersSection:   defaults[models.LandingSectionNumbersSection].(models.NumbersSection),
			WorkflowSection:  defaults[models.LandingSectionWorkflowSection].(models.WorkflowSection),
			ProjectsSection:  defaults[models.LandingSectionProjectsSection].(models.ProjectsSectionHeader),
			FeaturedProjects: []models.Project{},
			DeckSection:      defaults[models.LandingSectionDeckSection].(models.DeckSection).ToPublicDeckSection(),
			ClientsSection:   defaults[models.LandingSectionClientsSection].(models.ClientsSection),
			CTASection: models.PublicLandingCTASection{
				Eyebrow: "Start a Project",
				Email:   "hello@lumistd.com",
			},
			FooterSection: models.PublicLandingFooterSection{
				Summary:   "Lumi Studio summary",
				Copyright: "© 2026 Lumi Studio",
				Columns:   defaults[models.LandingSectionFooterSection].(models.FooterSection).Columns,
			},
		},
	}

	publicLandingHandler := handlers.NewPublicLandingHandler(stub)
	cfg := &config.Config{
		UploadDir:      t.TempDir(),
		AllowedOrigins: []string{"http://localhost:3000"},
	}

	router := routes.Setup(
		cfg,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil,
		publicLandingHandler,
		nil, nil, nil, nil, nil, nil,
	)

	// 1. Success 200 OK without authentication
	req := httptest.NewRequest(http.MethodGet, "/api/v1/landing", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	for _, key := range []string{
		"hero", "about", "founderProfile", "servicesSection", "numbersSection",
		"workflowSection", "projectsSection", "featuredProjects", "deckSection",
		"clientsSection", "ctaSection", "footerSection",
	} {
		if _, ok := payload[key]; !ok {
			t.Errorf("missing expected root key %q", key)
		}
	}
	deck := payload["deckSection"].(map[string]any)
	if _, leaked := deck["deckFileUrl"]; leaked {
		t.Fatalf("deckFileUrl must not be present in public landing response")
	}

	// 2. Service error returns 500 JSON error envelope
	stub.err = errors.New("database unavailable")
	reqErr := httptest.NewRequest(http.MethodGet, "/api/v1/landing", nil)
	recErr := httptest.NewRecorder()
	router.ServeHTTP(recErr, reqErr)

	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d", recErr.Code)
	}
}
