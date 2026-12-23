package models

// PublicLandingDeckSection is the public-safe representation of deck_section.
// DeckFileUrl is intentionally omitted so the private PDF URL is only sent via email after form submission.
type PublicLandingDeckSection struct {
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
}

// ToPublicDeckSection strips private fields (deckFileUrl) from DeckSection for public responses.
func (s DeckSection) ToPublicDeckSection() PublicLandingDeckSection {
	highlights := s.Highlights
	if highlights == nil {
		highlights = []string{}
	}
	timelineOptions := s.TimelineOptions
	if timelineOptions == nil {
		timelineOptions = []string{}
	}
	return PublicLandingDeckSection{
		Eyebrow:             s.Eyebrow,
		TitlePrefix:         s.TitlePrefix,
		TitleHighlight:      s.TitleHighlight,
		TitleSuffix:         s.TitleSuffix,
		Description:         s.Description,
		Highlights:          highlights,
		FormatLabel:         s.FormatLabel,
		UpdatedLabel:        s.UpdatedLabel,
		FormEyebrow:         s.FormEyebrow,
		FormTitle:           s.FormTitle,
		FormDescription:     s.FormDescription,
		SubmitLabel:         s.SubmitLabel,
		TimelineOptions:     timelineOptions,
		ConfirmationEyebrow: s.ConfirmationEyebrow,
		ConfirmationTitle:   s.ConfirmationTitle,
		SpamNoticeTitle:     s.SpamNoticeTitle,
		SpamNoticeBody:      s.SpamNoticeBody,
		CloseLabel:          s.CloseLabel,
	}
}

// PublicLandingCTASection combines cta_section copywriting with email from settings.social_links.
type PublicLandingCTASection struct {
	Eyebrow           string `json:"eyebrow"`
	HeadlinePrefix    string `json:"headlinePrefix"`
	HeadlineHighlight string `json:"headlineHighlight"`
	HeadlineSuffix    string `json:"headlineSuffix"`
	Description       string `json:"description"`
	PrimaryCtaLabel   string `json:"primaryCtaLabel"`
	Email             string `json:"email"`
}

// PublicLandingFooterSection combines footer_section columns with summary & copyright from settings.site_profile.
type PublicLandingFooterSection struct {
	Summary   string         `json:"summary"`
	Copyright string         `json:"copyright"`
	Columns   []FooterColumn `json:"columns"`
}

// PublicLandingResponse is the unified 12-root-key payload returned by GET /api/v1/landing.
type PublicLandingResponse struct {
	Hero             HeroSection                `json:"hero"`
	About            AboutSection               `json:"about"`
	FounderProfile   FounderProfileSection      `json:"founderProfile"`
	ServicesSection  ServicesSection            `json:"servicesSection"`
	NumbersSection   NumbersSection             `json:"numbersSection"`
	WorkflowSection  WorkflowSection            `json:"workflowSection"`
	ProjectsSection  ProjectsSectionHeader      `json:"projectsSection"`
	FeaturedProjects []Project                  `json:"featuredProjects"`
	DeckSection      PublicLandingDeckSection   `json:"deckSection"`
	ClientsSection   ClientsSection             `json:"clientsSection"`
	CTASection       PublicLandingCTASection    `json:"ctaSection"`
	FooterSection    PublicLandingFooterSection `json:"footerSection"`
}
