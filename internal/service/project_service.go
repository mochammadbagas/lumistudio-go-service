package service

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

var (
	ErrProjectNotFound   = repository.ErrProjectNotFound
	ErrProjectSlugExists = repository.ErrProjectSlugExists
)

// ProjectServiceInterface defines business actions for portfolio project management and retrieval.
type ProjectServiceInterface interface {
	Create(ctx context.Context, input models.CreateProjectInput) (*models.Project, error)
	GetByID(ctx context.Context, id string) (*models.Project, error)
	GetPublishedBySlug(ctx context.Context, slug string) (*models.Project, error)
	ListPublic(ctx context.Context, filter models.ProjectFilter) ([]models.PublicProjectListItem, int64, error)
	ListAdmin(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error)
	Update(ctx context.Context, id string, input models.UpdateProjectInput) (*models.Project, error)
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, input models.ReorderProjectsInput) error
}

type ProjectService struct {
	projectRepo repository.ProjectRepository
	mediaRepo   repository.MediaRepository
	onMutateMu  sync.RWMutex
	onMutate    func()
}

func NewProjectService(projectRepo repository.ProjectRepository, mediaRepo repository.MediaRepository) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
		mediaRepo:   mediaRepo,
	}
}

// SetOnMutate registers an optional callback invoked after any successful mutation (e.g. cache invalidation).
func (s *ProjectService) SetOnMutate(fn func()) {
	s.onMutateMu.Lock()
	s.onMutate = fn
	s.onMutateMu.Unlock()
}

func (s *ProjectService) notifyMutated() {
	s.onMutateMu.RLock()
	fn := s.onMutate
	s.onMutateMu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *ProjectService) Create(ctx context.Context, input models.CreateProjectInput) (*models.Project, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	slugSource := input.Slug
	if slugSource == "" {
		slugSource = input.Name
	}
	slug := utils.GenerateSlug(slugSource)
	if slug == "" {
		errs := make(utils.ValidationErrors)
		errs.Add("slug", utils.ErrCodeInvalidFormat, "unable to generate a valid slug from name")
		return nil, errs
	}

	existing, err := s.projectRepo.GetBySlug(ctx, slug)
	if err == nil && existing != nil {
		return nil, ErrProjectSlugExists
	} else if err != nil && !errors.Is(err, repository.ErrProjectNotFound) {
		return nil, err
	}

	if err := s.verifyMediaIDs(ctx, input.BannerMediaID, input.MobileBannerMediaID); err != nil {
		return nil, err
	}

	project := &models.Project{
		ID:                  utils.NewULID(),
		Slug:                slug,
		Name:                input.Name,
		Tagline:             input.Tagline,
		Category:            input.Category,
		Year:                input.Year,
		Summary:             input.Summary,
		Challenge:           input.Challenge,
		Solution:            input.Solution,
		Deliverables:        input.Deliverables,
		Metrics:             input.Metrics,
		BannerMediaID:       input.BannerMediaID,
		MobileBannerMediaID: input.MobileBannerMediaID,
		IsFeatured:          input.IsFeatured,
		Status:              input.Status,
		SortOrder:           input.SortOrder,
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, err
	}

	s.notifyMutated()

	created, err := s.projectRepo.GetByID(ctx, project.ID)
	if err != nil {
		return project, nil
	}
	return created, nil
}

func (s *ProjectService) GetByID(ctx context.Context, id string) (*models.Project, error) {
	return s.projectRepo.GetByID(ctx, id)
}

func (s *ProjectService) GetPublishedBySlug(ctx context.Context, slug string) (*models.Project, error) {
	return s.projectRepo.GetPublishedBySlug(ctx, strings.TrimSpace(slug))
}

func (s *ProjectService) ListPublic(ctx context.Context, filter models.ProjectFilter) ([]models.PublicProjectListItem, int64, error) {
	projects, total, err := s.projectRepo.ListPublic(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	items := make([]models.PublicProjectListItem, len(projects))
	for i := range projects {
		items[i] = projects[i].ToPublicListItem()
	}
	return items, total, nil
}

func (s *ProjectService) ListAdmin(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error) {
	return s.projectRepo.ListAdmin(ctx, filter)
}

func (s *ProjectService) Update(ctx context.Context, id string, input models.UpdateProjectInput) (*models.Project, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	slug := existing.Slug
	if input.Slug != "" {
		slug = utils.GenerateSlug(input.Slug)
	}
	if slug != existing.Slug {
		other, err := s.projectRepo.GetBySlug(ctx, slug)
		if err == nil && other != nil && other.ID != id {
			return nil, ErrProjectSlugExists
		} else if err != nil && !errors.Is(err, repository.ErrProjectNotFound) {
			return nil, err
		}
	}

	if err := s.verifyMediaIDs(ctx, input.BannerMediaID, input.MobileBannerMediaID); err != nil {
		return nil, err
	}

	existing.Slug = slug
	existing.Name = input.Name
	existing.Tagline = input.Tagline
	existing.Category = input.Category
	existing.Year = input.Year
	existing.Summary = input.Summary
	existing.Challenge = input.Challenge
	existing.Solution = input.Solution
	existing.Deliverables = input.Deliverables
	existing.Metrics = input.Metrics
	existing.BannerMediaID = input.BannerMediaID
	existing.MobileBannerMediaID = input.MobileBannerMediaID
	existing.IsFeatured = input.IsFeatured
	existing.Status = input.Status
	existing.SortOrder = input.SortOrder

	if err := s.projectRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	s.notifyMutated()

	updated, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return existing, nil
	}
	return updated, nil
}

func (s *ProjectService) Delete(ctx context.Context, id string) error {
	if err := s.projectRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.notifyMutated()
	return nil
}

func (s *ProjectService) Reorder(ctx context.Context, input models.ReorderProjectsInput) error {
	if err := input.Validate(); err != nil {
		return err
	}
	if err := s.projectRepo.Reorder(ctx, input.IDs); err != nil {
		return err
	}
	s.notifyMutated()
	return nil
}

func (s *ProjectService) verifyMediaIDs(ctx context.Context, mediaIDs ...*string) error {
	if s.mediaRepo == nil {
		return nil
	}
	for _, ptr := range mediaIDs {
		if ptr == nil || *ptr == "" {
			continue
		}
		if _, err := s.mediaRepo.GetByID(ctx, *ptr); err != nil {
			if errors.Is(err, repository.ErrMediaNotFound) {
				return ErrMediaNotFound
			}
			return err
		}
	}
	return nil
}
