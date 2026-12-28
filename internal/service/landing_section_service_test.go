package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/service"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

type mockLandingSectionRepo struct {
	mu     sync.Mutex
	data   map[string]models.LandingSectionRecord
	getErr error
}

func newMockLandingSectionRepo() *mockLandingSectionRepo {
	return &mockLandingSectionRepo{
		data: make(map[string]models.LandingSectionRecord),
	}
}

func (m *mockLandingSectionRepo) GetByKey(_ context.Context, key string) (*models.LandingSectionRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.getErr != nil {
		return nil, m.getErr
	}
	rec, ok := m.data[key]
	if !ok {
		return nil, repository.ErrLandingSectionNotFound
	}
	cp := rec
	cp.SectionValue = append(json.RawMessage(nil), rec.SectionValue...)
	return &cp, nil
}

func (m *mockLandingSectionRepo) List(_ context.Context) ([]models.LandingSectionRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.LandingSectionRecord, 0, len(m.data))
	for _, rec := range m.data {
		out = append(out, rec)
	}
	return out, nil
}

func (m *mockLandingSectionRepo) Upsert(_ context.Context, record *models.LandingSectionRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *record
	cp.SectionValue = append(json.RawMessage(nil), record.SectionValue...)
	m.data[record.SectionKey] = cp
	return nil
}

func TestLandingSectionService_ListAndGetDefaults(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	items, err := svc.ListAdmin(ctx)
	if err != nil {
		t.Fatalf("ListAdmin failed: %v", err)
	}
	if len(items) != len(models.OrderedLandingSectionKeys) {
		t.Fatalf("expected %d items, got %d", len(models.OrderedLandingSectionKeys), len(items))
	}

	if _, err := svc.GetByKeyAdmin(ctx, "nonexistent"); !errors.Is(err, service.ErrInvalidLandingSectionKey) {
		t.Fatalf("expected ErrInvalidLandingSectionKey, got %v", err)
	}
}

func TestLandingSectionService_UpdatePreservesMediaURLs(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	// Set custom hero mascot via direct upload helper (default starts empty)
	oldURL, err := svc.SetHeroMascot(ctx, "https://media.lumistd.com/initial-mascot.webp", "01ADMIN")
	if err != nil {
		t.Fatalf("SetHeroMascot initial failed: %v", err)
	}
	if oldURL != "" {
		t.Fatalf("expected empty previous default mascot URL, got %q", oldURL)
	}

	// Replace with a new mascot and ensure the previous custom URL is returned
	oldURL, err = svc.SetHeroMascot(ctx, "https://media.lumistd.com/new-mascot.webp", "01ADMIN")
	if err != nil {
		t.Fatalf("SetHeroMascot failed: %v", err)
	}
	if oldURL != "https://media.lumistd.com/initial-mascot.webp" {
		t.Fatalf("expected previous mascot URL to be returned, got %q", oldURL)
	}

	// Update hero text without sending mascotImageUrl -> should preserve new-mascot.webp
	payload := json.RawMessage(`{
		"eyebrow": "Updated Eyebrow",
		"headlinePrefix": "Pop Up Your",
		"headlineHighlight": "Brand",
		"headlineSuffix": "Now",
		"subtitle": "Updated subtitle",
		"primaryCtaLabel": "Start",
		"secondaryCtaLabel": "Works",
		"mascotAlt": "Mascot"
	}`)
	updated, orphans, err := svc.UpdateByKey(ctx, models.LandingSectionHero, payload, "01ADMIN")
	if err != nil {
		t.Fatalf("UpdateByKey failed: %v", err)
	}
	if len(orphans) != 0 {
		t.Fatalf("expected no orphans for hero, got %v", orphans)
	}

	var hero models.HeroSection
	if err := json.Unmarshal(updated.Value, &hero); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if hero.MascotImageUrl == nil || *hero.MascotImageUrl != "https://media.lumistd.com/new-mascot.webp" {
		t.Fatalf("expected mascotImageUrl preserved, got %v", hero.MascotImageUrl)
	}

	// Sending "" or alien "/uploads/logo_other.png" on PUT is ignored and preserves existing asset URL
	for _, attemptedURL := range []string{`""`, `"/uploads/logo_other.png"`} {
		injectedPayload := json.RawMessage(fmt.Sprintf(`{
			"eyebrow": "Updated Eyebrow",
			"headlinePrefix": "Pop Up Your",
			"headlineHighlight": "Brand",
			"headlineSuffix": "Now",
			"subtitle": "Updated subtitle",
			"primaryCtaLabel": "Start",
			"secondaryCtaLabel": "Works",
			"mascotImageUrl": %s,
			"mascotAlt": "Mascot"
		}`, attemptedURL))
		res, _, err := svc.UpdateByKey(ctx, models.LandingSectionHero, injectedPayload, "01ADMIN")
		if err != nil {
			t.Fatalf("UpdateByKey with %s failed: %v", attemptedURL, err)
		}
		var got models.HeroSection
		if err := json.Unmarshal(res.Value, &got); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if got.MascotImageUrl == nil || *got.MascotImageUrl != "https://media.lumistd.com/new-mascot.webp" {
			t.Fatalf("expected mascotImageUrl preserved against %s, got %v", attemptedURL, got.MascotImageUrl)
		}
	}
}

