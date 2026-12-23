package service_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
)

type countingLandingSectionRepo struct {
	*mockLandingSectionRepo
	listCalls int
}

func (r *countingLandingSectionRepo) List(ctx context.Context) ([]models.LandingSectionRecord, error) {
	r.listCalls++
	return r.mockLandingSectionRepo.List(ctx)
}

type countingProjectRepo struct {
	*stubProjectRepo
	listPublicCalls int
}

func (r *countingProjectRepo) ListPublic(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error) {
	r.listPublicCalls++
	return r.stubProjectRepo.ListPublic(ctx, filter)
}

type mockPublicSettingsSvc struct {
	settings models.PublicSettingsResponse
}

func (m *mockPublicSettingsSvc) ListAdmin(ctx context.Context) ([]models.SettingItem, error) {
	return nil, nil
}
func (m *mockPublicSettingsSvc) GetByKeyAdmin(ctx context.Context, key string) (*models.SettingItem, error) {
	return nil, nil
}
func (m *mockPublicSettingsSvc) UpdateByKey(ctx context.Context, key string, rawValue json.RawMessage, adminUserID string) (*models.SettingItem, error) {
	return nil, nil
}
func (m *mockPublicSettingsSvc) GetPublicSettings(ctx context.Context) (*models.PublicSettingsResponse, error) {
	cp := m.settings
	return &cp, nil
}
func (m *mockPublicSettingsSvc) GetMaintenanceMode(ctx context.Context) (models.MaintenanceModeSetting, error) {
	return m.settings.MaintenanceMode, nil
}
func (m *mockPublicSettingsSvc) UploadAsset(ctx context.Context, slot, fileURL, adminUserID string) (string, error) {
	return "", nil
}
func (m *mockPublicSettingsSvc) DeleteAsset(ctx context.Context, slot, adminUserID string) (string, error) {
	return "", nil
}

