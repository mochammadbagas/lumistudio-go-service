package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type stubProjectRepo struct {
	projects  map[string]models.Project
	reordered []string
}

func newStubProjectRepo() *stubProjectRepo {
	return &stubProjectRepo{projects: make(map[string]models.Project)}
}

func (r *stubProjectRepo) Create(_ context.Context, p *models.Project) error {
	for _, existing := range r.projects {
		if existing.Slug == p.Slug {
			return repository.ErrProjectSlugExists
		}
	}
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	r.projects[p.ID] = *p
	return nil
}

func (r *stubProjectRepo) GetByID(_ context.Context, id string) (*models.Project, error) {
	p, ok := r.projects[id]
	if !ok {
		return nil, repository.ErrProjectNotFound
	}
	copyP := p
	return &copyP, nil
}

func (r *stubProjectRepo) GetBySlug(_ context.Context, slug string) (*models.Project, error) {
	for _, p := range r.projects {
		if p.Slug == slug {
			copyP := p
			return &copyP, nil
		}
	}
	return nil, repository.ErrProjectNotFound
}

func (r *stubProjectRepo) GetPublishedBySlug(_ context.Context, slug string) (*models.Project, error) {
	for _, p := range r.projects {
		if p.Slug == slug && p.Status == models.ProjectStatusPublished {
			copyP := p
			return &copyP, nil
		}
	}
	return nil, repository.ErrProjectNotFound
}

func (r *stubProjectRepo) ListPublic(_ context.Context, _ models.ProjectFilter) ([]models.Project, int64, error) {
	var out []models.Project
	for _, p := range r.projects {
		if p.Status == models.ProjectStatusPublished {
			out = append(out, p)
		}
	}
	return out, int64(len(out)), nil
}

func (r *stubProjectRepo) ListAdmin(_ context.Context, _ models.ProjectFilter) ([]models.Project, int64, error) {
	var out []models.Project
	for _, p := range r.projects {
		out = append(out, p)
	}
	return out, int64(len(out)), nil
}

func (r *stubProjectRepo) Update(_ context.Context, p *models.Project) error {
	if _, ok := r.projects[p.ID]; !ok {
		return repository.ErrProjectNotFound
	}
	p.UpdatedAt = time.Now().UTC()
	r.projects[p.ID] = *p
	return nil
}

func (r *stubProjectRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.projects[id]; !ok {
		return repository.ErrProjectNotFound
	}
	delete(r.projects, id)
	return nil
}

func (r *stubProjectRepo) Reorder(_ context.Context, ids []string) error {
	for _, id := range ids {
		if _, ok := r.projects[id]; !ok {
			return repository.ErrProjectNotFound
		}
	}
	r.reordered = append([]string(nil), ids...)
	return nil
}

type stubMediaRepoForProject struct {
	items map[string]models.Media
}

func (m *stubMediaRepoForProject) Create(_ context.Context, _ *models.Media) error { return nil }
func (m *stubMediaRepoForProject) GetByID(_ context.Context, id string) (*models.Media, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, repository.ErrMediaNotFound
	}
	return &item, nil
}
func (m *stubMediaRepoForProject) List(_ context.Context, _, _ int32) ([]models.Media, int64, error) {
	return nil, 0, nil
}
func (m *stubMediaRepoForProject) Delete(_ context.Context, _ string) error { return nil }
func (m *stubMediaRepoForProject) IsInUse(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func TestProjectService_CRUDAndReorder(t *testing.T) {
	ctx := context.Background()
	repo := newStubProjectRepo()
	mediaID := utils.NewULID()
	mediaRepo := &stubMediaRepoForProject{
		items: map[string]models.Media{
			mediaID: {ID: mediaID, URL: "https://media.lumistd.com/banner.webp"},
		},
	}
	svc := service.NewProjectService(repo, mediaRepo)

	// 1. Missing media fails
	missingID := utils.NewULID()
	_, err := svc.Create(ctx, models.CreateProjectInput{
		Name:          "Test Project",
		Tagline:       "Tagline",
		Category:      "Branding",
		Year:          "2026",
		Summary:       "Summary",
		Challenge:     "Challenge",
		Solution:      "Solution",
		BannerMediaID: &missingID,
		Status:        models.ProjectStatusPublished,
	})
	if !errors.Is(err, service.ErrMediaNotFound) {
		t.Fatalf("expected ErrMediaNotFound, got %v", err)
	}

	// 2. Create with auto-generated slug
	created, err := svc.Create(ctx, models.CreateProjectInput{
		Name:          "Legacy Funded Markets",
		Tagline:       "Tagline",
		Category:      "Branding",
		Year:          "2026",
		Summary:       "Summary",
		Challenge:     "Challenge",
		Solution:      "Solution",
		BannerMediaID: &mediaID,
		IsFeatured:    true,
		Status:        models.ProjectStatusPublished,
		SortOrder:     1,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.Slug != "legacy-funded-markets" {
		t.Errorf("expected slug legacy-funded-markets, got %s", created.Slug)
	}

	// 3. Duplicate slug fails
	_, err = svc.Create(ctx, models.CreateProjectInput{
		Name:      "Legacy Funded Markets",
		Tagline:   "Tagline 2",
		Category:  "Branding",
		Year:      "2026",
		Summary:   "Summary",
		Challenge: "Challenge",
		Solution:  "Solution",
	})
	if !errors.Is(err, service.ErrProjectSlugExists) {
		t.Fatalf("expected ErrProjectSlugExists, got %v", err)
	}

	// 4. ListPublic returns summary items
	pubItems, total, err := svc.ListPublic(ctx, models.ProjectFilter{Page: 1, PerPage: 10})
	if err != nil || total != 1 || len(pubItems) != 1 {
		t.Fatalf("expected 1 public item, got len=%d total=%d err=%v", len(pubItems), total, err)
	}

	// 5. Reorder
	if err := svc.Reorder(ctx, models.ReorderProjectsInput{IDs: []string{created.ID}}); err != nil {
		t.Fatalf("Reorder failed: %v", err)
	}
	if len(repo.reordered) != 1 || repo.reordered[0] != created.ID {
		t.Errorf("expected reordered IDs to contain %s, got %v", created.ID, repo.reordered)
	}

	// 6. Delete
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := svc.GetByID(ctx, created.ID); !errors.Is(err, service.ErrProjectNotFound) {
		t.Fatalf("expected ErrProjectNotFound after delete, got %v", err)
	}
}