func TestLandingSectionService_PropagatesDBErrorAndAmbientTrimSpace(t *testing.T) {
	repo := newMockLandingSectionRepo()
	svc := service.NewLandingSectionService(repo)
	ctx := context.Background()

	// Set custom ambient slot 1
	if _, err := svc.SetAmbientImage(ctx, "1", "https://media.lumistd.com/landing_ambient_1_01TEST.webp", "01ADMIN"); err != nil {
		t.Fatalf("SetAmbientImage failed: %v", err)
	}
	if _, err := svc.SetAmbientImage(ctx, "2", "https://media.lumistd.com/landing_ambient_2_01TEST.webp", "01ADMIN"); err != nil {
		t.Fatalf("SetAmbientImage slot 2 failed: %v", err)
	}

	// (c) PUT numbers_section with padded `"slot": " 1 "` and alien URL -> preserves slot 1 & slot 2 URLs
	numbersPayload := json.RawMessage(`{
		"eyebrow": "Us In Numbers",
		"title": "Consistent Craft",
		"items": [
			{"key": "projects", "figure": "675", "suffix": "+", "label": "Projects", "sublabel": "Shipped"}
		],
		"ambientImages": [
			{"slot": " 1 ", "url": "", "alt": "Updated 1"},
			{"slot": "2", "url": "/uploads/logo_other.png", "alt": "Updated 2"}
		]
	}`)
	updated, _, err := svc.UpdateByKey(ctx, models.LandingSectionNumbersSection, numbersPayload, "01ADMIN")
	if err != nil {
		t.Fatalf("UpdateByKey numbers_section failed: %v", err)
	}
	var numSec models.NumbersSection
	if err := json.Unmarshal(updated.Value, &numSec); err != nil {
		t.Fatalf("unmarshal numbers_section failed: %v", err)
	}
	if numSec.AmbientImages[0].Slot != "1" || numSec.AmbientImages[0].Url == nil || *numSec.AmbientImages[0].Url != "https://media.lumistd.com/landing_ambient_1_01TEST.webp" {
		t.Fatalf("expected slot 1 URL preserved after TrimSpace, got slot=%q url=%v", numSec.AmbientImages[0].Slot, numSec.AmbientImages[0].Url)
	}
	if numSec.AmbientImages[1].Url == nil || *numSec.AmbientImages[1].Url == "/uploads/logo_other.png" {
		t.Fatalf("expected slot 2 alien URL ignored and original URL preserved, got %v", numSec.AmbientImages[1].Url)
	}

	// (a) Transient DB error on GetByKey must fail UpdateByKey without overwriting existing record
	dbErr := errors.New("connection reset by peer")
	repo.mu.Lock()
	repo.getErr = dbErr
	repo.mu.Unlock()

	_, _, err = svc.UpdateByKey(ctx, models.LandingSectionNumbersSection, numbersPayload, "01ADMIN")
	if !errors.Is(err, dbErr) {
		t.Fatalf("expected transient DB error %v, got %v", dbErr, err)
	}

	repo.mu.Lock()
	repo.getErr = nil
	repo.mu.Unlock()

	after, err := svc.GetByKeyAdmin(ctx, models.LandingSectionNumbersSection)
	if err != nil {
		t.Fatalf("GetByKeyAdmin failed: %v", err)
	}
	var afterNum models.NumbersSection
	_ = json.Unmarshal(after.Value, &afterNum)
	if afterNum.AmbientImages[0].Url == nil || *afterNum.AmbientImages[0].Url != "https://media.lumistd.com/landing_ambient_1_01TEST.webp" {
		t.Fatalf("expected slot 1 URL untouched after DB failure, got %v", afterNum.AmbientImages[0].Url)
	}
}