func TestLandingAggregatorService_AggregatesAll12KeysAndStripsDeckFileUrl(t *testing.T) {
	ctx := context.Background()
	sectionRepo := &countingLandingSectionRepo{mockLandingSectionRepo: newMockLandingSectionRepo()}
	projectRepo := &countingProjectRepo{stubProjectRepo: newStubProjectRepo()}

	// Seed a hero override and a deck_section with a private deckFileUrl
	privateDeckURL := "https://storage.example.com/private/lumi-deck-2026.pdf"
	defaults := models.DefaultLandingSectionsMap()
	deck := defaults[models.LandingSectionDeckSection].(models.DeckSection)
	deck.DeckFileUrl = &privateDeckURL
	deckJSON, _ := json.Marshal(deck)
	_ = sectionRepo.Upsert(ctx, &models.LandingSectionRecord{
		ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		SectionKey:   models.LandingSectionDeckSection,
		SectionValue: deckJSON,
		UpdatedAt:    time.Now().UTC(),
	})

	hero := defaults[models.LandingSectionHero].(models.HeroSection)
	hero.Eyebrow = "Custom Hero Eyebrow"
	heroJSON, _ := json.Marshal(hero)
	_ = sectionRepo.Upsert(ctx, &models.LandingSectionRecord{
		ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAW",
		SectionKey:   models.LandingSectionHero,
		SectionValue: heroJSON,
		UpdatedAt:    time.Now().UTC(),
	})

	// Seed 1 published featured project and 1 draft featured project
	_ = projectRepo.Create(ctx, &models.Project{
		ID:         "01ARZ3NDEKTSV4RRFFQ69G5FAX",
		Slug:       "featured-published",
		Name:       "Featured Published",
		Tagline:    "Tagline",
		Category:   "Branding",
		Year:       "2026",
		Summary:    "Summary",
		Challenge:  "Challenge",
		Solution:   "Solution",
		IsFeatured: true,
		Status:     models.ProjectStatusPublished,
		SortOrder:  1,
	})
	_ = projectRepo.Create(ctx, &models.Project{
		ID:         "01ARZ3NDEKTSV4RRFFQ69G5FAY",
		Slug:       "featured-draft",
		Name:       "Featured Draft",
		Tagline:    "Tagline",
		Category:   "Branding",
		Year:       "2026",
		Summary:    "Summary",
		Challenge:  "Challenge",
		Solution:   "Solution",
		IsFeatured: true,
		Status:     models.ProjectStatusDraft,
		SortOrder:  2,
	})

	settings := models.DefaultPublicSettings()
	settings.SiteProfile.Description = "Studio summary from settings"
	settings.SiteProfile.FooterText = "© 2026 Lumi Studio"
	settings.SocialLinks.Email = "hello@lumistd.com"
	settings.FeatureFlags.ProjectsSectionEnabled = true
	settingSvc := &mockPublicSettingsSvc{settings: settings}

	agg := service.NewLandingAggregatorService(sectionRepo, projectRepo, settingSvc)

	resp, err := agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("GetPublicLanding error: %v", err)
	}

	if resp.Hero.Eyebrow != "Custom Hero Eyebrow" {
		t.Fatalf("expected overridden hero eyebrow, got %q", resp.Hero.Eyebrow)
	}
	if resp.CTASection.Email != "hello@lumistd.com" {
		t.Fatalf("expected cta email from settings, got %q", resp.CTASection.Email)
	}
	if resp.FooterSection.Summary != "Studio summary from settings" {
		t.Fatalf("expected footer summary from settings, got %q", resp.FooterSection.Summary)
	}
	if resp.FooterSection.Copyright != "© 2026 Lumi Studio" {
		t.Fatalf("expected footer copyright from settings, got %q", resp.FooterSection.Copyright)
	}
	if len(resp.FeaturedProjects) != 1 || resp.FeaturedProjects[0].Slug != "featured-published" {
		t.Fatalf("expected 1 published featured project, got %+v", resp.FeaturedProjects)
	}

	// Verify serialized JSON contains all 12 root keys and does NOT expose deckFileUrl
	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal error: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}
	expectedKeys := []string{
		"hero", "about", "founderProfile", "servicesSection", "numbersSection",
		"workflowSection", "projectsSection", "featuredProjects", "deckSection",
		"clientsSection", "ctaSection", "footerSection",
	}
	for _, k := range expectedKeys {
		if _, ok := root[k]; !ok {
			t.Errorf("missing root key %q in landing response", k)
		}
	}
	deckMap := root["deckSection"].(map[string]any)
	if _, leaked := deckMap["deckFileUrl"]; leaked {
		t.Fatalf("security violation: deckFileUrl leaked in public landing response")
	}
}

func TestLandingAggregatorService_RespectsProjectsFeatureFlag(t *testing.T) {
	ctx := context.Background()
	sectionRepo := &countingLandingSectionRepo{mockLandingSectionRepo: newMockLandingSectionRepo()}
	projectRepo := &countingProjectRepo{stubProjectRepo: newStubProjectRepo()}
	_ = projectRepo.Create(ctx, &models.Project{
		ID:         "01ARZ3NDEKTSV4RRFFQ69G5FAX",
		Slug:       "featured-published",
		Name:       "Featured Published",
		Tagline:    "Tagline",
		Category:   "Branding",
		Year:       "2026",
		Summary:    "Summary",
		Challenge:  "Challenge",
		Solution:   "Solution",
		IsFeatured: true,
		Status:     models.ProjectStatusPublished,
		SortOrder:  1,
	})

	settings := models.DefaultPublicSettings()
	settings.FeatureFlags.ProjectsSectionEnabled = false
	settingSvc := &mockPublicSettingsSvc{settings: settings}

	agg := service.NewLandingAggregatorService(sectionRepo, projectRepo, settingSvc)

	resp, err := agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("GetPublicLanding error: %v", err)
	}
	if resp.FeaturedProjects == nil || len(resp.FeaturedProjects) != 0 {
		t.Fatalf("expected empty featuredProjects slice when flag disabled, got %+v", resp.FeaturedProjects)
	}
	if projectRepo.listPublicCalls != 0 {
		t.Fatalf("expected project repo not to be queried when flag disabled, got %d calls", projectRepo.listPublicCalls)
	}
}

