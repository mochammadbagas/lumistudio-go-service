package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

var (
	ErrInvalidLandingSectionKey = errors.New("unknown or unsupported landing section key")
	ErrInvalidAmbientSlot       = errors.New("invalid ambient image slot; allowed: 1, 2")
	ErrInvalidCredentialIndex   = errors.New("credential index out of range")
	ErrInvalidServiceCardKey    = errors.New("service card key not found")
	ErrInvalidClientBrandKey    = errors.New("client group or brand key not found")
)

type LandingSectionServiceInterface interface {
	ListAdmin(ctx context.Context) ([]models.LandingSectionItem, error)
	GetByKeyAdmin(ctx context.Context, key string) (*models.LandingSectionItem, error)
	UpdateByKey(ctx context.Context, key string, rawValue json.RawMessage, adminUserID string) (*models.LandingSectionItem, []string, error)
	ValidateCredentialIndex(ctx context.Context, index int) error
	ValidateServiceCardKey(ctx context.Context, cardKey string) error
	ValidateClientBrandKey(ctx context.Context, groupKey, brandKey string) error
	SetHeroMascot(ctx context.Context, fileURL, adminUserID string) (string, error)
	ClearHeroMascot(ctx context.Context, adminUserID string) (string, error)
	SetAboutMascot(ctx context.Context, fileURL, adminUserID string) (string, error)
	ClearAboutMascot(ctx context.Context, adminUserID string) (string, error)
	SetFounderPhoto(ctx context.Context, fileURL, adminUserID string) (string, error)
	ClearFounderPhoto(ctx context.Context, adminUserID string) (string, error)
	SetCredentialLogo(ctx context.Context, index int, fileURL, adminUserID string) (string, error)
	ClearCredentialLogo(ctx context.Context, index int, adminUserID string) (string, error)
	SetAmbientImage(ctx context.Context, slot, fileURL, adminUserID string) (string, error)
	ClearAmbientImage(ctx context.Context, slot, adminUserID string) (string, error)
	SetServiceCardImage(ctx context.Context, cardKey, fileURL, adminUserID string) (string, error)
	ClearServiceCardImage(ctx context.Context, cardKey, adminUserID string) (string, error)
	SetClientBrandLogo(ctx context.Context, groupKey, brandKey, fileURL, adminUserID string) (string, error)
	ClearClientBrandLogo(ctx context.Context, groupKey, brandKey, adminUserID string) (string, error)
	SetDeckFile(ctx context.Context, fileURL, adminUserID string) (string, error)
	ClearDeckFile(ctx context.Context, adminUserID string) (string, error)
}

type LandingSectionService struct {
	repo       repository.LandingSectionRepository
	keyMu      map[string]*sync.Mutex
	onMutateMu sync.RWMutex
	onMutate   func()
}

func NewLandingSectionService(repo repository.LandingSectionRepository) *LandingSectionService {
	keyMu := make(map[string]*sync.Mutex, len(models.OrderedLandingSectionKeys))
	for _, k := range models.OrderedLandingSectionKeys {
		keyMu[k] = &sync.Mutex{}
	}
	return &LandingSectionService{
		repo:  repo,
		keyMu: keyMu,
	}
}

// SetOnMutate registers an optional callback invoked after any successful mutation (e.g. cache invalidation).
func (s *LandingSectionService) SetOnMutate(fn func()) {
	s.onMutateMu.Lock()
	s.onMutate = fn
	s.onMutateMu.Unlock()
}