func TestLandingSectionService_CredentialReorderInsertDeleteAndOrphans(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	logo0 := "https://media.lumistd.com/landing_credential_01LOGO0.webp"
	logo1 := "https://media.lumistd.com/landing_credential_01LOGO1.webp"
	logo2 := "https://media.lumistd.com/landing_credential_01LOGO2.webp"
	if _, err := svc.SetCredentialLogo(ctx, 0, logo0, "01ADMIN"); err != nil {
		t.Fatalf("SetCredentialLogo 0: %v", err)
	}
	if _, err := svc.SetCredentialLogo(ctx, 1, logo1, "01ADMIN"); err != nil {
		t.Fatalf("SetCredentialLogo 1: %v", err)
	}
	if _, err := svc.SetCredentialLogo(ctx, 2, logo2, "01ADMIN"); err != nil {
		t.Fatalf("SetCredentialLogo 2: %v", err)
	}

	// Insert new item at index 0 (with alien logoUrl that must be rejected),
	// delete middle item (index 1 -> logo1 becomes orphan),
	// and reorder original index 2 before original index 0 (sending "" on original index 0).
	payload := json.RawMessage(`{
		"name": "Milzam Ghazian Alhazmi",
		"role": "Founder & Creative Director",
		"location": "Jakarta / Global",
		"photoUrl": "/uploads/logo_other.png",
		"quotePrefix": "We turn ambitious ideas into",
		"quoteHighlight": "impactful digital stories",
		"quoteSuffix": "that help brands pop up.",
		"bioPrimary": "Bio primary",
		"bioSecondary": "Bio secondary",
		"credentials": [
			{
				"title": "New Certification",
				"subtitle": "Brand Strategy",
				"issuedAt": "2026",
				"logoUrl": "/uploads/logo_other.png"
			},
			{
				"title": "Indonesian Professional Certification Authority",
				"subtitle": "Media Relation Officer",
				"issuedAt": "Issued Oct 2021"
			},
			{
				"title": "Google Indonesia",
				"subtitle": "Google For Your Business",
				"issuedAt": "Issued Oct 2019",
				"logoUrl": ""
			}
		]
	}`)

	if _, err := svc.SetFounderPhoto(ctx, "https://media.lumistd.com/landing_founder_photo_01TEST.webp", "01ADMIN"); err != nil {
		t.Fatalf("SetFounderPhoto failed: %v", err)
	}

	updated, orphans, err := svc.UpdateByKey(ctx, models.LandingSectionFounderProfile, payload, "01ADMIN")
	if err != nil {
		t.Fatalf("UpdateByKey founder_profile failed: %v", err)
	}

	if len(orphans) != 1 || orphans[0] != logo1 {
		t.Fatalf("expected orphaned logo [%s], got %v", logo1, orphans)
	}

	var fp models.FounderProfileSection
	if err := json.Unmarshal(updated.Value, &fp); err != nil {
		t.Fatalf("unmarshal founder_profile: %v", err)
	}
	if fp.PhotoUrl == nil || *fp.PhotoUrl == "/uploads/logo_other.png" {
		t.Fatalf("expected founder photoUrl preserved against alien URL injection, got %v", fp.PhotoUrl)
	}
	if len(fp.Credentials) != 3 {
		t.Fatalf("expected 3 credentials, got %d", len(fp.Credentials))
	}
	if fp.Credentials[0].LogoUrl != nil {
		t.Fatalf("expected new credential alien logoUrl cleared to nil, got %v", *fp.Credentials[0].LogoUrl)
	}
	if fp.Credentials[1].LogoUrl == nil || *fp.Credentials[1].LogoUrl != logo2 {
		t.Fatalf("expected reordered credential[1] to keep %s, got %v", logo2, fp.Credentials[1].LogoUrl)
	}
	if fp.Credentials[2].LogoUrl == nil || *fp.Credentials[2].LogoUrl != logo0 {
		t.Fatalf("expected reordered credential[2] with empty logoUrl to preserve %s, got %v", logo0, fp.Credentials[2].LogoUrl)
	}
}