func TestLandingAggregatorService_CacheAndInvalidationHooks(t *testing.T) {
	ctx := context.Background()
	sectionRepo := &countingLandingSectionRepo{mockLandingSectionRepo: newMockLandingSectionRepo()}
	projectRepo := &countingProjectRepo{stubProjectRepo: newStubProjectRepo()}
	settingRepo := newMockSettingRepo()

	settingSvc := service.NewSettingService(settingRepo, nil)
	landingSectionSvc := service.NewLandingSectionService(sectionRepo)
	projectSvc := service.NewProjectService(projectRepo, nil)

	agg := service.NewLandingAggregatorService(sectionRepo, projectRepo, settingSvc)
	landingSectionSvc.SetOnMutate(agg.InvalidateCache)
	projectSvc.SetOnMutate(agg.InvalidateCache)
	settingSvc.SetOnMutate(agg.InvalidateCache)

	// 1. Cold fetch populates cache
	if _, err := agg.GetPublicLanding(ctx); err != nil {
		t.Fatalf("first GetPublicLanding: %v", err)
	}
	if sectionRepo.listCalls != 1 || projectRepo.listPublicCalls != 1 {
		t.Fatalf("expected 1/1 repo calls, got sections=%d projects=%d", sectionRepo.listCalls, projectRepo.listPublicCalls)
	}

	// 2. Second fetch hits cache
	if _, err := agg.GetPublicLanding(ctx); err != nil {
		t.Fatalf("second GetPublicLanding: %v", err)
	}
	if sectionRepo.listCalls != 1 || projectRepo.listPublicCalls != 1 {
		t.Fatalf("expected cached response (1/1 calls), got sections=%d projects=%d", sectionRepo.listCalls, projectRepo.listPublicCalls)
	}

	// 3. Updating a landing section invalidates cache
	defaults := models.DefaultLandingSectionsMap()
	hero := defaults[models.LandingSectionHero].(models.HeroSection)
	hero.Eyebrow = "Updated Eyebrow"
	rawHero, _ := json.Marshal(hero)
	if _, _, err := landingSectionSvc.UpdateByKey(ctx, models.LandingSectionHero, rawHero, "admin-id"); err != nil {
		t.Fatalf("UpdateByKey hero: %v", err)
	}
	resp, err := agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("third GetPublicLanding: %v", err)
	}
	if sectionRepo.listCalls != 2 || resp.Hero.Eyebrow != "Updated Eyebrow" {
		t.Fatalf("expected cache miss after section update (calls=2, eyebrow=Updated Eyebrow), got calls=%d eyebrow=%q", sectionRepo.listCalls, resp.Hero.Eyebrow)
	}

	// 4. Creating a project invalidates cache
	_, err = projectSvc.Create(ctx, models.CreateProjectInput{
		Name:       "New Featured",
		Tagline:    "Tagline",
		Category:   "Design",
		Year:       "2026",
		Summary:    "Summary",
		Challenge:  "Challenge",
		Solution:   "Solution",
		IsFeatured: true,
		Status:     models.ProjectStatusPublished,
	})
	if err != nil {
		t.Fatalf("projectSvc.Create: %v", err)
	}
	resp, err = agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("fourth GetPublicLanding: %v", err)
	}
	if projectRepo.listPublicCalls != 3 || len(resp.FeaturedProjects) != 1 {
		t.Fatalf("expected cache miss after project create (calls=3, len=1), got calls=%d len=%d", projectRepo.listPublicCalls, len(resp.FeaturedProjects))
	}

	// 5. Updating settings invalidates cache
	social := models.SocialLinksSetting{Email: "contact@lumistd.com"}
	rawSocial, _ := json.Marshal(social)
	if _, err := settingSvc.UpdateByKey(ctx, models.SettingKeySocialLinks, rawSocial, "admin-id"); err != nil {
		t.Fatalf("settingSvc.UpdateByKey: %v", err)
	}
	resp, err = agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("fifth GetPublicLanding: %v", err)
	}
	if sectionRepo.listCalls != 4 || resp.CTASection.Email != "contact@lumistd.com" {
		t.Fatalf("expected cache miss after setting update (calls=4, email=contact@lumistd.com), got calls=%d email=%q", sectionRepo.listCalls, resp.CTASection.Email)
	}
}

