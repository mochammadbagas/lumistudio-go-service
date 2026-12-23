package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
)

const defaultLandingCacheTTL = 30 * time.Second

// LandingAggregatorServiceInterface defines the public landing page aggregator contract.
type LandingAggregatorServiceInterface interface {
	GetPublicLanding(ctx context.Context) (*models.PublicLandingResponse, error)
	InvalidateCache()
}

// LandingAggregatorService aggregates landing_sections, featured projects, and global settings
// into a single cached response matching the 12-root-key frontend landing contract.
type LandingAggregatorService struct {
	landingSectionRepo repository.LandingSectionRepository
	projectRepo        repository.ProjectRepository
	settingSvc         SettingServiceInterface

	mu            sync.RWMutex
	cachedLanding *models.PublicLandingResponse
	cacheExpiry   time.Time
	cacheVersion  uint64
	cacheTTL      time.Duration
}

// NewLandingAggregatorService constructs a LandingAggregatorService with a 30-second in-memory cache.
func NewLandingAggregatorService(
	landingSectionRepo repository.LandingSectionRepository,
	projectRepo repository.ProjectRepository,
	settingSvc SettingServiceInterface,
) *LandingAggregatorService {
	return &LandingAggregatorService{
		landingSectionRepo: landingSectionRepo,
		projectRepo:        projectRepo,
		settingSvc:         settingSvc,
		cacheTTL:           defaultLandingCacheTTL,
	}
}

// InvalidateCache clears the cached public landing payload and bumps the cache version
// so any in-flight fetch started before invalidation will not repopulate stale data.
func (s *LandingAggregatorService) InvalidateCache() {
	s.mu.Lock()
	s.cacheVersion++
	s.cachedLanding = nil
	s.cacheExpiry = time.Time{}
	s.mu.Unlock()
}

// GetPublicLanding returns the complete landing page payload, serving from cache when fresh.
func (s *LandingAggregatorService) GetPublicLanding(ctx context.Context) (*models.PublicLandingResponse, error) {
	now := time.Now().UTC()

	s.mu.RLock()
	if s.cachedLanding != nil && now.Before(s.cacheExpiry) {
		cp := *s.cachedLanding
		if s.cachedLanding.FeaturedProjects != nil {
			cp.FeaturedProjects = make([]models.Project, len(s.cachedLanding.FeaturedProjects))
			copy(cp.FeaturedProjects, s.cachedLanding.FeaturedProjects)
		}
		s.mu.RUnlock()
		return &cp, nil
	}
	version := s.cacheVersion
	s.mu.RUnlock()

	records, err := s.landingSectionRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	defaults := models.DefaultLandingSectionsMap()
	resp := buildDefaultPublicLanding(defaults)
	for _, rec := range records {
		applyLandingSectionRecord(ctx, &resp, rec.SectionKey, rec.SectionValue)
	}

	var projectsEnabled = true
	if s.settingSvc != nil {
		settings, err := s.settingSvc.GetPublicSettings(ctx)
		if err != nil {
			return nil, err
		}
		resp.CTASection.Email = settings.SocialLinks.Email
		resp.FooterSection.Summary = settings.SiteProfile.Description
		resp.FooterSection.Copyright = settings.SiteProfile.FooterText
		projectsEnabled = settings.FeatureFlags.ProjectsSectionEnabled
	}

	resp.FeaturedProjects = []models.Project{}
	if projectsEnabled && s.projectRepo != nil {
		featured := true
		projects, _, err := s.projectRepo.ListPublic(ctx, models.ProjectFilter{
			Page:       1,
			PerPage:    100,
			IsFeatured: &featured,
		})
		if err != nil {
			return nil, err
		}
		if projects != nil {
			resp.FeaturedProjects = projects
		}
	}

	if resp.FooterSection.Columns == nil {
		resp.FooterSection.Columns = []models.FooterColumn{}
	}

	s.mu.Lock()
	if s.cacheVersion == version {
		cp := resp
		if resp.FeaturedProjects != nil {
			cp.FeaturedProjects = make([]models.Project, len(resp.FeaturedProjects))
			copy(cp.FeaturedProjects, resp.FeaturedProjects)
		}
		s.cachedLanding = &cp
		s.cacheExpiry = time.Now().UTC().Add(s.cacheTTL)
	}
	s.mu.Unlock()

	return &resp, nil
}