func TestLandingSectionService_DecodeStrictJSON_TrailingAndSanitized(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	// Trailing JSON `{}{}`
	_, _, err := svc.UpdateByKey(ctx, models.LandingSectionNumbersSection, json.RawMessage(`{"eyebrow":"A","title":"B"}{}`), "01ADMIN")
	var valErrs utils.ValidationErrors
	if !errors.As(err, &valErrs) || valErrs["value"].Code != "INVALID_JSON" {
		t.Fatalf("expected INVALID_JSON for trailing JSON, got %v", err)
	}

	// Unknown field should not leak Go struct type name
	_, _, err = svc.UpdateByKey(ctx, models.LandingSectionNumbersSection, json.RawMessage(`{"eyebrow":"A","title":"B","secretField":1}`), "01ADMIN")
	if !errors.As(err, &valErrs) || valErrs["value"].Code != "INVALID_JSON" {
		t.Fatalf("expected INVALID_JSON for unknown field, got %v", err)
	}
	if strings.Contains(valErrs["value"].Message, "SectionHeader") || strings.Contains(valErrs["value"].Message, "models.") {
		t.Fatalf("expected sanitized message without struct reflection, got %q", valErrs["value"].Message)
	}
}

func TestLandingSectionService_Concurrent(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	var wg sync.WaitGroup
	errCh := make(chan error, 5)

	for slotNum := 1; slotNum <= 2; slotNum++ {
		slot := fmt.Sprintf("%d", slotNum)
		url := fmt.Sprintf("https://media.lumistd.com/landing_ambient_%s_01CONC.webp", slot)
		wg.Add(1)
		go func(s, u string) {
			defer wg.Done()
			if _, err := svc.SetAmbientImage(ctx, s, u, "01ADMIN"); err != nil {
				errCh <- err
			}
		}(slot, url)
	}

	for idx := 0; idx < 3; idx++ {
		url := fmt.Sprintf("https://media.lumistd.com/landing_credential_01CONC%d.webp", idx)
		wg.Add(1)
		go func(i int, u string) {
			defer wg.Done()
			if _, err := svc.SetCredentialLogo(ctx, i, u, "01ADMIN"); err != nil {
				errCh <- err
			}
		}(idx, url)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent update error: %v", err)
	}

	numItem, err := svc.GetByKeyAdmin(ctx, models.LandingSectionNumbersSection)
	if err != nil {
		t.Fatalf("GetByKeyAdmin numbers_section: %v", err)
	}
	var numSec models.NumbersSection
	if err := json.Unmarshal(numItem.Value, &numSec); err != nil {
		t.Fatalf("unmarshal numbers_section: %v", err)
	}
	gotSlots := make(map[string]string, len(numSec.AmbientImages))
	for _, item := range numSec.AmbientImages {
		if item.Url != nil {
			gotSlots[item.Slot] = *item.Url
		}
	}
	for slotNum := 1; slotNum <= 2; slotNum++ {
		slot := fmt.Sprintf("%d", slotNum)
		want := fmt.Sprintf("https://media.lumistd.com/landing_ambient_%s_01CONC.webp", slot)
		if gotSlots[slot] != want {
			t.Fatalf("lost update on ambient slot %s: want %q, got %q", slot, want, gotSlots[slot])
		}
	}

	fpItem, err := svc.GetByKeyAdmin(ctx, models.LandingSectionFounderProfile)
	if err != nil {
		t.Fatalf("GetByKeyAdmin founder_profile: %v", err)
	}
	var fp models.FounderProfileSection
	if err := json.Unmarshal(fpItem.Value, &fp); err != nil {
		t.Fatalf("unmarshal founder_profile: %v", err)
	}
	for idx := 0; idx < 3; idx++ {
		want := fmt.Sprintf("https://media.lumistd.com/landing_credential_01CONC%d.webp", idx)
		if fp.Credentials[idx].LogoUrl == nil || *fp.Credentials[idx].LogoUrl != want {
			t.Fatalf("lost update on credential[%d]: want %q, got %v", idx, want, fp.Credentials[idx].LogoUrl)
		}
	}
}

func TestLandingSectionService_CredentialAndAmbientValidation(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	if _, err := svc.SetCredentialLogo(ctx, 99, "https://media.lumistd.com/c.webp", "01ADMIN"); !errors.Is(err, service.ErrInvalidCredentialIndex) {
		t.Fatalf("expected ErrInvalidCredentialIndex, got %v", err)
	}
	if _, err := svc.SetAmbientImage(ctx, "5", "https://media.lumistd.com/a.webp", "01ADMIN"); !errors.Is(err, service.ErrInvalidAmbientSlot) {
		t.Fatalf("expected ErrInvalidAmbientSlot, got %v", err)
	}

	if _, err := svc.SetDeckFile(ctx, "https://media.lumistd.com/deck.pdf", "01ADMIN"); err != nil {
		t.Fatalf("SetDeckFile failed: %v", err)
	}
	oldDeck, err := svc.ClearDeckFile(ctx, "01ADMIN")
	if err != nil {
		t.Fatalf("ClearDeckFile failed: %v", err)
	}
	if oldDeck != "https://media.lumistd.com/deck.pdf" {
		t.Fatalf("expected old deck URL returned, got %q", oldDeck)
	}
}

