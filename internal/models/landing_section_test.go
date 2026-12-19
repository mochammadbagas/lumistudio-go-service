package models_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

func TestDefaultLandingSectionsMap_AllValid(t *testing.T) {
	defaults := models.DefaultLandingSectionsMap()
	if len(defaults) != len(models.OrderedLandingSectionKeys) {
		t.Fatalf("expected %d default sections, got %d", len(models.OrderedLandingSectionKeys), len(defaults))
	}

	type validator interface {
		Validate() error
	}

	for _, key := range models.OrderedLandingSectionKeys {
		val, ok := defaults[key]
		if !ok {
			t.Fatalf("missing default for key %q", key)
		}
		switch v := val.(type) {
		case models.HeroSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.AboutSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.FounderProfileSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.ServicesSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.NumbersSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.WorkflowSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.ProjectsSectionHeader:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.DeckSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.ClientsSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.CTASection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case models.FooterSection:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		case validator:
			if err := v.Validate(); err != nil {
				t.Errorf("default %q invalid: %v", key, err)
			}
		default:
			t.Fatalf("unexpected type for key %q: %T", key, val)
		}
	}
}

func TestAboutSection_WhyChooseValidation(t *testing.T) {
	defaults := models.DefaultLandingSectionsMap()
	valid := defaults[models.LandingSectionAbout].(models.AboutSection)
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}

	invalidIcon := valid
	invalidIcon.WhyChooseItems = []models.WhyChooseItem{
		{Key: "expertise", Title: "Expertise", Description: "Desc", Icon: "unknown-icon"},
	}
	if err := invalidIcon.Validate(); err == nil {
		t.Fatal("expected error for unsupported icon")
	}

	dupKey := valid
	dupKey.WhyChooseItems = []models.WhyChooseItem{
		{Key: "dup", Title: "A", Description: "Desc", Icon: "shield-check"},
		{Key: "dup", Title: "B", Description: "Desc", Icon: "dollar-sign"},
	}
	if err := dupKey.Validate(); err == nil {
		t.Fatal("expected error for duplicate key")
	}
}

func TestFooterSection_RejectsUnsafeHref(t *testing.T) {
	badHrefs := []string{
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"//evil.com",
		"//evil.com/phish",
		`/\\evil.com`,
		`/\evil.com`,
		`/articles\path`,
		"#",
		"https://lumistd.com/\x00bad",
		"/articles\x1fbad",
		"/articles\x7fbad",
	}
	for _, href := range badHrefs {
		unsafe := models.FooterSection{
			Columns: []models.FooterColumn{
				{
					Title: "Nav",
					Links: []models.FooterLink{
						{Label: "Bad", Href: href},
					},
				},
			},
		}
		err := unsafe.Validate()
		if err == nil {
			t.Fatalf("expected error for unsafe href %q, got nil", href)
		}
		var valErrs utils.ValidationErrors
		if !errors.As(err, &valErrs) || valErrs["columns[0].links[0].href"].Code != "INVALID_URL" {
			t.Fatalf("expected INVALID_URL for href %q, got %v", href, err)
		}
	}

	safe := models.FooterSection{
		Columns: []models.FooterColumn{
			{
				Title: "Nav",
				Links: []models.FooterLink{
					{Label: "Home", Href: "#hero"},
					{Label: "Blog", Href: "/articles"},
					{Label: "Nested", Href: "/articles/my-slug"},
					{Label: "Ext", Href: "https://lumistd.com"},
				},
			},
		},
	}
	if err := safe.Validate(); err != nil {
		t.Fatalf("expected valid safe links, got %v", err)
	}
}