func buildDefaultPublicLanding(defaults map[string]any) models.PublicLandingResponse {
	var resp models.PublicLandingResponse

	if v, ok := defaults[models.LandingSectionHero].(models.HeroSection); ok {
		resp.Hero = v
	}
	if v, ok := defaults[models.LandingSectionAbout].(models.AboutSection); ok {
		resp.About = v
	}
	if v, ok := defaults[models.LandingSectionFounderProfile].(models.FounderProfileSection); ok {
		resp.FounderProfile = v
	}
	if v, ok := defaults[models.LandingSectionServicesSection].(models.ServicesSection); ok {
		resp.ServicesSection = v
	}
	if v, ok := defaults[models.LandingSectionNumbersSection].(models.NumbersSection); ok {
		resp.NumbersSection = v
	}
	if v, ok := defaults[models.LandingSectionWorkflowSection].(models.WorkflowSection); ok {
		resp.WorkflowSection = v
	}
	if v, ok := defaults[models.LandingSectionProjectsSection].(models.ProjectsSectionHeader); ok {
		resp.ProjectsSection = v
	}
	if v, ok := defaults[models.LandingSectionDeckSection].(models.DeckSection); ok {
		resp.DeckSection = v.ToPublicDeckSection()
	}
	if v, ok := defaults[models.LandingSectionClientsSection].(models.ClientsSection); ok {
		resp.ClientsSection = v
	}
	if v, ok := defaults[models.LandingSectionCTASection].(models.CTASection); ok {
		resp.CTASection = models.PublicLandingCTASection{
			Eyebrow:           v.Eyebrow,
			HeadlinePrefix:    v.HeadlinePrefix,
			HeadlineHighlight: v.HeadlineHighlight,
			HeadlineSuffix:    v.HeadlineSuffix,
			Description:       v.Description,
			PrimaryCtaLabel:   v.PrimaryCtaLabel,
		}
	}
	if v, ok := defaults[models.LandingSectionFooterSection].(models.FooterSection); ok {
		resp.FooterSection = models.PublicLandingFooterSection{
			Columns: v.Columns,
		}
	}
	resp.FeaturedProjects = []models.Project{}
	return resp
}

func applyLandingSectionRecord(ctx context.Context, resp *models.PublicLandingResponse, key string, raw json.RawMessage) {
	logUnmarshalErr := func(err error) {
		slog.WarnContext(ctx, "failed to unmarshal landing section; using default",
			slog.String("section_key", key),
			slog.Any("error", err),
		)
	}

	switch key {
	case models.LandingSectionHero:
		var v models.HeroSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.Hero = v
	case models.LandingSectionAbout:
		var v models.AboutSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.About = v
	case models.LandingSectionFounderProfile:
		var v models.FounderProfileSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.FounderProfile = v
	case models.LandingSectionServicesSection:
		var v models.ServicesSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.ServicesSection = v
	case models.LandingSectionNumbersSection:
		var v models.NumbersSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.NumbersSection = v
	case models.LandingSectionWorkflowSection:
		var v models.WorkflowSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.WorkflowSection = v
	case models.LandingSectionProjectsSection:
		var v models.ProjectsSectionHeader
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.ProjectsSection = v
	case models.LandingSectionDeckSection:
		var v models.DeckSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.DeckSection = v.ToPublicDeckSection()
	case models.LandingSectionClientsSection:
		var v models.ClientsSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.ClientsSection = v
	case models.LandingSectionCTASection:
		var v models.CTASection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.CTASection = models.PublicLandingCTASection{
			Eyebrow:           v.Eyebrow,
			HeadlinePrefix:    v.HeadlinePrefix,
			HeadlineHighlight: v.HeadlineHighlight,
			HeadlineSuffix:    v.HeadlineSuffix,
			Description:       v.Description,
			PrimaryCtaLabel:   v.PrimaryCtaLabel,
			Email:             resp.CTASection.Email,
		}
	case models.LandingSectionFooterSection:
		var v models.FooterSection
		if err := json.Unmarshal(raw, &v); err != nil {
			logUnmarshalErr(err)
			return
		}
		resp.FooterSection.Columns = v.Columns
	}
}
