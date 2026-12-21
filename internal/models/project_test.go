package models_test

import (
	"strings"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

func validProjectInput() models.ProjectInput {
	mediaID := utils.NewULID()
	return models.ProjectInput{
		Name:                "Legacy Funded Markets",
		Tagline:             "Bold fintech visual direction",
		Category:            "Social Media Design",
		Year:                "2026",
		Summary:             "Project summary",
		Challenge:           "Project challenge",
		Solution:            "Project solution",
		Deliverables:        []string{"Art Direction", "Feed System"},
		Metrics:             []models.ProjectMetric{{Label: "Engagement", Value: "+148%"}},
		BannerMediaID:       &mediaID,
		MobileBannerMediaID: &mediaID,
		IsFeatured:          true,
		Status:              models.ProjectStatusPublished,
		SortOrder:           1,
	}
}

func TestProjectInput_Validate_SuccessAndDefaults(t *testing.T) {
	in := validProjectInput()
	in.Status = ""
	in.Deliverables = nil
	in.Metrics = nil
	empty := "   "
	in.BannerMediaID = &empty

	if err := in.Validate(); err != nil {
		t.Fatalf("expected valid input, got error: %v", err)
	}
	if in.Status != models.ProjectStatusDraft {
		t.Errorf("expected default status %q, got %q", models.ProjectStatusDraft, in.Status)
	}
	if in.BannerMediaID != nil {
		t.Errorf("expected blank BannerMediaID to normalize to nil, got %v", *in.BannerMediaID)
	}
	if in.Deliverables == nil || in.Metrics == nil {
		t.Error("expected nil Deliverables/Metrics to normalize to empty slices")
	}
}

func TestProjectInput_Validate_Errors(t *testing.T) {
	in := models.ProjectInput{
		Slug:         "Invalid Slug!",
		Status:       "unknown",
		SortOrder:    -1,
		Deliverables: []string{""},
		Metrics:      []models.ProjectMetric{{Label: "", Value: ""}},
	}
	badID := "not-a-ulid"
	in.BannerMediaID = &badID
	in.MobileBannerMediaID = &badID

	err := in.Validate()
	if err == nil {
		t.Fatal("expected validation errors, got nil")
	}
	msg := err.Error()
	for _, expected := range []string{"name", "slug", "tagline", "category", "year", "summary", "challenge", "solution", "bannerMediaId", "mobileBannerMediaId", "status", "sortOrder"} {
		if !strings.Contains(msg, expected) {
			t.Errorf("expected validation error for %q in %q", expected, msg)
		}
	}
}

func TestReorderProjectsInput_Validate(t *testing.T) {
	id1 := utils.NewULID()
	id2 := utils.NewULID()

	valid := models.ReorderProjectsInput{IDs: []string{id1, id2}}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid reorder input, got: %v", err)
	}

	empty := models.ReorderProjectsInput{}
	if err := empty.Validate(); err == nil {
		t.Fatal("expected error for empty ids")
	}

	dup := models.ReorderProjectsInput{IDs: []string{id1, id1}}
	if err := dup.Validate(); err == nil {
		t.Fatal("expected error for duplicate ids")
	}

	invalidID := models.ReorderProjectsInput{IDs: []string{id1, "bad-id"}}
	if err := invalidID.Validate(); err == nil {
		t.Fatal("expected error for invalid ULID")
	}
}

func TestDefaultProjectsSeed(t *testing.T) {
	seeds := models.DefaultProjectsSeed()
	if len(seeds) != 3 {
		t.Fatalf("expected 3 seeded projects, got %d", len(seeds))
	}
	for _, p := range seeds {
		if !p.IsFeatured || p.Status != models.ProjectStatusPublished {
			t.Errorf("expected seeded project %q to be featured and published", p.Slug)
		}
	}
}