func TestLandingSectionService_ServiceCardAndClientBrandAssets(t *testing.T) {
	svc := service.NewLandingSectionService(newMockLandingSectionRepo())
	ctx := context.Background()

	// Invalid keys
	if _, err := svc.SetServiceCardImage(ctx, "nonexistent", "https://media.lumistd.com/s.webp", "01ADMIN"); !errors.Is(err, service.ErrInvalidServiceCardKey) {
		t.Fatalf("expected ErrInvalidServiceCardKey, got %v", err)
	}
	if _, err := svc.SetClientBrandLogo(ctx, "nonexistent", "kopi-nala", "https://media.lumistd.com/c.webp", "01ADMIN"); !errors.Is(err, service.ErrInvalidClientBrandKey) {
		t.Fatalf("expected ErrInvalidClientBrandKey, got %v", err)
	}

	// Set and preserve service card images (and verify orphan detection when a card with an image is removed)
	imgURL := "https://media.lumistd.com/landing_service_card_01TEST.webp"
	removedImgURL := "https://media.lumistd.com/landing_service_card_02TEST.webp"
	if _, err := svc.SetServiceCardImage(ctx, "social-media-management", imgURL, "01ADMIN"); err != nil {
		t.Fatalf("SetServiceCardImage failed: %v", err)
	}
	if _, err := svc.SetServiceCardImage(ctx, "video-production", removedImgURL, "01ADMIN"); err != nil {
		t.Fatalf("SetServiceCardImage removed card failed: %v", err)
	}
	svcPayload := json.RawMessage(`{
		"eyebrow": "Our Services",
		"title": "Creative Solutions",
		"subtitle": "Sub",
		"cards": [
			{"key": "social-media-management", "title": "Social Media", "description": "Desc", "imageUrl": "/uploads/alien.png"}
		]
	}`)
	updatedSvc, orphansSvc, err := svc.UpdateByKey(ctx, models.LandingSectionServicesSection, svcPayload, "01ADMIN")
	if err != nil {
		t.Fatalf("UpdateByKey services_section failed: %v", err)
	}
	if len(orphansSvc) == 0 {
		t.Fatal("expected orphaned URLs from removed default cards")
	}
	var gotSvc models.ServicesSection
	_ = json.Unmarshal(updatedSvc.Value, &gotSvc)
	if gotSvc.Cards[0].ImageUrl == nil || *gotSvc.Cards[0].ImageUrl != imgURL {
		t.Fatalf("expected %s preserved, got %v", imgURL, gotSvc.Cards[0].ImageUrl)
	}

	// Set and preserve client brand logo
	logoURL := "https://media.lumistd.com/landing_client_logo_01TEST.webp"
	if _, err := svc.SetClientBrandLogo(ctx, "food-beverage", "kopi-nala", logoURL, "01ADMIN"); err != nil {
		t.Fatalf("SetClientBrandLogo failed: %v", err)
	}
	clientPayload := json.RawMessage(`{
		"eyebrow": "Our Clients",
		"title": "Brands",
		"subtitle": "Sub",
		"partnerCountLabel": "1+ Partner",
		"groups": [
			{
				"key": "food-beverage",
				"category": "F&B",
				"brands": [
					{"key": "kopi-nala", "name": "Kopi Nala", "tag": "Coffee", "logoUrl": "/uploads/alien.png"}
				]
			}
		]
	}`)
	updatedClient, _, err := svc.UpdateByKey(ctx, models.LandingSectionClientsSection, clientPayload, "01ADMIN")
	if err != nil {
		t.Fatalf("UpdateByKey clients_section failed: %v", err)
	}
	var gotClients models.ClientsSection
	_ = json.Unmarshal(updatedClient.Value, &gotClients)
	if gotClients.Groups[0].Brands[0].LogoUrl == nil || *gotClients.Groups[0].Brands[0].LogoUrl != logoURL {
		t.Fatalf("expected %s preserved, got %v", logoURL, gotClients.Groups[0].Brands[0].LogoUrl)
	}
}
