package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type mockSettingRepo struct {
	items     map[string]models.SettingRecord
	listCalls int
}

func newMockSettingRepo() *mockSettingRepo {
	return &mockSettingRepo{
		items: make(map[string]models.SettingRecord),
	}
}

func (m *mockSettingRepo) GetByKey(ctx context.Context, key string) (*models.SettingRecord, error) {
	rec, ok := m.items[key]
	if !ok {
		return nil, repository.ErrSettingNotFound
	}
	cp := rec
	return &cp, nil
}

func (m *mockSettingRepo) List(ctx context.Context) ([]models.SettingRecord, error) {
	m.listCalls++
	out := make([]models.SettingRecord, 0, len(m.items))
	for _, rec := range m.items {
		out = append(out, rec)
	}
	return out, nil
}

func (m *mockSettingRepo) Upsert(ctx context.Context, record *models.SettingRecord) error {
	m.items[record.SettingKey] = *record
	return nil
}

type mockSettingMediaRepo struct {
	items map[string]*models.Media
}

func (m *mockSettingMediaRepo) Create(ctx context.Context, media *models.Media) error { return nil }
func (m *mockSettingMediaRepo) GetByID(ctx context.Context, id string) (*models.Media, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, repository.ErrMediaNotFound
	}
	return item, nil
}
func (m *mockSettingMediaRepo) List(ctx context.Context, limit, offset int32) ([]models.Media, int64, error) {
	return nil, 0, nil
}
func (m *mockSettingMediaRepo) Delete(ctx context.Context, id string) error { return nil }
func (m *mockSettingMediaRepo) IsInUse(ctx context.Context, id string) (bool, error) {
	return false, nil
}

