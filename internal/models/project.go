package models

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

const (
	ProjectStatusDraft     = "draft"
	ProjectStatusPublished = "published"
	ProjectStatusArchived  = "archived"
)

// IsValidProjectStatus reports whether status is one of the allowed project statuses.
func IsValidProjectStatus(status string) bool {
	switch status {
	case ProjectStatusDraft, ProjectStatusPublished, ProjectStatusArchived:
		return true
	default:
		return false
	}
}

// ProjectMetric represents a key-value outcome metric on a portfolio project.
type ProjectMetric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Project represents a portfolio/case-study entity in the database and API responses.
type Project struct {
	ID                  string          `json:"id"`
	Slug                string          `json:"slug"`
	Name                string          `json:"name"`
	Tagline             string          `json:"tagline"`
	Category            string          `json:"category"`
	Year                string          `json:"year"`
	Summary             string          `json:"summary"`
	Challenge           string          `json:"challenge"`
	Solution            string          `json:"solution"`
	Deliverables        []string        `json:"deliverables"`
	Metrics             []ProjectMetric `json:"metrics"`
	BannerMediaID       *string         `json:"bannerMediaId,omitempty"`
	BannerURL           *string         `json:"bannerUrl,omitempty"`
	MobileBannerMediaID *string         `json:"mobileBannerMediaId,omitempty"`
	MobileBannerURL     *string         `json:"mobileBannerUrl,omitempty"`
	IsFeatured          bool            `json:"isFeatured"`
	Status              string          `json:"status"`
	SortOrder           int             `json:"sortOrder"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

// PublicProjectListItem is the summary shape returned by GET /api/v1/projects.
type PublicProjectListItem struct {
	ID              string  `json:"id"`
	Slug            string  `json:"slug"`
	Name            string  `json:"name"`
	Tagline         string  `json:"tagline"`
	Category        string  `json:"category"`
	Year            string  `json:"year"`
	BannerURL       *string `json:"bannerUrl,omitempty"`
	MobileBannerURL *string `json:"mobileBannerUrl,omitempty"`
	IsFeatured      bool    `json:"isFeatured"`
}

// ToPublicListItem converts a Project into a PublicProjectListItem.
func (p *Project) ToPublicListItem() PublicProjectListItem {
	return PublicProjectListItem{
		ID:              p.ID,
		Slug:            p.Slug,
		Name:            p.Name,
		Tagline:         p.Tagline,
		Category:        p.Category,
		Year:            p.Year,
		BannerURL:       p.BannerURL,
		MobileBannerURL: p.MobileBannerURL,
		IsFeatured:      p.IsFeatured,
	}
}

// ProjectFilter encapsulates pagination and filter parameters for listing projects.
type ProjectFilter struct {
	Page       int
	PerPage    int
	Search     string
	Category   string
	Status     string
	IsFeatured *bool
}

// ProjectInput holds shared fields for creating and updating a project.
type ProjectInput struct {
	Slug                string          `json:"slug"`
	Name                string          `json:"name"`
	Tagline             string          `json:"tagline"`
	Category            string          `json:"category"`
	Year                string          `json:"year"`
	Summary             string          `json:"summary"`
	Challenge           string          `json:"challenge"`
	Solution            string          `json:"solution"`
	Deliverables        []string        `json:"deliverables"`
	Metrics             []ProjectMetric `json:"metrics"`
	BannerMediaID       *string         `json:"bannerMediaId"`
	MobileBannerMediaID *string         `json:"mobileBannerMediaId"`
	IsFeatured          bool            `json:"isFeatured"`
	Status              string          `json:"status"`
	SortOrder           int             `json:"sortOrder"`
}

// CreateProjectInput represents the request payload for POST /api/v1/admin/projects.
type CreateProjectInput = ProjectInput

// UpdateProjectInput represents the request payload for PUT /api/v1/admin/projects/{id}.
type UpdateProjectInput = ProjectInput

// Validate normalizes and validates ProjectInput fields.
func (in *ProjectInput) Validate() error {
	errs := make(utils.ValidationErrors)

	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		errs.Add("name", utils.ErrCodeRequired, "project name is required")
	} else if utf8.RuneCountInString(in.Name) > 180 {
		errs.Add("name", utils.ErrCodeTooLong, "project name must be at most 180 characters")
	}

	in.Slug = strings.TrimSpace(in.Slug)
	if in.Slug != "" {
		if utf8.RuneCountInString(in.Slug) > 150 {
			errs.Add("slug", utils.ErrCodeTooLong, "project slug must be at most 150 characters")
		} else if !utils.IsValidSlug(in.Slug) {
			errs.Add("slug", utils.ErrCodeInvalidFormat, "slug must contain only lowercase letters, numbers, and hyphens")
		}
	}

	in.Tagline = strings.TrimSpace(in.Tagline)
	if in.Tagline == "" {
		errs.Add("tagline", utils.ErrCodeRequired, "project tagline is required")
	} else if utf8.RuneCountInString(in.Tagline) > 300 {
		errs.Add("tagline", utils.ErrCodeTooLong, "project tagline must be at most 300 characters")
	}

	in.Category = strings.TrimSpace(in.Category)
	if in.Category == "" {
		errs.Add("category", utils.ErrCodeRequired, "project category is required")
	} else if utf8.RuneCountInString(in.Category) > 150 {
		errs.Add("category", utils.ErrCodeTooLong, "project category must be at most 150 characters")
	}

	in.Year = strings.TrimSpace(in.Year)
	if in.Year == "" {
		errs.Add("year", utils.ErrCodeRequired, "project year is required")
	} else if utf8.RuneCountInString(in.Year) > 10 {
		errs.Add("year", utils.ErrCodeTooLong, "project year must be at most 10 characters")
	}

	in.Summary = strings.TrimSpace(in.Summary)
	if in.Summary == "" {
		errs.Add("summary", utils.ErrCodeRequired, "project summary is required")
	}

	in.Challenge = strings.TrimSpace(in.Challenge)
	if in.Challenge == "" {
		errs.Add("challenge", utils.ErrCodeRequired, "project challenge is required")
	}

	in.Solution = strings.TrimSpace(in.Solution)
	if in.Solution == "" {
		errs.Add("solution", utils.ErrCodeRequired, "project solution is required")
	}

	if in.Deliverables == nil {
		in.Deliverables = []string{}
	}
	for i, d := range in.Deliverables {
		trimmed := strings.TrimSpace(d)
		if trimmed == "" {
			errs.Add(fmt.Sprintf("deliverables[%d]", i), utils.ErrCodeRequired, "deliverable item cannot be empty")
		}
		in.Deliverables[i] = trimmed
	}

	if in.Metrics == nil {
		in.Metrics = []ProjectMetric{}
	}
	for i, m := range in.Metrics {
		in.Metrics[i].Label = strings.TrimSpace(m.Label)
		in.Metrics[i].Value = strings.TrimSpace(m.Value)
		if in.Metrics[i].Label == "" {
			errs.Add(fmt.Sprintf("metrics[%d].label", i), utils.ErrCodeRequired, "metric label is required")
		}
		if in.Metrics[i].Value == "" {
			errs.Add(fmt.Sprintf("metrics[%d].value", i), utils.ErrCodeRequired, "metric value is required")
		}
	}

	validateOptionalMediaID := func(field string, ptr *string) *string {
		if ptr == nil {
			return nil
		}
		trimmed := strings.TrimSpace(*ptr)
		if trimmed == "" {
			return nil
		}
		if !utils.IsValidULID(trimmed) {
			errs.Add(field, utils.ErrCodeInvalidID, fmt.Sprintf("%s must be a valid 26-character ULID", field))
			return ptr
		}
		return &trimmed
	}
	in.BannerMediaID = validateOptionalMediaID("bannerMediaId", in.BannerMediaID)
	in.MobileBannerMediaID = validateOptionalMediaID("mobileBannerMediaId", in.MobileBannerMediaID)

	in.Status = strings.TrimSpace(in.Status)
	if in.Status == "" {
		in.Status = ProjectStatusDraft
	} else if !IsValidProjectStatus(in.Status) {
		errs.Add("status", utils.ErrCodeInvalidStatus, "status must be one of: draft, published, archived")
	}

	if in.SortOrder < 0 {
		errs.Add("sortOrder", utils.ErrCodeInvalidValue, "sortOrder must be greater than or equal to 0")
	}

	if errs.HasErrors() {
		return errs
	}
	return nil
}

// ReorderProjectsInput represents the payload for PUT /api/v1/admin/projects/reorder.
type ReorderProjectsInput struct {
	IDs []string `json:"ids"`
}

// Validate checks that ids is non-empty, contains valid ULIDs, and has no duplicates.
func (in *ReorderProjectsInput) Validate() error {
	errs := make(utils.ValidationErrors)
	if len(in.IDs) == 0 {
		errs.Add("ids", utils.ErrCodeRequired, "ids list is required")
		if errs.HasErrors() {
			return errs
		}
		return nil
	}

	seen := make(map[string]struct{}, len(in.IDs))
	for i, raw := range in.IDs {
		id := strings.TrimSpace(raw)
		in.IDs[i] = id
		if !utils.IsValidULID(id) {
			errs.Add(fmt.Sprintf("ids[%d]", i), utils.ErrCodeInvalidID, "each id must be a valid 26-character ULID")
			continue
		}
		if _, exists := seen[id]; exists {
			errs.Add(fmt.Sprintf("ids[%d]", i), utils.ErrCodeInvalidValue, "duplicate project id in reorder list")
			continue
		}
		seen[id] = struct{}{}
	}
	if errs.HasErrors() {
		return errs
	}
	return nil
}

// DefaultProjectsSeed returns the 3 initial featured portfolio projects for database seeding.
func DefaultProjectsSeed() []Project {
	return []Project{
		{
			Slug:      "legacy-funded-markets",
			Name:      "LEGACY FUNDED MARKETS",
			Tagline:   "Bold fintech visual direction & social media ecosystem for a global prop trading brand.",
			Category:  "Social Media Design / Fintech & Prop Trading",
			Year:      "2026",
			Summary:   "Legacy Funded Markets is a modern proprietary trading firm empowering forex, gold, and indices traders worldwide. We crafted a sharp, high-contrast dark emerald and gold visual identity tailored for active trading communities.",
			Challenge: "The prop-trading and fintech space is saturated with generic templates that struggle to build credibility. Legacy Funded Markets needed authoritative, high-impact visuals that stood out instantly in traders’ feeds.",
			Solution:  "We developed a bold visual system combining deep emerald lighting, metallic gold accents, clear payout & challenge breakdowns, and cinematic trader spotlights across Instagram feeds and ad creatives.",
			Deliverables: []string{
				"Social Media Art Direction",
				"Instagram Feed System",
				"Promotional Key Visuals",
				"Ad Creatives",
				"Trader Spotlight Templates",
			},
			Metrics: []ProjectMetric{
				{Label: "Engagement Lift", Value: "+148%"},
				{Label: "Assets Delivered", Value: "120+"},
				{Label: "Ad CTR Boost", Value: "2.6x"},
			},
			IsFeatured: true,
			Status:     ProjectStatusPublished,
			SortOrder:  1,
		},
		{
			Slug:      "luxury-rerent",
			Name:      "LUXURY RERENT",
			Tagline:   "Editorial high-fashion social direction for a curated designer bag rental platform.",
			Category:  "Social Media Management / Luxury Fashion",
			Year:      "2026",
			Summary:   "Luxury reRent makes iconic designer handbags and luxury accessories accessible through curated rentals. We elevated their Instagram presence into an airy, magazine-grade luxury showcase.",
			Challenge: "Renting high-value designer items requires instant brand trust and unmistakable aesthetic polish—ordinary catalog layouts failed to convey authenticity and luxury aspiration.",
			Solution:  "We re-architected the feed with crisp minimalist framing, editorial typography overlays, styling lookbooks, and clear rental-flow highlights that make browsing effortless.",
			Deliverables: []string{
				"Editorial Feed Curation",
				"Luxury Typography System",
				"Product Lookbook Layouts",
				"Story & Reels Direction",
			},
			Metrics: []ProjectMetric{
				{Label: "Rental Inquiries", Value: "+92%"},
				{Label: "Profile Visits", Value: "+175%"},
				{Label: "Repeat Renters", Value: "54%"},
			},
			IsFeatured: true,
			Status:     ProjectStatusPublished,
			SortOrder:  2,
		},
		{
			Slug:      "hippo-standard-indonesia",
			Name:      "HIPPO STANDARD INDONESIA",
			Tagline:   "Fresh botanical brand storytelling & social content for modern Indonesian families.",
			Category:  "Brand Content & Campaign / Consumer Goods",
			Year:      "2026",
			Summary:   "Hippo Standard Indonesia brings trusted, gentle personal and household care products to families across Indonesia. We designed a bright, approachable visual language that highlights product purity and everyday joy.",
			Challenge: "Connecting with young parents and modern households required moving away from dated FMCG graphics toward warm, trustworthy, and shareable digital content.",
			Solution:  "We crafted clean botanical-inspired product grids, crisp benefit callouts, lifestyle photography treatments, and educational carousels optimized for Instagram and marketplace discovery.",
			Deliverables: []string{
				"Social Media Visual Identity",
				"Product Campaign Graphics",
				"Educational Carousels",
				"Marketplace Banner Kit",
			},
			Metrics: []ProjectMetric{
				{Label: "Organic Reach", Value: "+210%"},
				{Label: "Save & Share Rate", Value: "3.4x"},
				{Label: "Campaign Recall", Value: "89%"},
			},
			IsFeatured: true,
			Status:     ProjectStatusPublished,
			SortOrder:  3,
		},
	}
}