func (s *LandingSectionService) notifyMutated() {
	s.onMutateMu.RLock()
	fn := s.onMutate
	s.onMutateMu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (s *LandingSectionService) lockKey(key string) func() {
	if mu, ok := s.keyMu[key]; ok {
		mu.Lock()
		return mu.Unlock
	}
	return func() {}
}

func (s *LandingSectionService) ListAdmin(ctx context.Context) ([]models.LandingSectionItem, error) {
	records, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	byKey := make(map[string]models.LandingSectionRecord, len(records))
	for _, rec := range records {
		byKey[rec.SectionKey] = rec
	}

	defaults := models.DefaultLandingSectionsMap()
	items := make([]models.LandingSectionItem, 0, len(models.OrderedLandingSectionKeys))
	for _, key := range models.OrderedLandingSectionKeys {
		if rec, ok := byKey[key]; ok {
			updatedAt := rec.UpdatedAt
			items = append(items, models.LandingSectionItem{
				Key:       key,
				Value:     rec.SectionValue,
				UpdatedAt: &updatedAt,
			})
			continue
		}
		items = append(items, models.LandingSectionItem{
			Key:   key,
			Value: mustMarshalLandingDefault(defaults[key]),
		})
	}

	return items, nil
}

func (s *LandingSectionService) GetByKeyAdmin(ctx context.Context, key string) (*models.LandingSectionItem, error) {
	if !models.IsValidLandingSectionKey(key) {
		return nil, ErrInvalidLandingSectionKey
	}

	rec, err := s.repo.GetByKey(ctx, key)
	if err != nil {
		if errors.Is(err, repository.ErrLandingSectionNotFound) {
			defaults := models.DefaultLandingSectionsMap()
			return &models.LandingSectionItem{
				Key:   key,
				Value: mustMarshalLandingDefault(defaults[key]),
			}, nil
		}
		return nil, err
	}

	updatedAt := rec.UpdatedAt
	return &models.LandingSectionItem{
		Key:       key,
		Value:     rec.SectionValue,
		UpdatedAt: &updatedAt,
	}, nil
}

func (s *LandingSectionService) UpdateByKey(ctx context.Context, key string, rawValue json.RawMessage, adminUserID string) (*models.LandingSectionItem, []string, error) {
	if !models.IsValidLandingSectionKey(key) {
		return nil, nil, ErrInvalidLandingSectionKey
	}

	unlock := s.lockKey(key)
	defer unlock()

	normalized, orphanedURLs, err := s.validateAndNormalize(ctx, key, rawValue)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	var updatedBy *string
	if adminUserID != "" {
		updatedBy = &adminUserID
	}

	rec := &models.LandingSectionRecord{
		ID:           utils.NewULID(),
		SectionKey:   key,
		SectionValue: normalized,
		UpdatedBy:    updatedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Upsert(ctx, rec); err != nil {
		return nil, nil, err
	}

	s.notifyMutated()

	return &models.LandingSectionItem{
		Key:       key,
		Value:     normalized,
		UpdatedAt: &now,
	}, orphanedURLs, nil
}

func (s *LandingSectionService) ValidateCredentialIndex(ctx context.Context, index int) error {
	if index < 0 {
		return ErrInvalidCredentialIndex
	}
	var fp models.FounderProfileSection
	if err := s.loadTypedSection(ctx, models.LandingSectionFounderProfile, &fp); err != nil {
		return err
	}
	if index >= len(fp.Credentials) {
		return ErrInvalidCredentialIndex
	}
	return nil
}

func (s *LandingSectionService) ValidateServiceCardKey(ctx context.Context, cardKey string) error {
	cardKey = strings.TrimSpace(cardKey)
	if cardKey == "" {
		return ErrInvalidServiceCardKey
	}
	var svcSec models.ServicesSection
	if err := s.loadTypedSection(ctx, models.LandingSectionServicesSection, &svcSec); err != nil {
		return err
	}
	for _, c := range svcSec.Cards {
		if c.Key == cardKey {
			return nil
		}
	}
	return ErrInvalidServiceCardKey
}

func (s *LandingSectionService) ValidateClientBrandKey(ctx context.Context, groupKey, brandKey string) error {
	groupKey = strings.TrimSpace(groupKey)
	brandKey = strings.TrimSpace(brandKey)
	if groupKey == "" || brandKey == "" {
		return ErrInvalidClientBrandKey
	}
	var clientsSec models.ClientsSection
	if err := s.loadTypedSection(ctx, models.LandingSectionClientsSection, &clientsSec); err != nil {
		return err
	}
	for _, g := range clientsSec.Groups {
		if g.Key == groupKey {
			for _, b := range g.Brands {
				if b.Key == brandKey {
					return nil
				}
			}
		}
	}
	return ErrInvalidClientBrandKey
}

func (s *LandingSectionService) SetHeroMascot(ctx context.Context, fileURL, adminUserID string) (string, error) {
	return s.updateHeroMascot(ctx, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearHeroMascot(ctx context.Context, adminUserID string) (string, error) {
	return s.updateHeroMascot(ctx, nil, adminUserID)
}

func (s *LandingSectionService) updateHeroMascot(ctx context.Context, newURL *string, adminUserID string) (string, error) {
	unlock := s.lockKey(models.LandingSectionHero)
	defer unlock()

	var hero models.HeroSection
	if err := s.loadTypedSection(ctx, models.LandingSectionHero, &hero); err != nil {
		return "", err
	}
	oldURL := derefString(hero.MascotImageUrl)
	hero.MascotImageUrl = newURL
	if err := s.saveTypedSection(ctx, models.LandingSectionHero, hero, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetAboutMascot(ctx context.Context, fileURL, adminUserID string) (string, error) {
	return s.updateAboutMascot(ctx, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearAboutMascot(ctx context.Context, adminUserID string) (string, error) {
	return s.updateAboutMascot(ctx, nil, adminUserID)
}

func (s *LandingSectionService) updateAboutMascot(ctx context.Context, newURL *string, adminUserID string) (string, error) {
	unlock := s.lockKey(models.LandingSectionAbout)
	defer unlock()

	var about models.AboutSection
	if err := s.loadTypedSection(ctx, models.LandingSectionAbout, &about); err != nil {
		return "", err
	}
	oldURL := derefString(about.MascotImageUrl)
	about.MascotImageUrl = newURL
	if err := s.saveTypedSection(ctx, models.LandingSectionAbout, about, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetFounderPhoto(ctx context.Context, fileURL, adminUserID string) (string, error) {
	return s.updateFounderPhoto(ctx, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearFounderPhoto(ctx context.Context, adminUserID string) (string, error) {
	return s.updateFounderPhoto(ctx, nil, adminUserID)
}

func (s *LandingSectionService) updateFounderPhoto(ctx context.Context, newURL *string, adminUserID string) (string, error) {
	unlock := s.lockKey(models.LandingSectionFounderProfile)
	defer unlock()

	var fp models.FounderProfileSection
	if err := s.loadTypedSection(ctx, models.LandingSectionFounderProfile, &fp); err != nil {
		return "", err
	}
	oldURL := derefString(fp.PhotoUrl)
	fp.PhotoUrl = newURL
	if err := s.saveTypedSection(ctx, models.LandingSectionFounderProfile, fp, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetCredentialLogo(ctx context.Context, index int, fileURL, adminUserID string) (string, error) {
	return s.updateCredentialLogo(ctx, index, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearCredentialLogo(ctx context.Context, index int, adminUserID string) (string, error) {
	return s.updateCredentialLogo(ctx, index, nil, adminUserID)
}

func (s *LandingSectionService) updateCredentialLogo(ctx context.Context, index int, newURL *string, adminUserID string) (string, error) {
	unlock := s.lockKey(models.LandingSectionFounderProfile)
	defer unlock()

	var fp models.FounderProfileSection
	if err := s.loadTypedSection(ctx, models.LandingSectionFounderProfile, &fp); err != nil {
		return "", err
	}
	if index < 0 || index >= len(fp.Credentials) {
		return "", ErrInvalidCredentialIndex
	}
	oldURL := derefString(fp.Credentials[index].LogoUrl)
	fp.Credentials[index].LogoUrl = newURL
	if err := s.saveTypedSection(ctx, models.LandingSectionFounderProfile, fp, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetAmbientImage(ctx context.Context, slot, fileURL, adminUserID string) (string, error) {
	return s.updateAmbientImage(ctx, slot, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearAmbientImage(ctx context.Context, slot, adminUserID string) (string, error) {
	return s.updateAmbientImage(ctx, slot, nil, adminUserID)
}

func (s *LandingSectionService) updateAmbientImage(ctx context.Context, slot string, newURL *string, adminUserID string) (string, error) {
	if !models.IsValidAmbientSlot(slot) {
		return "", ErrInvalidAmbientSlot
	}

	unlock := s.lockKey(models.LandingSectionNumbersSection)
	defer unlock()

	var numSec models.NumbersSection
	if err := s.loadTypedSection(ctx, models.LandingSectionNumbersSection, &numSec); err != nil {
		return "", err
	}

	var oldURL string
	found := false
	for i := range numSec.AmbientImages {
		if numSec.AmbientImages[i].Slot == slot {
			oldURL = derefString(numSec.AmbientImages[i].Url)
			numSec.AmbientImages[i].Url = newURL
			found = true
			break
		}
	}
	if !found {
		numSec.AmbientImages = append(numSec.AmbientImages, models.AmbientImageItem{
			Slot: slot,
			Url:  newURL,
			Alt:  "",
		})
	}

	if err := s.saveTypedSection(ctx, models.LandingSectionNumbersSection, numSec, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetServiceCardImage(ctx context.Context, cardKey, fileURL, adminUserID string) (string, error) {
	return s.updateServiceCardImage(ctx, cardKey, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearServiceCardImage(ctx context.Context, cardKey, adminUserID string) (string, error) {
	return s.updateServiceCardImage(ctx, cardKey, nil, adminUserID)
}

func (s *LandingSectionService) updateServiceCardImage(ctx context.Context, cardKey string, newURL *string, adminUserID string) (string, error) {
	cardKey = strings.TrimSpace(cardKey)
	if cardKey == "" {
		return "", ErrInvalidServiceCardKey
	}

	unlock := s.lockKey(models.LandingSectionServicesSection)
	defer unlock()

	var svcSec models.ServicesSection
	if err := s.loadTypedSection(ctx, models.LandingSectionServicesSection, &svcSec); err != nil {
		return "", err
	}

	var oldURL string
	found := false
	for i := range svcSec.Cards {
		if svcSec.Cards[i].Key == cardKey {
			oldURL = derefString(svcSec.Cards[i].ImageUrl)
			svcSec.Cards[i].ImageUrl = newURL
			found = true
			break
		}
	}
	if !found {
		return "", ErrInvalidServiceCardKey
	}

	if err := s.saveTypedSection(ctx, models.LandingSectionServicesSection, svcSec, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetClientBrandLogo(ctx context.Context, groupKey, brandKey, fileURL, adminUserID string) (string, error) {
	return s.updateClientBrandLogo(ctx, groupKey, brandKey, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearClientBrandLogo(ctx context.Context, groupKey, brandKey, adminUserID string) (string, error) {
	return s.updateClientBrandLogo(ctx, groupKey, brandKey, nil, adminUserID)
}

func (s *LandingSectionService) updateClientBrandLogo(ctx context.Context, groupKey, brandKey string, newURL *string, adminUserID string) (string, error) {
	groupKey = strings.TrimSpace(groupKey)
	brandKey = strings.TrimSpace(brandKey)
	if groupKey == "" || brandKey == "" {
		return "", ErrInvalidClientBrandKey
	}

	unlock := s.lockKey(models.LandingSectionClientsSection)
	defer unlock()

	var clientsSec models.ClientsSection
	if err := s.loadTypedSection(ctx, models.LandingSectionClientsSection, &clientsSec); err != nil {
		return "", err
	}

	var oldURL string
	found := false
	for i := range clientsSec.Groups {
		if clientsSec.Groups[i].Key != groupKey {
			continue
		}
		for j := range clientsSec.Groups[i].Brands {
			if clientsSec.Groups[i].Brands[j].Key == brandKey {
				oldURL = derefString(clientsSec.Groups[i].Brands[j].LogoUrl)
				clientsSec.Groups[i].Brands[j].LogoUrl = newURL
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		return "", ErrInvalidClientBrandKey
	}

	if err := s.saveTypedSection(ctx, models.LandingSectionClientsSection, clientsSec, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) SetDeckFile(ctx context.Context, fileURL, adminUserID string) (string, error) {
	return s.updateDeckFile(ctx, &fileURL, adminUserID)
}

func (s *LandingSectionService) ClearDeckFile(ctx context.Context, adminUserID string) (string, error) {
	return s.updateDeckFile(ctx, nil, adminUserID)
}

func (s *LandingSectionService) updateDeckFile(ctx context.Context, newURL *string, adminUserID string) (string, error) {
	unlock := s.lockKey(models.LandingSectionDeckSection)
	defer unlock()

	var deck models.DeckSection
	if err := s.loadTypedSection(ctx, models.LandingSectionDeckSection, &deck); err != nil {
		return "", err
	}
	oldURL := derefString(deck.DeckFileUrl)
	deck.DeckFileUrl = newURL
	if err := s.saveTypedSection(ctx, models.LandingSectionDeckSection, deck, adminUserID); err != nil {
		return "", err
	}
	return oldURL, nil
}

func (s *LandingSectionService) loadTypedSection(ctx context.Context, key string, target any) error {
	item, err := s.GetByKeyAdmin(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal(item.Value, target)
}

func (s *LandingSectionService) saveTypedSection(ctx context.Context, key string, val any, adminUserID string) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	var updatedBy *string
	if adminUserID != "" {
		updatedBy = &adminUserID
	}
	if err := s.repo.Upsert(ctx, &models.LandingSectionRecord{
		ID:           utils.NewULID(),
		SectionKey:   key,
		SectionValue: raw,
		UpdatedBy:    updatedBy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		return err
	}
	s.notifyMutated()
	return nil
}

func (s *LandingSectionService) validateAndNormalize(ctx context.Context, key string, rawValue json.RawMessage) (json.RawMessage, []string, error) {
	trimmed := bytes.TrimSpace(rawValue)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil, utils.ValidationErrors{
			"value": {Code: "REQUIRED", Message: "value is required"},
		}
	}

	switch key {
	case models.LandingSectionHero:
		var v models.HeroSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.HeroSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		v.MascotImageUrl = existing.MascotImageUrl
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionAbout:
		var v models.AboutSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.AboutSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		v.MascotImageUrl = existing.MascotImageUrl
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionFounderProfile:
		var v models.FounderProfileSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.FounderProfileSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		v.PhotoUrl = existing.PhotoUrl
		orphaned := preserveFounderCredentialLogos(&v, existing.Credentials)
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, nil, err
		}
		return b, orphaned, nil

	case models.LandingSectionServicesSection:
		var v models.ServicesSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.ServicesSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		orphaned := preserveServiceCardImages(&v, existing.Cards)
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, nil, err
		}
		return b, orphaned, nil

	case models.LandingSectionNumbersSection:
		var v models.NumbersSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.NumbersSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		existingBySlot := make(map[string]*string, len(existing.AmbientImages))
		for _, ex := range existing.AmbientImages {
			existingBySlot[strings.TrimSpace(ex.Slot)] = ex.Url
		}
		for i := range v.AmbientImages {
			slot := strings.TrimSpace(v.AmbientImages[i].Slot)
			v.AmbientImages[i].Slot = slot
			v.AmbientImages[i].Url = existingBySlot[slot]
		}
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionWorkflowSection:
		var v models.WorkflowSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionProjectsSection:
		var v models.ProjectsSectionHeader
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionDeckSection:
		var v models.DeckSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.DeckSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		v.DeckFileUrl = existing.DeckFileUrl
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionClientsSection:
		var v models.ClientsSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		var existing models.ClientsSection
		if err := s.loadTypedSection(ctx, key, &existing); err != nil {
			return nil, nil, err
		}
		orphaned := preserveClientBrandLogos(&v, existing.Groups)
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, nil, err
		}
		return b, orphaned, nil

	case models.LandingSectionCTASection:
		var v models.CTASection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	case models.LandingSectionFooterSection:
		var v models.FooterSection
		if err := decodeStrictLandingJSON(trimmed, &v); err != nil {
			return nil, nil, err
		}
		if err := v.Validate(); err != nil {
			return nil, nil, err
		}
		b, err := json.Marshal(v)
		return b, nil, err

	default:
		return nil, nil, ErrInvalidLandingSectionKey
	}
}

func preserveFounderCredentialLogos(v *models.FounderProfileSection, existing []models.FounderCredential) []string {
	usedExisting := make([]bool, len(existing))

	// Pass 1: honor explicitly submitted LogoUrl only if it matches an unused existing credential LogoUrl.
	for i := range v.Credentials {
		sentURL := strings.TrimSpace(derefString(v.Credentials[i].LogoUrl))
		if sentURL == "" {
			v.Credentials[i].LogoUrl = nil
			continue
		}
		title := strings.TrimSpace(v.Credentials[i].Title)
		subtitle := strings.TrimSpace(v.Credentials[i].Subtitle)

		matchIdx := -1
		for j, ex := range existing {
			if usedExisting[j] || strings.TrimSpace(derefString(ex.LogoUrl)) != sentURL {
				continue
			}
			if strings.TrimSpace(ex.Title) == title && strings.TrimSpace(ex.Subtitle) == subtitle {
				matchIdx = j
				break
			}
			if matchIdx == -1 {
				matchIdx = j
			}
		}
		if matchIdx >= 0 {
			usedExisting[matchIdx] = true
			u := sentURL
			v.Credentials[i].LogoUrl = &u
		} else {
			// Alien/injected URL not in existing credentials: ignore so Pass 2 can match by (title, subtitle).
			v.Credentials[i].LogoUrl = nil
		}
	}

	// Pass 2: match remaining credentials without LogoUrl by (Title, Subtitle) against unused existing items.
	for i := range v.Credentials {
		if v.Credentials[i].LogoUrl != nil {
			continue
		}
		title := strings.TrimSpace(v.Credentials[i].Title)
		subtitle := strings.TrimSpace(v.Credentials[i].Subtitle)
		for j, ex := range existing {
			if usedExisting[j] {
				continue
			}
			if strings.TrimSpace(ex.Title) == title && strings.TrimSpace(ex.Subtitle) == subtitle {
				usedExisting[j] = true
				if exURL := strings.TrimSpace(derefString(ex.LogoUrl)); exURL != "" {
					u := exURL
					v.Credentials[i].LogoUrl = &u
				}
				break
			}
		}
	}

	stillReferenced := make(map[string]bool, len(v.Credentials))
	for _, cred := range v.Credentials {
		if u := strings.TrimSpace(derefString(cred.LogoUrl)); u != "" {
			stillReferenced[u] = true
		}
	}

	var orphaned []string
	seenOrphan := make(map[string]bool)
	for _, ex := range existing {
		oldURL := strings.TrimSpace(derefString(ex.LogoUrl))
		if oldURL != "" && !stillReferenced[oldURL] && !seenOrphan[oldURL] {
			seenOrphan[oldURL] = true
			orphaned = append(orphaned, oldURL)
		}
	}
	return orphaned
}

func preserveServiceCardImages(v *models.ServicesSection, existing []models.ServiceCardItem) []string {
	existingByKey := make(map[string]string, len(existing))
	for _, ex := range existing {
		if u := strings.TrimSpace(derefString(ex.ImageUrl)); u != "" {
			existingByKey[strings.TrimSpace(ex.Key)] = u
		}
	}

	stillReferenced := make(map[string]bool, len(v.Cards))
	for i := range v.Cards {
		k := strings.TrimSpace(v.Cards[i].Key)
		if u, ok := existingByKey[k]; ok {
			urlCopy := u
			v.Cards[i].ImageUrl = &urlCopy
			stillReferenced[u] = true
		} else {
			v.Cards[i].ImageUrl = nil
		}
	}

	var orphaned []string
	seenOrphan := make(map[string]bool)
	for _, ex := range existing {
		oldURL := strings.TrimSpace(derefString(ex.ImageUrl))
		if oldURL != "" && !stillReferenced[oldURL] && !seenOrphan[oldURL] {
			seenOrphan[oldURL] = true
			orphaned = append(orphaned, oldURL)
		}
	}
	return orphaned
}

func preserveClientBrandLogos(v *models.ClientsSection, existing []models.ClientGroupItem) []string {
	existingByPair := make(map[string]string)
	for _, g := range existing {
		gk := strings.TrimSpace(g.Key)
		for _, b := range g.Brands {
			if u := strings.TrimSpace(derefString(b.LogoUrl)); u != "" {
				existingByPair[gk+"::"+strings.TrimSpace(b.Key)] = u
			}
		}
	}

	stillReferenced := make(map[string]bool)
	for i := range v.Groups {
		gk := strings.TrimSpace(v.Groups[i].Key)
		for j := range v.Groups[i].Brands {
			bk := strings.TrimSpace(v.Groups[i].Brands[j].Key)
			if u, ok := existingByPair[gk+"::"+bk]; ok {
				urlCopy := u
				v.Groups[i].Brands[j].LogoUrl = &urlCopy
				stillReferenced[u] = true
			} else {
				v.Groups[i].Brands[j].LogoUrl = nil
			}
		}
	}

	var orphaned []string
	seenOrphan := make(map[string]bool)
	for _, g := range existing {
		for _, b := range g.Brands {
			oldURL := strings.TrimSpace(derefString(b.LogoUrl))
			if oldURL != "" && !stillReferenced[oldURL] && !seenOrphan[oldURL] {
				seenOrphan[oldURL] = true
				orphaned = append(orphaned, oldURL)
			}
		}
	}
	return orphaned
}

func decodeStrictLandingJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return utils.ValidationErrors{
			"value": {Code: "INVALID_JSON", Message: "section value payload contains invalid or unknown fields"},
		}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return utils.ValidationErrors{
			"value": {Code: "INVALID_JSON", Message: "section value must be a single JSON value"},
		}
	}
	return nil
}

func mustMarshalLandingDefault(val any) json.RawMessage {
	b, _ := json.Marshal(val)
	return b
}

func derefString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return *ptr
}