func TestSettingService_DefaultsAllowlistAndCaching(t *testing.T) {
	ctx := context.Background()
	settingRepo := newMockSettingRepo()
	mediaRepo := &mockSettingMediaRepo{items: make(map[string]*models.Media)}
	svc := service.NewSettingService(settingRepo, mediaRepo)

	// 1. Fresh DB returns all allowlisted keys with defaults
	items, err := svc.ListAdmin(ctx)
	if err != nil {
		t.Fatalf("ListAdmin failed: %v", err)
	}
	if len(items) != len(models.OrderedSettingKeys) {
		t.Fatalf("expected %d settings, got %d", len(models.OrderedSettingKeys), len(items))
	}

	// 2. Unknown key is rejected
	if _, err := svc.GetByKeyAdmin(ctx, "unknown_secret_key"); !errors.Is(err, service.ErrInvalidSettingKey) {
		t.Fatalf("expected ErrInvalidSettingKey, got %v", err)
	}

	// 3. Public settings caches repeated reads
	if _, err := svc.GetPublicSettings(ctx); err != nil {
		t.Fatalf("GetPublicSettings 1st call failed: %v", err)
	}
	if _, err := svc.GetPublicSettings(ctx); err != nil {
		t.Fatalf("GetPublicSettings 2nd call failed: %v", err)
	}
	if settingRepo.listCalls != 2 { // 1 from ListAdmin + 1 from first GetPublicSettings
		t.Fatalf("expected 2 repo list calls due to cache hit, got %d", settingRepo.listCalls)
	}

	// 4. Updating maintenance_mode invalidates cache immediately and applies defaults
	_, err = svc.UpdateByKey(
		ctx,
		models.SettingKeyMaintenanceMode,
		json.RawMessage(`{"enabled":true,"message":"Upgrading DB"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if err != nil {
		t.Fatalf("UpdateByKey maintenance_mode failed: %v", err)
	}

	mm, err := svc.GetMaintenanceMode(ctx)
	if err != nil {
		t.Fatalf("GetMaintenanceMode failed: %v", err)
	}
	if !mm.Enabled || mm.Message != "Upgrading DB" || mm.RetryAfterSeconds != 3600 {
		t.Fatalf("unexpected maintenance mode state: %+v", mm)
	}
}

func TestSettingService_StrictValidationAndMediaCheck(t *testing.T) {
	ctx := context.Background()
	settingRepo := newMockSettingRepo()
	validMediaID := utils.NewULID()
	mediaRepo := &mockSettingMediaRepo{
		items: map[string]*models.Media{
			validMediaID: {ID: validMediaID},
		},
	}
	svc := service.NewSettingService(settingRepo, mediaRepo)

	// 1. Unknown JSON field rejected
	_, err := svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite","unexpected":"field"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	var valErrs utils.ValidationErrors
	if !errors.As(err, &valErrs) {
		t.Fatalf("expected ValidationErrors for unknown field, got %v", err)
	}

	// 2. Non-existent media ID returns ErrMediaNotFound
	missingMediaID := utils.NewULID()
	_, err = svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite","logo_full_light_media_id":"`+missingMediaID+`"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if !errors.Is(err, service.ErrMediaNotFound) {
		t.Fatalf("expected ErrMediaNotFound, got %v", err)
	}

	// 3. Legacy logo_media_id / logo_url fields are rejected as unknown fields
	_, err = svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite","logo_media_id":"`+validMediaID+`"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if !errors.As(err, &valErrs) {
		t.Fatalf("expected ValidationErrors for legacy logo_media_id, got %v", err)
	}

	// 4. Valid media ID succeeds and ignores client-supplied *_url
	item, err := svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite","logo_mark_light_media_id":"`+validMediaID+`","logo_mark_light_url":"https://evil.example.com/fake.png","logo_full_dark_url":"https://evil.example.com/fake2.png"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if err != nil {
		t.Fatalf("expected valid update to succeed, got %v", err)
	}
	if item.UpdatedAt == nil || time.Since(*item.UpdatedAt) > time.Minute {
		t.Fatalf("expected recent UpdatedAt timestamp, got %v", item.UpdatedAt)
	}
	var saved models.SiteProfileSetting
	if err := json.Unmarshal(item.Value, &saved); err != nil {
		t.Fatalf("failed to unmarshal saved site_profile: %v", err)
	}
	if saved.LogoMarkLightURL != nil {
		t.Fatalf("expected logo_mark_light_url to be ignored on PUT, got %v", *saved.LogoMarkLightURL)
	}
	if saved.LogoFullDarkURL != nil {
		t.Fatalf("expected logo_full_dark_url to be ignored on PUT, got %v", *saved.LogoFullDarkURL)
	}

	// 5. Updating text preserves direct-upload URL, while clearing a media_id clears its URL
	if _, err := svc.UploadAsset(ctx, "logo_mark_dark", "https://cdn.example.com/direct-dark.webp", "01ARZ3NDEKTSV4RRFFQ69G5FAV"); err != nil {
		t.Fatalf("UploadAsset failed: %v", err)
	}
	itemAfterTextEdit, err := svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite Updated","logo_mark_light_media_id":null,"logo_mark_dark_media_id":null}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if err != nil {
		t.Fatalf("text update failed: %v", err)
	}
	var afterEdit models.SiteProfileSetting
	_ = json.Unmarshal(itemAfterTextEdit.Value, &afterEdit)
	if afterEdit.LogoMarkDarkURL == nil || *afterEdit.LogoMarkDarkURL != "https://cdn.example.com/direct-dark.webp" {
		t.Fatalf("expected direct-upload logo_mark_dark_url to be preserved, got %v", afterEdit.LogoMarkDarkURL)
	}
	if afterEdit.LogoMarkLightURL != nil {
		t.Fatalf("expected cleared logo_mark_light_media_id to have nil URL, got %v", *afterEdit.LogoMarkLightURL)
	}

	// 6. Invalid URL in social_links rejected
	_, err = svc.UpdateByKey(
		ctx,
		models.SettingKeySocialLinks,
		json.RawMessage(`{"github":"javascript:alert(1)"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if !errors.As(err, &valErrs) {
		t.Fatalf("expected ValidationErrors for invalid URL, got %v", err)
	}
}

func TestSettingService_GetPublicSettings_MediaResolution(t *testing.T) {
	ctx := context.Background()
	settingRepo := newMockSettingRepo()
	mediaRepo := &mockSettingMediaRepo{items: make(map[string]*models.Media)}

	logoMarkLightID := "01ARZ3NDEKTSV4RRFFQ69G5FA1"
	logoMarkDarkID := "01ARZ3NDEKTSV4RRFFQ69G5FA4"
	logoFullLightID := "01ARZ3NDEKTSV4RRFFQ69G5FA5"
	logoFullDarkID := "01ARZ3NDEKTSV4RRFFQ69G5FA6"
	ogID := "01ARZ3NDEKTSV4RRFFQ69G5FA2"
	deletedFaviconID := "01ARZ3NDEKTSV4RRFFQ69G5FA3"

	mediaRepo.items[logoMarkLightID] = &models.Media{ID: logoMarkLightID, URL: "https://cdn.example.com/logo-mark-light.webp"}
	mediaRepo.items[logoMarkDarkID] = &models.Media{ID: logoMarkDarkID, URL: "https://cdn.example.com/logo-mark-dark.webp"}
	mediaRepo.items[logoFullLightID] = &models.Media{ID: logoFullLightID, URL: "https://cdn.example.com/logo-full-light.png"}
	mediaRepo.items[logoFullDarkID] = &models.Media{ID: logoFullDarkID, URL: "https://cdn.example.com/logo-full-dark.png"}
	mediaRepo.items[ogID] = &models.Media{ID: ogID, URL: "https://cdn.example.com/og.png"}

	svc := service.NewSettingService(settingRepo, mediaRepo)

	_, err := svc.UpdateByKey(
		ctx,
		models.SettingKeySiteProfile,
		json.RawMessage(`{"site_name":"MySite","logo_mark_light_media_id":"`+logoMarkLightID+`","logo_mark_dark_media_id":"`+logoMarkDarkID+`","logo_full_light_media_id":"`+logoFullLightID+`","logo_full_dark_media_id":"`+logoFullDarkID+`","favicon_media_id":null}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if err != nil {
		t.Fatalf("failed to update site_profile: %v", err)
	}

	_, err = svc.UpdateByKey(
		ctx,
		models.SettingKeySEODefaults,
		json.RawMessage(`{"title_template":"%s | MySite","default_og_image_id":"`+ogID+`"}`),
		"01ARZ3NDEKTSV4RRFFQ69G5FAV",
	)
	if err != nil {
		t.Fatalf("failed to update seo_defaults: %v", err)
	}

	pub, err := svc.GetPublicSettings(ctx)
	if err != nil {
		t.Fatalf("GetPublicSettings failed: %v", err)
	}

	if pub.SiteProfile.LogoMarkLightURL == nil || *pub.SiteProfile.LogoMarkLightURL != "https://cdn.example.com/logo-mark-light.webp" {
		t.Fatalf("expected resolved logo_mark_light_url, got %v", pub.SiteProfile.LogoMarkLightURL)
	}
	if pub.SiteProfile.LogoMarkDarkURL == nil || *pub.SiteProfile.LogoMarkDarkURL != "https://cdn.example.com/logo-mark-dark.webp" {
		t.Fatalf("expected resolved logo_mark_dark_url, got %v", pub.SiteProfile.LogoMarkDarkURL)
	}
	if pub.SiteProfile.LogoFullLightURL == nil || *pub.SiteProfile.LogoFullLightURL != "https://cdn.example.com/logo-full-light.png" {
		t.Fatalf("expected resolved logo_full_light_url, got %v", pub.SiteProfile.LogoFullLightURL)
	}
	if pub.SiteProfile.LogoFullDarkURL == nil || *pub.SiteProfile.LogoFullDarkURL != "https://cdn.example.com/logo-full-dark.png" {
		t.Fatalf("expected resolved logo_full_dark_url, got %v", pub.SiteProfile.LogoFullDarkURL)
	}
	if pub.SiteProfile.FaviconURL != nil {
		t.Fatalf("expected nil favicon_url when favicon_media_id is null, got %v", *pub.SiteProfile.FaviconURL)
	}
	if pub.SEODefaults.DefaultOGImageURL == nil || *pub.SEODefaults.DefaultOGImageURL != "https://cdn.example.com/og.png" {
		t.Fatalf("expected resolved default_og_image_url, got %v", pub.SEODefaults.DefaultOGImageURL)
	}

	// Deleted media ID in DB should resolve to nil safely without error
	_ = settingRepo.Upsert(ctx, &models.SettingRecord{
		ID:           "01ARZ3NDEKTSV4RRFFQ69G5FAX",
		SettingKey:   models.SettingKeySiteProfile,
		SettingValue: json.RawMessage(`{"site_name":"MySite","favicon_media_id":"` + deletedFaviconID + `"}`),
	})
	svc2 := service.NewSettingService(settingRepo, mediaRepo)

	pub2, err := svc2.GetPublicSettings(ctx)
	if err != nil {
		t.Fatalf("GetPublicSettings failed on deleted media: %v", err)
	}
	if pub2.SiteProfile.FaviconURL != nil {
		t.Fatalf("expected nil favicon_url for deleted media, got %v", *pub2.SiteProfile.FaviconURL)
	}
}