type hookLandingSectionRepo struct {
	*mockLandingSectionRepo
	onList func(call int)
	calls  int
}

func (r *hookLandingSectionRepo) List(ctx context.Context) ([]models.LandingSectionRecord, error) {
	r.calls++
	if r.onList != nil {
		r.onList(r.calls)
	}
	return r.mockLandingSectionRepo.List(ctx)
}

func TestLandingAggregatorService_DoesNotCacheStaleFetchAfterInvalidate(t *testing.T) {
	ctx := context.Background()
	sectionRepo := &hookLandingSectionRepo{mockLandingSectionRepo: newMockLandingSectionRepo()}
	projectRepo := newStubProjectRepo()
	agg := service.NewLandingAggregatorService(sectionRepo, projectRepo, nil)

	defaults := models.DefaultLandingSectionsMap()
	oldHero := defaults[models.LandingSectionHero].(models.HeroSection)
	oldHero.Eyebrow = "Old Eyebrow"
	oldHeroJSON, _ := json.Marshal(oldHero)
	_ = sectionRepo.Upsert(ctx, &models.LandingSectionRecord{
		ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		SectionKey:   models.LandingSectionHero,
		SectionValue: oldHeroJSON,
		UpdatedAt:    time.Now().UTC(),
	})

	sectionRepo.onList = func(call int) {
		if call == 1 {
			// Simulate concurrent mutation + invalidation happening mid-flight during fetch #1.
			agg.InvalidateCache()
			newHero := oldHero
			newHero.Eyebrow = "New Eyebrow"
			newHeroJSON, _ := json.Marshal(newHero)
			_ = sectionRepo.Upsert(ctx, &models.LandingSectionRecord{
				ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAV",
				SectionKey:   models.LandingSectionHero,
				SectionValue: newHeroJSON,
				UpdatedAt:    time.Now().UTC(),
			})
		}
	}

	// Fetch #1 finishes with old data but must NOT populate the cache because cacheVersion changed.
	if _, err := agg.GetPublicLanding(ctx); err != nil {
		t.Fatalf("first GetPublicLanding: %v", err)
	}

	// Fetch #2 must miss cache, re-query DB, and return "New Eyebrow".
	resp, err := agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("second GetPublicLanding: %v", err)
	}
	if sectionRepo.calls != 2 {
		t.Fatalf("expected cache miss on second fetch (2 List calls), got %d", sectionRepo.calls)
	}
	if resp.Hero.Eyebrow != "New Eyebrow" {
		t.Fatalf("expected fresh eyebrow 'New Eyebrow', got %q", resp.Hero.Eyebrow)
	}
}

func TestLandingAggregatorService_CorruptedSectionJSONFallsBackToDefault(t *testing.T) {
	ctx := context.Background()
	sectionRepo := newMockLandingSectionRepo()
	projectRepo := newStubProjectRepo()
	agg := service.NewLandingAggregatorService(sectionRepo, projectRepo, nil)

	_ = sectionRepo.Upsert(ctx, &models.LandingSectionRecord{
		ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		SectionKey:   models.LandingSectionHero,
		SectionValue: json.RawMessage(`{invalid-json`),
		UpdatedAt:    time.Now().UTC(),
	})

	resp, err := agg.GetPublicLanding(ctx)
	if err != nil {
		t.Fatalf("GetPublicLanding should not fail on corrupt section JSON: %v", err)
	}
	defaultHero := models.DefaultLandingSectionsMap()[models.LandingSectionHero].(models.HeroSection)
	if resp.Hero.Eyebrow != defaultHero.Eyebrow {
		t.Fatalf("expected fallback default eyebrow %q, got %q", defaultHero.Eyebrow, resp.Hero.Eyebrow)
	}
}
