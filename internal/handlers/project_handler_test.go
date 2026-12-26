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
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/routes"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type mockProjectRepo struct {
	items map[string]models.Project
}

func newMockProjectRepo() *mockProjectRepo {
	return &mockProjectRepo{items: make(map[string]models.Project)}
}

func (r *mockProjectRepo) Create(_ context.Context, p *models.Project) error {
	for _, existing := range r.items {
		if existing.Slug == p.Slug {
			return repository.ErrProjectSlugExists
		}
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	r.items[p.ID] = *p
	return nil
}

func (r *mockProjectRepo) GetByID(_ context.Context, id string) (*models.Project, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, repository.ErrProjectNotFound
	}
	copyP := p
	return &copyP, nil
}

func (r *mockProjectRepo) GetBySlug(_ context.Context, slug string) (*models.Project, error) {
	for _, p := range r.items {
		if p.Slug == slug {
			copyP := p
			return &copyP, nil
		}
	}
	return nil, repository.ErrProjectNotFound
}

func (r *mockProjectRepo) GetPublishedBySlug(_ context.Context, slug string) (*models.Project, error) {
	for _, p := range r.items {
		if p.Slug == slug && p.Status == models.ProjectStatusPublished {
			copyP := p
			return &copyP, nil
		}
	}
	return nil, repository.ErrProjectNotFound
}

func (r *mockProjectRepo) ListPublic(_ context.Context, _ models.ProjectFilter) ([]models.Project, int64, error) {
	var out []models.Project
	for _, p := range r.items {
		if p.Status == models.ProjectStatusPublished {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}

func (r *mockProjectRepo) ListAdmin(_ context.Context, _ models.ProjectFilter) ([]models.Project, int64, error) {
	var out []models.Project
	for _, p := range r.items {
		out = append(out, p)
	}
	return out, int64(len(out)), nil
}

func (r *mockProjectRepo) Update(_ context.Context, p *models.Project) error {
	if _, ok := r.items[p.ID]; !ok {
		return repository.ErrProjectNotFound
	}
	p.UpdatedAt = time.Now().UTC()
	r.items[p.ID] = *p
	return nil
}

func (r *mockProjectRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.items[id]; !ok {
		return repository.ErrProjectNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *mockProjectRepo) Reorder(_ context.Context, ids []string) error {
	for i, id := range ids {
		p, ok := r.items[id]
		if !ok {
			return repository.ErrProjectNotFound
		}
		p.SortOrder = i + 1
		r.items[id] = p
	}
	return nil
}

func TestProjectEndpoints_PublicAndAdminRBAC(t *testing.T) {
	userRepo := newTestUserRepo()
	adminID := utils.NewULID()
	noPermID := utils.NewULID()

	_ = userRepo.Create(context.Background(), &models.User{
		ID: adminID, Username: "proj_admin", Email: "proj_admin@test.com",
		Role: models.RoleAdmin, Status: models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), adminID, models.RoleAdmin)
	userRepo.userPerms[adminID] = []string{"projects.read", "projects.create", "projects.update", "projects.delete"}

	_ = userRepo.Create(context.Background(), &models.User{
		ID: noPermID, Username: "proj_guest", Email: "proj_guest@test.com",
		Role: models.RoleUser, Status: models.StatusActive,
	})
	_ = userRepo.AssignRole(context.Background(), noPermID, models.RoleUser)
	userRepo.userPerms[noPermID] = []string{}

	cfg := &config.Config{
		JWTSecret:      "test-secret-projects-1234567890",
		JWTAccessTTL:   15 * time.Minute,
		UploadDir:      t.TempDir(),
		AllowedOrigins: []string{"http://localhost:3000"},
	}

	projectRepo := newMockProjectRepo()
	projectSvc := service.NewProjectService(projectRepo, nil)
	adminHandler := handlers.NewAdminProjectHandler(projectSvc)
	publicHandler := handlers.NewPublicProjectHandler(projectSvc)

	router := routes.Setup(
		cfg,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil,
		adminHandler,
		publicHandler,
		nil,
		nil,
		nil,
		userRepo,
	)

	adminToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, adminID, "proj_admin", "proj_admin@test.com", models.RoleAdmin, models.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccessToken admin: %v", err)
	}
	noPermToken, err := utils.GenerateAccessToken(cfg.JWTSecret, cfg.JWTAccessTTL, noPermID, "proj_guest", "proj_guest@test.com", models.RoleUser, models.RoleUser)
	if err != nil {
		t.Fatalf("GenerateAccessToken guest: %v", err)
	}

	// 1. Forbidden without permission
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/projects", nil)
	req.Header.Set("Authorization", "Bearer "+noPermToken)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without projects.read, got %d", rec.Code)
	}

	// 2. Create project (201)
	payload := models.CreateProjectInput{
		Slug:         "legacy-funded-markets",
		Name:         "LEGACY FUNDED MARKETS",
		Tagline:      "Bold fintech visual direction",
		Category:     "Social Media Design",
		Year:         "2026",
		Summary:      "Summary",
		Challenge:    "Challenge",
		Solution:     "Solution",
		Deliverables: []string{"Art Direction"},
		Metrics:      []models.ProjectMetric{{Label: "Engagement Lift", Value: "+148%"}},
		IsFeatured:   true,
		Status:       models.ProjectStatusPublished,
		SortOrder:    1,
	}
	body, _ := json.Marshal(payload)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/projects", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var created models.Project
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created project: %v", err)
	}

	// 3. Public list & detail
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects?page=1&limit=10&featured=true", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on public list, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/legacy-funded-markets", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on public detail, got %d", rec.Code)
	}

	// 4. Reorder
	reorderBody, _ := json.Marshal(models.ReorderProjectsInput{IDs: []string{created.ID}})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/projects/reorder", bytes.NewReader(reorderBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on reorder, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Delete
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/admin/projects/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d: %s", rec.Code, rec.Body.String())
	}
}