func TestValidateOptionalURL(t *testing.T) {
	baseHero := func(u string) models.HeroSection {
		return models.HeroSection{
			Eyebrow:           "Agency",
			HeadlinePrefix:    "Pop Up",
			HeadlineHighlight: "Brand",
			Subtitle:          "Sub",
			PrimaryCtaLabel:   "Start",
			SecondaryCtaLabel: "Works",
			MascotImageUrl:    &u,
		}
	}

	badURLs := []string{
		"/uploads/",
		"/uploads/../secret",
		"/uploads/..secret",
		"/uploads/subdir/file.png",
		`/uploads/bad\file.png`,
		"/uploads/has space.png",
		"/uploads/ctrl\x00.png",
		"https://evil.com/\x00",
		"https://evil.com/bad\x7fpath",
		"ftp://files.lumistd.com/mascot.png",
		"//evil.com/mascot.png",
	}
	for _, u := range badURLs {
		h := baseHero(u)
		err := h.Validate()
		if err == nil {
			t.Fatalf("expected error for invalid URL %q, got nil", u)
		}
		var valErrs utils.ValidationErrors
		if !errors.As(err, &valErrs) || valErrs["mascotImageUrl"].Code != "INVALID_URL" {
			t.Fatalf("expected INVALID_URL for %q, got %v", u, err)
		}
	}

	goodURLs := []string{
		"/uploads/landing_hero_mascot_01JFG0TEST.webp",
		"https://media.lumistd.com/landing_hero_mascot_01JFG0TEST.webp",
	}
	for _, u := range goodURLs {
		h := baseHero(u)
		if err := h.Validate(); err != nil {
			t.Fatalf("expected valid URL %q, got %v", u, err)
		}
	}
}

func TestNumbersSection_AmbientImages(t *testing.T) {
	defaults := models.DefaultLandingSectionsMap()
	u := "https://media.lumistd.com/a.webp"

	valid := defaults[models.LandingSectionNumbersSection].(models.NumbersSection)
	valid.AmbientImages = []models.AmbientImageItem{
		{Slot: "1", Url: &u, Alt: "One"},
		{Slot: "2", Url: nil, Alt: "Two"},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected 2 complete slots valid, got %v", err)
	}

	subset := valid
	subset.AmbientImages = []models.AmbientImageItem{
		{Slot: "1", Url: &u, Alt: "One"},
	}
	if err := subset.Validate(); err == nil {
		t.Fatal("expected error when < 2 ambient slots are provided")
	}

	dupTwo := valid
	dupTwo.AmbientImages = []models.AmbientImageItem{
		{Slot: "1", Url: &u},
		{Slot: "1", Url: &u},
	}
	err := dupTwo.Validate()
	var valErrs utils.ValidationErrors
	if !errors.As(err, &valErrs) || valErrs["ambientImages[1].slot"].Code != "DUPLICATE" {
		t.Fatalf("expected DUPLICATE on ambientImages[1].slot, got %v", err)
	}
}

func TestEmptySlicesSerializeAsArray(t *testing.T) {
	defaults := models.DefaultLandingSectionsMap()

	fp := defaults[models.LandingSectionFounderProfile].(models.FounderProfileSection)
	fp.Credentials = nil
	if err := fp.Validate(); err != nil {
		t.Fatalf("FounderProfileSection.Validate failed: %v", err)
	}
	fpBytes, _ := json.Marshal(fp)
	if !strings.Contains(string(fpBytes), `"credentials":[]`) {
		t.Fatalf("expected credentials:[], got %s", string(fpBytes))
	}

	proj := defaults[models.LandingSectionProjectsSection].(models.ProjectsSectionHeader)
	proj.ArchiveSpecs = nil
	if err := proj.Validate(); err != nil {
		t.Fatalf("ProjectsSectionHeader.Validate failed: %v", err)
	}
	projBytes, _ := json.Marshal(proj)
	if !strings.Contains(string(projBytes), `"archiveSpecs":[]`) {
		t.Fatalf("expected archiveSpecs:[], got %s", string(projBytes))
	}

	deck := defaults[models.LandingSectionDeckSection].(models.DeckSection)
	deck.Highlights = nil
	deck.DeckFileUrl = nil
	if err := deck.Validate(); err != nil {
		t.Fatalf("DeckSection.Validate failed: %v", err)
	}
	deckBytes, _ := json.Marshal(deck)
	if !strings.Contains(string(deckBytes), `"highlights":[]`) {
		t.Fatalf("expected highlights:[], got %s", string(deckBytes))
	}
	if !strings.Contains(string(deckBytes), `"deckFileUrl":null`) {
		t.Fatalf("expected deckFileUrl:null without omitempty, got %s", string(deckBytes))
	}
}

