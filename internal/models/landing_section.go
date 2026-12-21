package models

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

const (
	LandingSectionHero            = "hero"
	LandingSectionAbout           = "about"
	LandingSectionFounderProfile  = "founder_profile"
	LandingSectionServicesSection = "services_section"
	LandingSectionNumbersSection  = "numbers_section"
	LandingSectionWorkflowSection = "workflow_section"
	LandingSectionProjectsSection = "projects_section"
	LandingSectionDeckSection     = "deck_section"
	LandingSectionClientsSection  = "clients_section"
	LandingSectionCTASection      = "cta_section"
	LandingSectionFooterSection   = "footer_section"
)

// OrderedLandingSectionKeys defines the deterministic order and strict allowlist of landing sections.
var OrderedLandingSectionKeys = []string{
	LandingSectionHero,
	LandingSectionAbout,
	LandingSectionFounderProfile,
	LandingSectionServicesSection,
	LandingSectionNumbersSection,
	LandingSectionWorkflowSection,
	LandingSectionProjectsSection,
	LandingSectionDeckSection,
	LandingSectionClientsSection,
	LandingSectionCTASection,
	LandingSectionFooterSection,
}

var allowedWhyChooseIcons = map[string]bool{
	"shield-check":  true,
	"dollar-sign":   true,
	"wand-sparkles": true,
	"sparkles":      true,
	"target":        true,
	"zap":           true,
	"award":         true,
	"check-circle":  true,
	"layers":        true,
	"compass":       true,
}

// IsValidLandingSectionKey reports whether key is in the landing section allowlist.
func IsValidLandingSectionKey(key string) bool {
	for _, k := range OrderedLandingSectionKeys {
		if k == key {
			return true
		}
	}
	return false
}

// IsValidAmbientSlot reports whether slot is an allowlisted ambient image slot ("1".."2").
func IsValidAmbientSlot(slot string) bool {
	switch slot {
	case "1", "2":
		return true
	default:
		return false
	}
}

// LandingSectionRecord represents a persisted row in the landing_sections table.
type LandingSectionRecord struct {
	ID           string          `json:"id"`
	SectionKey   string          `json:"section_key"`
	SectionValue json.RawMessage `json:"section_value"`
	UpdatedBy    *string         `json:"updated_by,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// LandingSectionItem represents a normalized landing section returned by the admin API.
type LandingSectionItem struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt *time.Time      `json:"updated_at,omitempty"`
}

// UpdateLandingSectionInput is the request payload for PUT /api/v1/admin/landing/sections/{key}.
type UpdateLandingSectionInput struct {
	Value json.RawMessage `json:"value"`
}

// HeroSection stores hero section copywriting and mascot asset metadata.
type HeroSection struct {
	Eyebrow           string  `json:"eyebrow"`
	HeadlinePrefix    string  `json:"headlinePrefix"`
	HeadlineHighlight string  `json:"headlineHighlight"`
	HeadlineSuffix    string  `json:"headlineSuffix"`
	Subtitle          string  `json:"subtitle"`
	PrimaryCtaLabel   string  `json:"primaryCtaLabel"`
	SecondaryCtaLabel string  `json:"secondaryCtaLabel"`
	MascotImageUrl    *string `json:"mascotImageUrl"`
	MascotAlt         string  `json:"mascotAlt"`
}

func (s *HeroSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.HeadlinePrefix = strings.TrimSpace(s.HeadlinePrefix)
	s.HeadlineHighlight = strings.TrimSpace(s.HeadlineHighlight)
	s.HeadlineSuffix = strings.TrimSpace(s.HeadlineSuffix)
	s.Subtitle = strings.TrimSpace(s.Subtitle)
	s.PrimaryCtaLabel = strings.TrimSpace(s.PrimaryCtaLabel)
	s.SecondaryCtaLabel = strings.TrimSpace(s.SecondaryCtaLabel)
	s.MascotAlt = strings.TrimSpace(s.MascotAlt)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "headlinePrefix", s.HeadlinePrefix, 100)
	validateRequiredText(errs, "headlineHighlight", s.HeadlineHighlight, 100)
	validateMaxLen(errs, "headlineSuffix", s.HeadlineSuffix, 100)
	validateRequiredText(errs, "subtitle", s.Subtitle, 500)
	validateRequiredText(errs, "primaryCtaLabel", s.PrimaryCtaLabel, 60)
	validateRequiredText(errs, "secondaryCtaLabel", s.SecondaryCtaLabel, 60)
	validateMaxLen(errs, "mascotAlt", s.MascotAlt, 150)
	validateOptionalURLPtr(errs, "mascotImageUrl", &s.MascotImageUrl)

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// WhyChooseItem represents a single differentiator pillar in the About section.
type WhyChooseItem struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// AboutSection stores about section copywriting, mascot visual metadata, and whyChooseItems.
type AboutSection struct {
	Eyebrow            string          `json:"eyebrow"`
	StatementPrefix    string          `json:"statementPrefix"`
	StatementHighlight string          `json:"statementHighlight"`
	StatementSuffix    string          `json:"statementSuffix"`
	PillarsHeading     string          `json:"pillarsHeading"`
	MascotImageUrl     *string         `json:"mascotImageUrl"`
	MascotAlt          string          `json:"mascotAlt"`
	WhyChooseItems     []WhyChooseItem `json:"whyChooseItems"`
}

func (s *AboutSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.StatementPrefix = strings.TrimSpace(s.StatementPrefix)
	s.StatementHighlight = strings.TrimSpace(s.StatementHighlight)
	s.StatementSuffix = strings.TrimSpace(s.StatementSuffix)
	s.PillarsHeading = strings.TrimSpace(s.PillarsHeading)
	s.MascotAlt = strings.TrimSpace(s.MascotAlt)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "statementPrefix", s.StatementPrefix, 150)
	validateRequiredText(errs, "statementHighlight", s.StatementHighlight, 150)
	validateRequiredText(errs, "statementSuffix", s.StatementSuffix, 500)
	validateRequiredText(errs, "pillarsHeading", s.PillarsHeading, 150)
	validateMaxLen(errs, "mascotAlt", s.MascotAlt, 150)
	validateOptionalURLPtr(errs, "mascotImageUrl", &s.MascotImageUrl)

	if len(s.WhyChooseItems) == 0 {
		errs["whyChooseItems"] = utils.FieldError{Code: "REQUIRED", Message: "at least one whyChoose item is required"}
	} else if len(s.WhyChooseItems) > 12 {
		errs["whyChooseItems"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 12 whyChoose items are allowed"}
	}

	seenKeys := make(map[string]bool, len(s.WhyChooseItems))
	for i := range s.WhyChooseItems {
		s.WhyChooseItems[i].Key = strings.TrimSpace(s.WhyChooseItems[i].Key)
		s.WhyChooseItems[i].Title = strings.TrimSpace(s.WhyChooseItems[i].Title)
		s.WhyChooseItems[i].Description = strings.TrimSpace(s.WhyChooseItems[i].Description)
		s.WhyChooseItems[i].Icon = strings.TrimSpace(s.WhyChooseItems[i].Icon)

		prefix := fmt.Sprintf("whyChooseItems[%d]", i)
		if s.WhyChooseItems[i].Key == "" {
			errs[prefix+".key"] = utils.FieldError{Code: "REQUIRED", Message: "key is required"}
		} else if len([]rune(s.WhyChooseItems[i].Key)) > 60 {
			errs[prefix+".key"] = utils.FieldError{Code: "TOO_LONG", Message: "key must be at most 60 characters"}
		} else if seenKeys[s.WhyChooseItems[i].Key] {
			errs[prefix+".key"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate key"}
		} else {
			seenKeys[s.WhyChooseItems[i].Key] = true
		}

		validateRequiredText(errs, prefix+".title", s.WhyChooseItems[i].Title, 100)
		validateRequiredText(errs, prefix+".description", s.WhyChooseItems[i].Description, 500)
		if !allowedWhyChooseIcons[s.WhyChooseItems[i].Icon] {
			errs[prefix+".icon"] = utils.FieldError{Code: "INVALID_ENUM", Message: "unsupported icon key"}
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// FounderCredential represents a single founder certification/credential item.
type FounderCredential struct {
	Title    string  `json:"title"`
	Subtitle string  `json:"subtitle"`
	IssuedAt string  `json:"issuedAt"`
	LogoUrl  *string `json:"logoUrl"`
}

// FounderProfileSection stores the founder profile block.
type FounderProfileSection struct {
	Name           string              `json:"name"`
	Role           string              `json:"role"`
	Location       string              `json:"location"`
	PhotoUrl       *string             `json:"photoUrl"`
	QuotePrefix    string              `json:"quotePrefix"`
	QuoteHighlight string              `json:"quoteHighlight"`
	QuoteSuffix    string              `json:"quoteSuffix"`
	BioPrimary     string              `json:"bioPrimary"`
	BioSecondary   string              `json:"bioSecondary"`
	Credentials    []FounderCredential `json:"credentials"`
}

func (s *FounderProfileSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Name = strings.TrimSpace(s.Name)
	s.Role = strings.TrimSpace(s.Role)
	s.Location = strings.TrimSpace(s.Location)
	s.QuotePrefix = strings.TrimSpace(s.QuotePrefix)
	s.QuoteHighlight = strings.TrimSpace(s.QuoteHighlight)
	s.QuoteSuffix = strings.TrimSpace(s.QuoteSuffix)
	s.BioPrimary = strings.TrimSpace(s.BioPrimary)
	s.BioSecondary = strings.TrimSpace(s.BioSecondary)

	validateRequiredText(errs, "name", s.Name, 120)
	validateRequiredText(errs, "role", s.Role, 120)
	validateRequiredText(errs, "location", s.Location, 120)
	validateOptionalURLPtr(errs, "photoUrl", &s.PhotoUrl)
	validateRequiredText(errs, "quotePrefix", s.QuotePrefix, 150)
	validateRequiredText(errs, "quoteHighlight", s.QuoteHighlight, 150)
	validateMaxLen(errs, "quoteSuffix", s.QuoteSuffix, 150)
	validateRequiredText(errs, "bioPrimary", s.BioPrimary, 1000)
	validateMaxLen(errs, "bioSecondary", s.BioSecondary, 1000)

	if s.Credentials == nil {
		s.Credentials = make([]FounderCredential, 0)
	}
	if len(s.Credentials) > 12 {
		errs["credentials"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 12 credentials are allowed"}
	}
	for i := range s.Credentials {
		s.Credentials[i].Title = strings.TrimSpace(s.Credentials[i].Title)
		s.Credentials[i].Subtitle = strings.TrimSpace(s.Credentials[i].Subtitle)
		s.Credentials[i].IssuedAt = strings.TrimSpace(s.Credentials[i].IssuedAt)

		prefix := fmt.Sprintf("credentials[%d]", i)
		validateRequiredText(errs, prefix+".title", s.Credentials[i].Title, 150)
		validateRequiredText(errs, prefix+".subtitle", s.Credentials[i].Subtitle, 150)
		validateMaxLen(errs, prefix+".issuedAt", s.Credentials[i].IssuedAt, 80)
		validateOptionalURLPtr(errs, prefix+".logoUrl", &s.Credentials[i].LogoUrl)
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// ServiceCardItem represents a single service card in services_section.
type ServiceCardItem struct {
	Key         string  `json:"key"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ImageUrl    *string `json:"imageUrl"`
}

// ServicesSection stores services section header copywriting and service cards.
type ServicesSection struct {
	Eyebrow  string            `json:"eyebrow"`
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Cards    []ServiceCardItem `json:"cards"`
}

func (s *ServicesSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.Title = strings.TrimSpace(s.Title)
	s.Subtitle = strings.TrimSpace(s.Subtitle)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "title", s.Title, 150)
	validateRequiredText(errs, "subtitle", s.Subtitle, 500)

	if len(s.Cards) == 0 {
		errs["cards"] = utils.FieldError{Code: "REQUIRED", Message: "at least one service card is required"}
	} else if len(s.Cards) > 20 {
		errs["cards"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 20 service cards are allowed"}
	}

	seenKeys := make(map[string]bool, len(s.Cards))
	for i := range s.Cards {
		s.Cards[i].Key = strings.TrimSpace(s.Cards[i].Key)
		s.Cards[i].Title = strings.TrimSpace(s.Cards[i].Title)
		s.Cards[i].Description = strings.TrimSpace(s.Cards[i].Description)

		prefix := fmt.Sprintf("cards[%d]", i)
		if s.Cards[i].Key == "" {
			errs[prefix+".key"] = utils.FieldError{Code: "REQUIRED", Message: "key is required"}
		} else if len([]rune(s.Cards[i].Key)) > 60 {
			errs[prefix+".key"] = utils.FieldError{Code: "TOO_LONG", Message: "key must be at most 60 characters"}
		} else if seenKeys[s.Cards[i].Key] {
			errs[prefix+".key"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate key"}
		} else {
			seenKeys[s.Cards[i].Key] = true
		}

		validateRequiredText(errs, prefix+".title", s.Cards[i].Title, 120)
		validateRequiredText(errs, prefix+".description", s.Cards[i].Description, 500)
		validateOptionalURLPtr(errs, prefix+".imageUrl", &s.Cards[i].ImageUrl)
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// NumberStatItem represents a single metric in numbers_section.
type NumberStatItem struct {
	Key      string `json:"key"`
	Figure   string `json:"figure"`
	Suffix   string `json:"suffix"`
	Label    string `json:"label"`
	Sublabel string `json:"sublabel"`
}

// NumbersSection stores numbers section header, metric items, and ambient decorative images.
type NumbersSection struct {
	Eyebrow       string             `json:"eyebrow"`
	Title         string             `json:"title"`
	Items         []NumberStatItem   `json:"items"`
	AmbientImages []AmbientImageItem `json:"ambientImages"`
}

func (s *NumbersSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.Title = strings.TrimSpace(s.Title)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "title", s.Title, 150)

	if len(s.Items) == 0 {
		errs["items"] = utils.FieldError{Code: "REQUIRED", Message: "at least one stat item is required"}
	} else if len(s.Items) > 10 {
		errs["items"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 10 stat items are allowed"}
	}

	seenKeys := make(map[string]bool, len(s.Items))
	for i := range s.Items {
		s.Items[i].Key = strings.TrimSpace(s.Items[i].Key)
		s.Items[i].Figure = strings.TrimSpace(s.Items[i].Figure)
		s.Items[i].Suffix = strings.TrimSpace(s.Items[i].Suffix)
		s.Items[i].Label = strings.TrimSpace(s.Items[i].Label)
		s.Items[i].Sublabel = strings.TrimSpace(s.Items[i].Sublabel)

		prefix := fmt.Sprintf("items[%d]", i)
		if s.Items[i].Key == "" {
			errs[prefix+".key"] = utils.FieldError{Code: "REQUIRED", Message: "key is required"}
		} else if len([]rune(s.Items[i].Key)) > 60 {
			errs[prefix+".key"] = utils.FieldError{Code: "TOO_LONG", Message: "key must be at most 60 characters"}
		} else if seenKeys[s.Items[i].Key] {
			errs[prefix+".key"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate key"}
		} else {
			seenKeys[s.Items[i].Key] = true
		}

		validateRequiredText(errs, prefix+".figure", s.Items[i].Figure, 20)
		validateMaxLen(errs, prefix+".suffix", s.Items[i].Suffix, 20)
		validateRequiredText(errs, prefix+".label", s.Items[i].Label, 100)
		validateRequiredText(errs, prefix+".sublabel", s.Items[i].Sublabel, 300)
	}

	if len(s.AmbientImages) < 2 {
		errs["ambientImages"] = utils.FieldError{Code: "REQUIRED", Message: "all 2 ambient image slots (1, 2) are required"}
	} else if len(s.AmbientImages) > 2 {
		errs["ambientImages"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 2 ambient image slots are allowed"}
	}

	seenSlots := make(map[string]bool, len(s.AmbientImages))
	for i := range s.AmbientImages {
		s.AmbientImages[i].Slot = strings.TrimSpace(s.AmbientImages[i].Slot)
		s.AmbientImages[i].Alt = strings.TrimSpace(s.AmbientImages[i].Alt)

		prefix := fmt.Sprintf("ambientImages[%d]", i)
		if !IsValidAmbientSlot(s.AmbientImages[i].Slot) {
			errs[prefix+".slot"] = utils.FieldError{Code: "INVALID_ENUM", Message: "slot must be one of: 1, 2"}
		} else if seenSlots[s.AmbientImages[i].Slot] {
			errs[prefix+".slot"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate slot"}
		} else {
			seenSlots[s.AmbientImages[i].Slot] = true
		}

		validateOptionalURLPtr(errs, prefix+".url", &s.AmbientImages[i].Url)
		validateMaxLen(errs, prefix+".alt", s.AmbientImages[i].Alt, 150)
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// WorkflowStepItem represents a single workflow step.
type WorkflowStepItem struct {
	Number      string `json:"number"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	Align       string `json:"align"`
}

// WorkflowSection stores workflow section header and ordered steps.
type WorkflowSection struct {
	Eyebrow string             `json:"eyebrow"`
	Title   string             `json:"title"`
	Steps   []WorkflowStepItem `json:"steps"`
}

func (s *WorkflowSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.Title = strings.TrimSpace(s.Title)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "title", s.Title, 150)

	if len(s.Steps) == 0 {
		errs["steps"] = utils.FieldError{Code: "REQUIRED", Message: "at least one workflow step is required"}
	} else if len(s.Steps) > 12 {
		errs["steps"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 12 workflow steps are allowed"}
	}

	for i := range s.Steps {
		s.Steps[i].Number = strings.TrimSpace(s.Steps[i].Number)
		s.Steps[i].Title = strings.TrimSpace(s.Steps[i].Title)
		s.Steps[i].Subtitle = strings.TrimSpace(s.Steps[i].Subtitle)
		s.Steps[i].Description = strings.TrimSpace(s.Steps[i].Description)
		s.Steps[i].Align = strings.TrimSpace(s.Steps[i].Align)

		prefix := fmt.Sprintf("steps[%d]", i)
		validateRequiredText(errs, prefix+".number", s.Steps[i].Number, 10)
		validateRequiredText(errs, prefix+".title", s.Steps[i].Title, 120)
		validateRequiredText(errs, prefix+".subtitle", s.Steps[i].Subtitle, 150)
		validateRequiredText(errs, prefix+".description", s.Steps[i].Description, 600)
		if s.Steps[i].Align != "left" && s.Steps[i].Align != "right" {
			errs[prefix+".align"] = utils.FieldError{Code: "INVALID_ENUM", Message: "align must be one of: left, right"}
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// ArchiveSpecItem represents a specification badge in projects_section.
type ArchiveSpecItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ProjectsSectionHeader stores projects section intro, archive copywriting, and archive specs.
type ProjectsSectionHeader struct {
	IntroEyebrow       string            `json:"introEyebrow"`
	IntroDescription   string            `json:"introDescription"`
	ArchiveEyebrow     string            `json:"archiveEyebrow"`
	ArchiveTitle       string            `json:"archiveTitle"`
	ArchiveDescription string            `json:"archiveDescription"`
	ArchiveCtaLabel    string            `json:"archiveCtaLabel"`
	ArchiveSpecs       []ArchiveSpecItem `json:"archiveSpecs"`
}

func (s *ProjectsSectionHeader) Validate() error {
	errs := make(utils.ValidationErrors)
	s.IntroEyebrow = strings.TrimSpace(s.IntroEyebrow)
	s.IntroDescription = strings.TrimSpace(s.IntroDescription)
	s.ArchiveEyebrow = strings.TrimSpace(s.ArchiveEyebrow)
	s.ArchiveTitle = strings.TrimSpace(s.ArchiveTitle)
	s.ArchiveDescription = strings.TrimSpace(s.ArchiveDescription)
	s.ArchiveCtaLabel = strings.TrimSpace(s.ArchiveCtaLabel)

	validateRequiredText(errs, "introEyebrow", s.IntroEyebrow, 120)
	validateRequiredText(errs, "introDescription", s.IntroDescription, 500)
	validateRequiredText(errs, "archiveEyebrow", s.ArchiveEyebrow, 120)
	validateRequiredText(errs, "archiveTitle", s.ArchiveTitle, 150)
	validateRequiredText(errs, "archiveDescription", s.ArchiveDescription, 500)
	validateRequiredText(errs, "archiveCtaLabel", s.ArchiveCtaLabel, 80)

	if s.ArchiveSpecs == nil {
		s.ArchiveSpecs = make([]ArchiveSpecItem, 0)
	}
	if len(s.ArchiveSpecs) > 10 {
		errs["archiveSpecs"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 10 archiveSpecs are allowed"}
	}
	for i := range s.ArchiveSpecs {
		s.ArchiveSpecs[i].Label = strings.TrimSpace(s.ArchiveSpecs[i].Label)
		s.ArchiveSpecs[i].Value = strings.TrimSpace(s.ArchiveSpecs[i].Value)
		prefix := fmt.Sprintf("archiveSpecs[%d]", i)
		validateRequiredText(errs, prefix+".label", s.ArchiveSpecs[i].Label, 60)
		validateRequiredText(errs, prefix+".value", s.ArchiveSpecs[i].Value, 120)
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// DeckSection stores the Private Portfolio Deck modal copywriting and private PDF file URL.
type DeckSection struct {
	Eyebrow             string   `json:"eyebrow"`
	TitlePrefix         string   `json:"titlePrefix"`
	TitleHighlight      string   `json:"titleHighlight"`
	TitleSuffix         string   `json:"titleSuffix"`
	Description         string   `json:"description"`
	Highlights          []string `json:"highlights"`
	FormatLabel         string   `json:"formatLabel"`
	UpdatedLabel        string   `json:"updatedLabel"`
	FormEyebrow         string   `json:"formEyebrow"`
	FormTitle           string   `json:"formTitle"`
	FormDescription     string   `json:"formDescription"`
	SubmitLabel         string   `json:"submitLabel"`
	TimelineOptions     []string `json:"timelineOptions"`
	ConfirmationEyebrow string   `json:"confirmationEyebrow"`
	ConfirmationTitle   string   `json:"confirmationTitle"`
	SpamNoticeTitle     string   `json:"spamNoticeTitle"`
	SpamNoticeBody      string   `json:"spamNoticeBody"`
	CloseLabel          string   `json:"closeLabel"`
	DeckFileUrl         *string  `json:"deckFileUrl"`
}

func (s *DeckSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.TitlePrefix = strings.TrimSpace(s.TitlePrefix)
	s.TitleHighlight = strings.TrimSpace(s.TitleHighlight)
	s.TitleSuffix = strings.TrimSpace(s.TitleSuffix)
	s.Description = strings.TrimSpace(s.Description)
	s.FormatLabel = strings.TrimSpace(s.FormatLabel)
	s.UpdatedLabel = strings.TrimSpace(s.UpdatedLabel)
	s.FormEyebrow = strings.TrimSpace(s.FormEyebrow)
	s.FormTitle = strings.TrimSpace(s.FormTitle)
	s.FormDescription = strings.TrimSpace(s.FormDescription)
	s.SubmitLabel = strings.TrimSpace(s.SubmitLabel)
	s.ConfirmationEyebrow = strings.TrimSpace(s.ConfirmationEyebrow)
	s.ConfirmationTitle = strings.TrimSpace(s.ConfirmationTitle)
	s.SpamNoticeTitle = strings.TrimSpace(s.SpamNoticeTitle)
	s.SpamNoticeBody = strings.TrimSpace(s.SpamNoticeBody)
	s.CloseLabel = strings.TrimSpace(s.CloseLabel)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "titlePrefix", s.TitlePrefix, 100)
	validateRequiredText(errs, "titleHighlight", s.TitleHighlight, 100)
	validateMaxLen(errs, "titleSuffix", s.TitleSuffix, 100)
	validateRequiredText(errs, "description", s.Description, 500)
	validateRequiredText(errs, "formatLabel", s.FormatLabel, 80)
	validateRequiredText(errs, "updatedLabel", s.UpdatedLabel, 80)
	validateRequiredText(errs, "formEyebrow", s.FormEyebrow, 100)
	validateRequiredText(errs, "formTitle", s.FormTitle, 120)
	validateRequiredText(errs, "formDescription", s.FormDescription, 400)
	validateRequiredText(errs, "submitLabel", s.SubmitLabel, 80)
	validateRequiredText(errs, "confirmationEyebrow", s.ConfirmationEyebrow, 100)
	validateRequiredText(errs, "confirmationTitle", s.ConfirmationTitle, 150)
	validateRequiredText(errs, "spamNoticeTitle", s.SpamNoticeTitle, 150)
	validateRequiredText(errs, "spamNoticeBody", s.SpamNoticeBody, 400)
	validateRequiredText(errs, "closeLabel", s.CloseLabel, 80)
	validateOptionalURLPtr(errs, "deckFileUrl", &s.DeckFileUrl)

	if s.Highlights == nil {
		s.Highlights = make([]string, 0)
	}
	if len(s.Highlights) > 10 {
		errs["highlights"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 10 highlights are allowed"}
	}
	for i := range s.Highlights {
		s.Highlights[i] = strings.TrimSpace(s.Highlights[i])
		validateRequiredText(errs, fmt.Sprintf("highlights[%d]", i), s.Highlights[i], 200)
	}

	if len(s.TimelineOptions) == 0 {
		errs["timelineOptions"] = utils.FieldError{Code: "REQUIRED", Message: "at least one timeline option is required"}
	} else if len(s.TimelineOptions) > 10 {
		errs["timelineOptions"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 10 timeline options are allowed"}
	}
	for i := range s.TimelineOptions {
		s.TimelineOptions[i] = strings.TrimSpace(s.TimelineOptions[i])
		validateRequiredText(errs, fmt.Sprintf("timelineOptions[%d]", i), s.TimelineOptions[i], 100)
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// ClientBrandItem represents a single client brand inside a client group.
type ClientBrandItem struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Tag     string  `json:"tag"`
	LogoUrl *string `json:"logoUrl"`
}

// ClientGroupItem represents a category group of client brands.
type ClientGroupItem struct {
	Key      string            `json:"key"`
	Category string            `json:"category"`
	Brands   []ClientBrandItem `json:"brands"`
}

// ClientsSection stores clients section copywriting and grouped partner brands.
type ClientsSection struct {
	Eyebrow           string            `json:"eyebrow"`
	Title             string            `json:"title"`
	Subtitle          string            `json:"subtitle"`
	PartnerCountLabel string            `json:"partnerCountLabel"`
	Groups            []ClientGroupItem `json:"groups"`
}

func (s *ClientsSection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.Title = strings.TrimSpace(s.Title)
	s.Subtitle = strings.TrimSpace(s.Subtitle)
	s.PartnerCountLabel = strings.TrimSpace(s.PartnerCountLabel)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "title", s.Title, 150)
	validateRequiredText(errs, "subtitle", s.Subtitle, 500)
	validateRequiredText(errs, "partnerCountLabel", s.PartnerCountLabel, 80)

	if len(s.Groups) == 0 {
		errs["groups"] = utils.FieldError{Code: "REQUIRED", Message: "at least one client group is required"}
	} else if len(s.Groups) > 12 {
		errs["groups"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 12 client groups are allowed"}
	}

	seenGroupKeys := make(map[string]bool, len(s.Groups))
	for i := range s.Groups {
		s.Groups[i].Key = strings.TrimSpace(s.Groups[i].Key)
		s.Groups[i].Category = strings.TrimSpace(s.Groups[i].Category)

		groupPrefix := fmt.Sprintf("groups[%d]", i)
		if s.Groups[i].Key == "" {
			errs[groupPrefix+".key"] = utils.FieldError{Code: "REQUIRED", Message: "key is required"}
		} else if len([]rune(s.Groups[i].Key)) > 60 {
			errs[groupPrefix+".key"] = utils.FieldError{Code: "TOO_LONG", Message: "key must be at most 60 characters"}
		} else if seenGroupKeys[s.Groups[i].Key] {
			errs[groupPrefix+".key"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate key"}
		} else {
			seenGroupKeys[s.Groups[i].Key] = true
		}

		validateRequiredText(errs, groupPrefix+".category", s.Groups[i].Category, 100)

		if len(s.Groups[i].Brands) == 0 {
			errs[groupPrefix+".brands"] = utils.FieldError{Code: "REQUIRED", Message: "at least one brand is required"}
		} else if len(s.Groups[i].Brands) > 30 {
			errs[groupPrefix+".brands"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 30 brands per group are allowed"}
		}

		seenBrandKeys := make(map[string]bool, len(s.Groups[i].Brands))
		for j := range s.Groups[i].Brands {
			s.Groups[i].Brands[j].Key = strings.TrimSpace(s.Groups[i].Brands[j].Key)
			s.Groups[i].Brands[j].Name = strings.TrimSpace(s.Groups[i].Brands[j].Name)
			s.Groups[i].Brands[j].Tag = strings.TrimSpace(s.Groups[i].Brands[j].Tag)

			brandPrefix := fmt.Sprintf("%s.brands[%d]", groupPrefix, j)
			if s.Groups[i].Brands[j].Key == "" {
				errs[brandPrefix+".key"] = utils.FieldError{Code: "REQUIRED", Message: "key is required"}
			} else if len([]rune(s.Groups[i].Brands[j].Key)) > 60 {
				errs[brandPrefix+".key"] = utils.FieldError{Code: "TOO_LONG", Message: "key must be at most 60 characters"}
			} else if seenBrandKeys[s.Groups[i].Brands[j].Key] {
				errs[brandPrefix+".key"] = utils.FieldError{Code: "DUPLICATE", Message: "duplicate key"}
			} else {
				seenBrandKeys[s.Groups[i].Brands[j].Key] = true
			}

			validateRequiredText(errs, brandPrefix+".name", s.Groups[i].Brands[j].Name, 120)
			validateRequiredText(errs, brandPrefix+".tag", s.Groups[i].Brands[j].Tag, 100)
			validateOptionalURLPtr(errs, brandPrefix+".logoUrl", &s.Groups[i].Brands[j].LogoUrl)
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// CTASection stores landing CTA copywriting (email comes from settings.social_links).
type CTASection struct {
	Eyebrow           string `json:"eyebrow"`
	HeadlinePrefix    string `json:"headlinePrefix"`
	HeadlineHighlight string `json:"headlineHighlight"`
	HeadlineSuffix    string `json:"headlineSuffix"`
	Description       string `json:"description"`
	PrimaryCtaLabel   string `json:"primaryCtaLabel"`
}

func (s *CTASection) Validate() error {
	errs := make(utils.ValidationErrors)
	s.Eyebrow = strings.TrimSpace(s.Eyebrow)
	s.HeadlinePrefix = strings.TrimSpace(s.HeadlinePrefix)
	s.HeadlineHighlight = strings.TrimSpace(s.HeadlineHighlight)
	s.HeadlineSuffix = strings.TrimSpace(s.HeadlineSuffix)
	s.Description = strings.TrimSpace(s.Description)
	s.PrimaryCtaLabel = strings.TrimSpace(s.PrimaryCtaLabel)

	validateRequiredText(errs, "eyebrow", s.Eyebrow, 120)
	validateRequiredText(errs, "headlinePrefix", s.HeadlinePrefix, 120)
	validateRequiredText(errs, "headlineHighlight", s.HeadlineHighlight, 100)
	validateMaxLen(errs, "headlineSuffix", s.HeadlineSuffix, 150)
	validateRequiredText(errs, "description", s.Description, 500)
	validateRequiredText(errs, "primaryCtaLabel", s.PrimaryCtaLabel, 80)

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// FooterLink represents a single link in a footer navigation column.
type FooterLink struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// FooterColumn represents a column of links in the footer.
type FooterColumn struct {
	Title string       `json:"title"`
	Links []FooterLink `json:"links"`
}

// FooterSection stores footer navigation columns (summary and copyright come from settings.site_profile).
type FooterSection struct {
	Columns []FooterColumn `json:"columns"`
}

func (s *FooterSection) Validate() error {
	errs := make(utils.ValidationErrors)
	if len(s.Columns) == 0 {
		errs["columns"] = utils.FieldError{Code: "REQUIRED", Message: "at least one footer column is required"}
		return errs
	}
	if len(s.Columns) > 6 {
		errs["columns"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 6 footer columns are allowed"}
		return errs
	}

	for i := range s.Columns {
		s.Columns[i].Title = strings.TrimSpace(s.Columns[i].Title)
		colPrefix := fmt.Sprintf("columns[%d]", i)
		validateRequiredText(errs, colPrefix+".title", s.Columns[i].Title, 80)

		if len(s.Columns[i].Links) == 0 {
			errs[colPrefix+".links"] = utils.FieldError{Code: "REQUIRED", Message: "at least one link is required"}
		} else if len(s.Columns[i].Links) > 15 {
			errs[colPrefix+".links"] = utils.FieldError{Code: "TOO_MANY_ITEMS", Message: "at most 15 links per column are allowed"}
		}
		for j := range s.Columns[i].Links {
			s.Columns[i].Links[j].Label = strings.TrimSpace(s.Columns[i].Links[j].Label)
			s.Columns[i].Links[j].Href = strings.TrimSpace(s.Columns[i].Links[j].Href)

			linkPrefix := fmt.Sprintf("%s.links[%d]", colPrefix, j)
			validateRequiredText(errs, linkPrefix+".label", s.Columns[i].Links[j].Label, 80)
			if s.Columns[i].Links[j].Href == "" {
				errs[linkPrefix+".href"] = utils.FieldError{Code: "REQUIRED", Message: "href is required"}
			} else if !isSafeLinkHref(s.Columns[i].Links[j].Href) {
				errs[linkPrefix+".href"] = utils.FieldError{Code: "INVALID_URL", Message: "href must be a valid anchor (#...), relative path (/...), or http/https URL"}
			}
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

// AmbientImageItem represents a single ambient decorative image slot ("1".."2") in numbers_section.
type AmbientImageItem struct {
	Slot string  `json:"slot"`
	Url  *string `json:"url"`
	Alt  string  `json:"alt"`
}

// DefaultLandingSectionsMap returns the default JSON value for every allowlisted landing section key.
func DefaultLandingSectionsMap() map[string]any {
	heroMascot := "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp"
	aboutMascot := "https://media.lumistd.com/01M9R91HDSK3B7AJPYEGXE2JA8.webp"
	founderPhoto := "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?auto=format&fit=crop&w=1200&q=80"
	cred1Logo := "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?auto=format&fit=crop&w=400&h=400&q=80"
	cred2Logo := "https://images.unsplash.com/photo-1550684848-fac1c5b4e853?auto=format&fit=crop&w=400&h=400&q=80"
	cred3Logo := "https://images.unsplash.com/photo-1579783902614-a3fb3927b6a5?auto=format&fit=crop&w=400&h=400&q=80"
	svc1Img := "https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?auto=format&fit=crop&w=1000&q=80"
	svc2Img := "https://images.unsplash.com/photo-1471341971476-ae15ff5dd4ea?auto=format&fit=crop&w=1000&q=80"
	svc3Img := "https://images.unsplash.com/photo-1558655146-d09347e92766?auto=format&fit=crop&w=1000&q=80"
	svc4Img := "https://images.unsplash.com/photo-1534528741775-53994a69daeb?auto=format&fit=crop&w=1000&q=80"
	svc5Img := "https://images.unsplash.com/photo-1498050108023-c5249f4df085?auto=format&fit=crop&w=1000&q=80"
	svc6Img := "https://images.unsplash.com/photo-1455849318743-b2233052fcff?auto=format&fit=crop&w=1000&q=80"
	clientLegacyLogo := "https://storage.googleapis.com/pr-newsroom-wp/1/2023/05/Spotify_Primary_Logo_RGB_Green.png"
	clientFinEdgeLogo := "https://upload.wikimedia.org/wikipedia/commons/0/05/Facebook_Logo_%282019%29.png"
	clientKaryaLogo := "https://storage.googleapis.com/pr-newsroom-wp/1/2023/05/Spotify_Full_Logo_RGB_Green.png"
	clientMedikaLogo := "https://images.unsplash.com/photo-1557672172-298e090bd0f1?auto=format&fit=crop&w=1000&q=80"
	amb1 := "https://images.unsplash.com/photo-1558655146-d09347e92766?auto=format&fit=crop&w=600&q=80"
	amb2 := "https://images.unsplash.com/photo-1455849318743-b2233052fcff?auto=format&fit=crop&w=600&q=80"

	return map[string]any{
		LandingSectionHero: HeroSection{
			Eyebrow:           "Creative & Digital Agency",
			HeadlinePrefix:    "Pop Up Your",
			HeadlineHighlight: "Brand",
			HeadlineSuffix:    "In Digital World",
			Subtitle:          "Helping ambitious brands stand out through bold visual storytelling, social media strategy, and impactful design.",
			PrimaryCtaLabel:   "Start a Project",
			SecondaryCtaLabel: "Explore Works",
			MascotImageUrl:    &heroMascot,
			MascotAlt:         "Lumi Studio Mascot",
		},
		LandingSectionAbout: AboutSection{
			Eyebrow:            "Elevate Your Brand with LUMI Studio",
			StatementPrefix:    "Transforming Ideas into",
			StatementHighlight: "Impactful Designs",
			StatementSuffix:    "Explore how our innovative design solutions can enhance your brand's presence and captivate your audience through visually compelling narratives",
			PillarsHeading:     "What Makes Us Different?",
			MascotImageUrl:     &aboutMascot,
			MascotAlt:          "Lumi Studio Creative Visual",
			WhyChooseItems: []WhyChooseItem{
				{
					Key:         "expertise",
					Title:       "Expertise",
					Description: "LUMI is very expertise in emerging and mid-sized brands built for entrepreneurs and businesses that don't have time.",
					Icon:        "shield-check",
				},
				{
					Key:         "budget-friendly",
					Title:       "Budget Friendly",
					Description: "LUMI Studio delivers agency level creativity and high quality execution, but at a leaner, more efficient cost perfect for growing brands.",
					Icon:        "dollar-sign",
				},
				{
					Key:         "tailored",
					Title:       "Tailored",
					Description: "We craft a digital presence that makes smaller brands look, feel, and perform like industry leaders.",
					Icon:        "wand-sparkles",
				},
			},
		},
		LandingSectionFounderProfile: FounderProfileSection{
			Name:           "Milzam Ghazian Alhazmi",
			Role:           "Founder & Creative Director",
			Location:       "Jakarta / Global",
			PhotoUrl:       &founderPhoto,
			QuotePrefix:    "We turn ambitious ideas into",
			QuoteHighlight: "impactful digital stories",
			QuoteSuffix:    "that help brands pop up and stay remembered.",
			BioPrimary:     "With over 7 years of hands-on experience across branding, social media direction, and digital campaigns, our founder built Lumi to bridge expressive design with real commercial growth.",
			BioSecondary:   "Having partnered with emerging local favorites and international brands across fintech, luxury fashion, and F&B, he leads every project with sharp visual intuition and collaborative clarity.",
			Credentials: []FounderCredential{
				{Title: "Google Indonesia", Subtitle: "Google For Your Business", IssuedAt: "Issued Oct 2019", LogoUrl: &cred1Logo},
				{Title: "Indonesian Ministry of Communication and Digital Affairs", Subtitle: "Informatics Change Agent", IssuedAt: "Issued April 2016", LogoUrl: &cred2Logo},
				{Title: "Indonesian Professional Certification Authority", Subtitle: "Media Relation Officer", IssuedAt: "Issued Oct 2021", LogoUrl: &cred3Logo},
			},
		},
		LandingSectionServicesSection: ServicesSection{
			Eyebrow:  "Our Services",
			Title:    "Creative & Digital Solutions",
			Subtitle: "Thoughtful design, social direction, and campaigns crafted to help brands stand out.",
			Cards: []ServiceCardItem{
				{
					Key:         "social-media-management",
					Title:       "Social Media Management",
					Description: "End-to-end Instagram, TikTok, and social channel direction—from monthly content pillars and copywriting to cohesive feed curation.",
					ImageUrl:    &svc1Img,
				},
				{
					Key:         "video-production",
					Title:       "Video & Reels Production",
					Description: "High-retention short-form Reels, product films, and motion edits crafted to capture attention within the first three seconds.",
					ImageUrl:    &svc2Img,
				},
				{
					Key:         "digital-strategy",
					Title:       "Digital Campaign Strategy",
					Description: "Integrated launch roadmaps and creative campaign direction engineered to amplify reach and drive measurable growth.",
					ImageUrl:    &svc3Img,
				},
				{
					Key:         "brand-identity",
					Title:       "Branding & Visual Identity",
					Description: "Distinctive logos, brand guidelines, packaging systems, and visual storytelling that set your business apart.",
					ImageUrl:    &svc4Img,
				},
				{
					Key:         "web-design",
					Title:       "Web Design & Development",
					Description: "Fast, responsive landing pages and digital flagships designed to convert visitors into loyal customers.",
					ImageUrl:    &svc5Img,
				},
				{
					Key:         "performance-ads",
					Title:       "Social Media Ads",
					Description: "Thumb-stopping ad creatives paired with data-backed Meta and TikTok media buying to maximize ROAS and qualified leads.",
					ImageUrl:    &svc6Img,
				},
			},
		},
		LandingSectionNumbersSection: NumbersSection{
			Eyebrow: "Us In Numbers",
			Title:   "Consistent Craft Over Time",
			Items: []NumberStatItem{
				{Key: "projects", Figure: "675", Suffix: "+", Label: "Projects Completed", Sublabel: "Branding, social ecosystems, and digital campaigns shipped."},
				{Key: "years", Figure: "07", Suffix: "yrs", Label: "Creative Experience", Sublabel: "Building distinctive digital brands consistently since 2019."},
				{Key: "team", Figure: "10", Suffix: "+", Label: "Creative Specialists", Sublabel: "Art directors, strategists, editors, and visual storytellers."},
			},
			AmbientImages: []AmbientImageItem{
				{Slot: "1", Url: &amb1, Alt: "Creative studio visual"},
				{Slot: "2", Url: &amb2, Alt: "Creative agency studio atmosphere"},
			},
		},
		LandingSectionWorkflowSection: WorkflowSection{
			Eyebrow: "Workflow",
			Title:   "Explore Our Workflow Steps",
			Steps: []WorkflowStepItem{
				{
					Number:      "01",
					Title:       "Brief & Discovery",
					Subtitle:    "Aligning Vision & Goals",
					Description: "We dive deep into your brand story, audience behavior, competitors, and growth targets to establish a clear creative brief and strategic direction.",
					Align:       "left",
				},
				{
					Number:      "02",
					Title:       "Creative Execution",
					Subtitle:    "Design, Content & Production",
					Description: "Our creative team translates strategy into cohesive visual systems, scroll-stopping social feeds, motion assets, and conversion-focused touchpoints.",
					Align:       "right",
				},
				{
					Number:      "03",
					Title:       "Delivery & Optimization",
					Subtitle:    "Launch, Measure & Scale",
					Description: "We finalize every deliverable with precision, launch seamlessly across digital channels, and refine performance using real engagement insights.",
					Align:       "left",
				},
			},
		},
		LandingSectionProjectsSection: ProjectsSectionHeader{
			IntroEyebrow:       "Check Our Latest Works",
			IntroDescription:   "Selected brand transformations, social media visual systems, and digital campaigns crafted to help ambitious businesses pop up in their market.",
			ArchiveEyebrow:     "Selected Archive • 675+ Works",
			ArchiveTitle:       "View More Portfolio",
			ArchiveDescription: "Explore our curated deck of brand identities, social media visual systems, and digital campaigns tailored to your industry.",
			ArchiveCtaLabel:    "Request Full Deck",
			ArchiveSpecs: []ArchiveSpecItem{
				{Label: "Format", Value: "45-Page PDF Deck"},
				{Label: "Archive Scope", Value: "35+ Case Studies"},
				{Label: "Delivery", Value: "Direct to Email"},
			},
		},
		LandingSectionDeckSection: DeckSection{
			Eyebrow:        "Private Portfolio Deck",
			TitlePrefix:    "Inside Our",
			TitleHighlight: "2026",
			TitleSuffix:    "Studio Deck",
			Description:    "A curated 45-page PDF showcasing our latest brand transformations, social systems, and campaign results.",
			Highlights: []string{
				"35+ full visual identity & feed transformations",
				"Before-after metrics & campaign ROAS breakdowns",
				"Retainer scope & creative production timeline",
			},
			FormatLabel:         "PDF • 45 Pages",
			UpdatedLabel:        "Updated Q2 2026",
			FormEyebrow:         "Portfolio Access",
			FormTitle:           "Request Full Deck",
			FormDescription:     "Enter your details to unlock our private PDF portfolio curated for your industry.",
			SubmitLabel:         "Send Full Deck to Email",
			TimelineOptions:     []string{"Immediate (Within 2 Weeks)", "1 – 2 Months", "3 – 6 Months", "Exploratory / Flexible"},
			ConfirmationEyebrow: "Email Terkirim",
			ConfirmationTitle:   "Portfolio Deck Telah Dikirim!",
			SpamNoticeTitle:     "Tidak ada di kotak masuk?",
			SpamNoticeBody:      "Silakan periksa folder Spam atau Junk pada email Anda apabila pesan belum terlihat di Inbox.",
			CloseLabel:          "Mengerti, Tutup",
		},
		LandingSectionClientsSection: ClientsSection{
			Eyebrow:           "Our Clients",
			Title:             "Brands That Pop Up With Us",
			Subtitle:          "Trusted by growing and established brands across F&B, lifestyle, and digital ventures.",
			PartnerCountLabel: "27+ Partner Brands",
			Groups: []ClientGroupItem{
				{
					Key:      "food-beverage",
					Category: "Food & Beverage",
					Brands: []ClientBrandItem{
						{Key: "kopi-nala", Name: "Kopi Nala", Tag: "Coffee Roastery"},
						{Key: "bakmi-karsa", Name: "Bakmi Karsa", Tag: "Artisan Culinary"},
						{Key: "sora-matcha", Name: "Sora Matcha", Tag: "Tea House"},
						{Key: "bite-and-co", Name: "Bite & Co.", Tag: "Bakery & Pastry"},
						{Key: "dapur-rantau", Name: "Dapur Rantau", Tag: "Indonesian Dining"},
						{Key: "gula-aren-lab", Name: "Gula Aren Lab", Tag: "Beverage Brand"},
						{Key: "mochi-bliss", Name: "Mochi Bliss", Tag: "Dessert Bar"},
						{Key: "sambal-jawara", Name: "Sambal Jawara", Tag: "Packaged F&B"},
						{Key: "teras-bistro", Name: "Teras Bistro", Tag: "All-Day Cafe"},
					},
				},
				{
					Key:      "fashion-lifestyle",
					Category: "Fashion & Lifestyle",
					Brands: []ClientBrandItem{
						{Key: "luxury-rerent", Name: "Luxury reRent", Tag: "Designer Rental"},
						{Key: "hippo-standard", Name: "Hippo Standard", Tag: "Family Care"},
						{Key: "vela-studio", Name: "Vela Studio", Tag: "Modest Wear"},
						{Key: "kala-footwear", Name: "Kala Footwear", Tag: "Local Sneakers"},
						{Key: "sera-botanicals", Name: "Sera Botanicals", Tag: "Skincare"},
						{Key: "nusa-living", Name: "Nusa Living", Tag: "Home Decor"},
						{Key: "aurelia-jewels", Name: "Aurelia Jewels", Tag: "Fine Accessories"},
						{Key: "monokrom-id", Name: "Monokrom ID", Tag: "Streetwear"},
						{Key: "loom-and-linen", Name: "Loom & Linen", Tag: "Apparel"},
					},
				},
				{
					Key:      "fintech-others",
					Category: "Fintech & Others",
					Brands: []ClientBrandItem{
						{Key: "legacy-funded", Name: "Legacy Funded", Tag: "Prop Trading", LogoUrl: &clientLegacyLogo},
						{Key: "finedge-asia", Name: "FinEdge Asia", Tag: "Wealth Tech", LogoUrl: &clientFinEdgeLogo},
						{Key: "karya-properti", Name: "Karya Properti", Tag: "Real Estate", LogoUrl: &clientKaryaLogo},
						{Key: "medika-care", Name: "Medika Care", Tag: "Health Clinic", LogoUrl: &clientMedikaLogo},
						{Key: "ruang-belajar", Name: "Ruang Belajar", Tag: "EdTech"},
						{Key: "velo-logistics", Name: "Velo Logistics", Tag: "Supply Chain"},
						{Key: "aksara-legal", Name: "Aksara Legal", Tag: "Advisory"},
						{Key: "nusantara-auto", Name: "Nusantara Auto", Tag: "Automotive"},
						{Key: "sinar-energi", Name: "Sinar Energi", Tag: "Clean Tech"},
					},
				},
			},
		},
		LandingSectionCTASection: CTASection{
			Eyebrow:           "Start a Project",
			HeadlinePrefix:    "Ready to make your",
			HeadlineHighlight: "brand",
			HeadlineSuffix:    "pop up in the digital world?",
			Description:       "Tell us about your goals and timeline. Our team will craft a tailored creative direction for your brand.",
			PrimaryCtaLabel:   "Start a Project",
		},
		LandingSectionFooterSection: FooterSection{
			Columns: []FooterColumn{
				{
					Title: "Navigation",
					Links: []FooterLink{
						{Label: "Home", Href: "#hero"},
						{Label: "About", Href: "#about"},
						{Label: "Founder", Href: "#founder"},
						{Label: "Services", Href: "#services"},
						{Label: "Workflow", Href: "#workflow"},
						{Label: "Work", Href: "#projects"},
						{Label: "Clients", Href: "#clients"},
					},
				},
				{
					Title: "Featured Work",
					Links: []FooterLink{
						{Label: "Legacy Funded Markets", Href: "#projects"},
						{Label: "Luxury reRent", Href: "#projects"},
						{Label: "Hippo Standard Indonesia", Href: "#projects"},
					},
				},
				{
					Title: "Services",
					Links: []FooterLink{
						{Label: "Social Media Management", Href: "#services"},
						{Label: "Video & Reels Production", Href: "#services"},
						{Label: "Branding & Visual Identity", Href: "#services"},
					},
				},
			},
		},
	}
}

func validateRequiredText(errs utils.ValidationErrors, field, val string, maxLen int) {
	if val == "" {
		errs[field] = utils.FieldError{Code: "REQUIRED", Message: field + " is required"}
		return
	}
	if len([]rune(val)) > maxLen {
		errs[field] = utils.FieldError{Code: "TOO_LONG", Message: fmt.Sprintf("%s must be at most %d characters", field, maxLen)}
	}
}

func validateMaxLen(errs utils.ValidationErrors, field, val string, maxLen int) {
	if len([]rune(val)) > maxLen {
		errs[field] = utils.FieldError{Code: "TOO_LONG", Message: fmt.Sprintf("%s must be at most %d characters", field, maxLen)}
	}
}

func hasASCIIControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func validateOptionalURLPtr(errs utils.ValidationErrors, field string, ptr **string) {
	if ptr == nil || *ptr == nil {
		return
	}
	trimmed := strings.TrimSpace(**ptr)
	if trimmed == "" {
		*ptr = nil
		return
	}
	if len(trimmed) > 500 {
		errs[field] = utils.FieldError{Code: "TOO_LONG", Message: field + " must be at most 500 characters"}
		return
	}
	if hasASCIIControl(trimmed) || strings.ContainsAny(trimmed, " \\") {
		errs[field] = utils.FieldError{Code: "INVALID_URL", Message: field + " must be a valid http, https, or /uploads/ URL"}
		return
	}
	// Allow either flat /uploads/<filename> path or full http/https URL
	if strings.HasPrefix(trimmed, "/uploads/") {
		name := strings.TrimPrefix(trimmed, "/uploads/")
		if name == "" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			errs[field] = utils.FieldError{Code: "INVALID_URL", Message: field + " must be a valid http, https, or /uploads/ URL"}
			return
		}
		*ptr = &trimmed
		return
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		errs[field] = utils.FieldError{Code: "INVALID_URL", Message: field + " must be a valid http, https, or /uploads/ URL"}
		return
	}
	*ptr = &trimmed
}

func isSafeLinkHref(href string) bool {
	if href == "" || len(href) > 500 || hasASCIIControl(href) || strings.ContainsAny(href, " \\") {
		return false
	}
	if strings.HasPrefix(href, "#") {
		return len(href) > 1
	}
	if strings.HasPrefix(href, "/") {
		return !strings.HasPrefix(href, "//")
	}
	parsed, err := url.ParseRequestURI(href)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