func TestLandingSections_NegativeFieldErrorCodes(t *testing.T) {
	longText := strings.Repeat("x", 600)
	defaults := models.DefaultLandingSectionsMap()

	tests := []struct {
		name      string
		validate  func() error
		wantField string
		wantCode  string
	}{
		{
			name: "HeroSection missing eyebrow",
			validate: func() error {
				s := defaults[models.LandingSectionHero].(models.HeroSection)
				s.Eyebrow = "   "
				return s.Validate()
			},
			wantField: "eyebrow",
			wantCode:  "REQUIRED",
		},
		{
			name: "HeroSection primaryCtaLabel too long",
			validate: func() error {
				s := defaults[models.LandingSectionHero].(models.HeroSection)
				s.PrimaryCtaLabel = strings.Repeat("a", 61)
				return s.Validate()
			},
			wantField: "primaryCtaLabel",
			wantCode:  "TOO_LONG",
		},
		{
			name: "AboutSection missing pillarsHeading",
			validate: func() error {
				s := defaults[models.LandingSectionAbout].(models.AboutSection)
				s.PillarsHeading = ""
				return s.Validate()
			},
			wantField: "pillarsHeading",
			wantCode:  "REQUIRED",
		},
		{
			name: "FounderProfileSection too many credentials",
			validate: func() error {
				s := defaults[models.LandingSectionFounderProfile].(models.FounderProfileSection)
				s.Credentials = make([]models.FounderCredential, 13)
				for i := range s.Credentials {
					s.Credentials[i] = models.FounderCredential{Title: "T", Subtitle: "S"}
				}
				return s.Validate()
			},
			wantField: "credentials",
			wantCode:  "TOO_MANY_ITEMS",
		},
		{
			name: "ServicesSection subtitle too long",
			validate: func() error {
				s := defaults[models.LandingSectionServicesSection].(models.ServicesSection)
				s.Subtitle = longText
				return s.Validate()
			},
			wantField: "subtitle",
			wantCode:  "TOO_LONG",
		},
		{
			name: "ServicesSection duplicate card key",
			validate: func() error {
				s := defaults[models.LandingSectionServicesSection].(models.ServicesSection)
				s.Cards = []models.ServiceCardItem{
					{Key: "dup", Title: "A", Description: "Desc"},
					{Key: "dup", Title: "B", Description: "Desc"},
				}
				return s.Validate()
			},
			wantField: "cards[1].key",
			wantCode:  "DUPLICATE",
		},
		{
			name: "NumbersSection missing title",
			validate: func() error {
				s := defaults[models.LandingSectionNumbersSection].(models.NumbersSection)
				s.Title = ""
				return s.Validate()
			},
			wantField: "title",
			wantCode:  "REQUIRED",
		},
		{
			name: "NumbersSection duplicate key",
			validate: func() error {
				s := defaults[models.LandingSectionNumbersSection].(models.NumbersSection)
				s.Items = []models.NumberStatItem{
					{Key: "k1", Figure: "10", Label: "L", Sublabel: "S"},
					{Key: "k1", Figure: "20", Label: "L", Sublabel: "S"},
				}
				return s.Validate()
			},
			wantField: "items[1].key",
			wantCode:  "DUPLICATE",
		},
		{
			name: "NumbersSection empty items",
			validate: func() error {
				s := defaults[models.LandingSectionNumbersSection].(models.NumbersSection)
				s.Items = nil
				return s.Validate()
			},
			wantField: "items",
			wantCode:  "REQUIRED",
		},
		{
			name: "WorkflowSection invalid align enum",
			validate: func() error {
				s := defaults[models.LandingSectionWorkflowSection].(models.WorkflowSection)
				s.Steps = []models.WorkflowStepItem{
					{Number: "01", Title: "T", Subtitle: "S", Description: "D", Align: "center"},
				}
				return s.Validate()
			},
			wantField: "steps[0].align",
			wantCode:  "INVALID_ENUM",
		},
		{
			name: "ProjectsSectionHeader missing archiveCtaLabel",
			validate: func() error {
				s := defaults[models.LandingSectionProjectsSection].(models.ProjectsSectionHeader)
				s.ArchiveCtaLabel = ""
				return s.Validate()
			},
			wantField: "archiveCtaLabel",
			wantCode:  "REQUIRED",
		},
		{
			name: "DeckSection empty timelineOptions",
			validate: func() error {
				s := defaults[models.LandingSectionDeckSection].(models.DeckSection)
				s.TimelineOptions = nil
				return s.Validate()
			},
			wantField: "timelineOptions",
			wantCode:  "REQUIRED",
		},
		{
			name: "ClientsSection missing partnerCountLabel",
			validate: func() error {
				s := defaults[models.LandingSectionClientsSection].(models.ClientsSection)
				s.PartnerCountLabel = ""
				return s.Validate()
			},
			wantField: "partnerCountLabel",
			wantCode:  "REQUIRED",
		},
		{
			name: "ClientsSection duplicate brand key",
			validate: func() error {
				s := defaults[models.LandingSectionClientsSection].(models.ClientsSection)
				s.Groups = []models.ClientGroupItem{
					{
						Key:      "g1",
						Category: "Cat",
						Brands: []models.ClientBrandItem{
							{Key: "b1", Name: "N1", Tag: "T1"},
							{Key: "b1", Name: "N2", Tag: "T2"},
						},
					},
				}
				return s.Validate()
			},
			wantField: "groups[0].brands[1].key",
			wantCode:  "DUPLICATE",
		},
		{
			name: "CTASection missing primaryCtaLabel",
			validate: func() error {
				s := defaults[models.LandingSectionCTASection].(models.CTASection)
				s.PrimaryCtaLabel = ""
				return s.Validate()
			},
			wantField: "primaryCtaLabel",
			wantCode:  "REQUIRED",
		},
		{
			name: "FooterSection empty links",
			validate: func() error {
				s := models.FooterSection{Columns: []models.FooterColumn{{Title: "Nav", Links: nil}}}
				return s.Validate()
			},
			wantField: "columns[0].links",
			wantCode:  "REQUIRED",
		},
		{
			name: "NumbersSection invalid ambient slot enum",
			validate: func() error {
				s := defaults[models.LandingSectionNumbersSection].(models.NumbersSection)
				s.AmbientImages = []models.AmbientImageItem{
					{Slot: "1"},
					{Slot: "3"},
				}
				return s.Validate()
			},
			wantField: "ambientImages[1].slot",
			wantCode:  "INVALID_ENUM",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.validate()
			if err == nil {
				t.Fatalf("expected validation error, got nil")
			}
			var valErrs utils.ValidationErrors
			if !errors.As(err, &valErrs) {
				t.Fatalf("expected ValidationErrors, got %T (%v)", err, err)
			}
			got, ok := valErrs[tc.wantField]
			if !ok {
				t.Fatalf("expected field %q in %v", tc.wantField, valErrs)
			}
			if got.Code != tc.wantCode {
				t.Fatalf("field %q: expected code %q, got %q (%s)", tc.wantField, tc.wantCode, got.Code, got.Message)
			}
		})
	}
}

func TestSocialLinksSetting_WhatsAppValidation(t *testing.T) {
	s := models.SocialLinksSetting{
		Instagram: "https://instagram.com/lumi.digital",
		WhatsApp:  "https://wa.me/6281234567890",
		Email:     "hello@lumi.agency",
	}
	if err := s.Validate(); err != nil {
		t.Fatalf("expected valid social links, got %v", err)
	}

	bad := models.SocialLinksSetting{
		WhatsApp: "not-a-url",
	}
	if err := bad.Validate(); err == nil {
		t.Fatal("expected error for invalid whatsapp URL")
	}
}
