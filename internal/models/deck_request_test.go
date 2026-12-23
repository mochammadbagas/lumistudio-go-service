package models_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

func TestCreateDeckRequestInput_Validate(t *testing.T) {
	t.Run("valid input normalizes whitespace and lowercases email", func(t *testing.T) {
		in := models.CreateDeckRequestInput{
			Name:     "  Budi Santoso  ",
			Email:    "  Budi@Example.COM ",
			Company:  "  PT Kreatif  ",
			Timeline: "  1 – 2 Months ",
		}

		if err := in.Validate(); err != nil {
			t.Fatalf("expected valid input, got error: %v", err)
		}
		if in.Name != "Budi Santoso" {
			t.Errorf("expected trimmed name, got %q", in.Name)
		}
		if in.Email != "budi@example.com" {
			t.Errorf("expected lowercased trimmed email, got %q", in.Email)
		}
		if in.Company != "PT Kreatif" {
			t.Errorf("expected trimmed company, got %q", in.Company)
		}
		if in.Timeline != "1 – 2 Months" {
			t.Errorf("expected trimmed timeline, got %q", in.Timeline)
		}
	})

	t.Run("missing required fields returns all errors without early return", func(t *testing.T) {
		in := models.CreateDeckRequestInput{
			Company:  strings.Repeat("a", 151),
			Timeline: strings.Repeat("b", 101),
		}

		err := in.Validate()
		if err == nil {
			t.Fatal("expected validation error")
		}
		var verrs utils.ValidationErrors
		if !errors.As(err, &verrs) {
			t.Fatalf("expected utils.ValidationErrors, got %T", err)
		}
		for _, field := range []string{"name", "email", "company", "timeline"} {
			if _, ok := verrs[field]; !ok {
				t.Errorf("expected error for field %q", field)
			}
		}
		if verrs["name"].Code != utils.ErrCodeRequired {
			t.Errorf("expected %s for name, got %q", utils.ErrCodeRequired, verrs["name"].Code)
		}
		if verrs["company"].Code != utils.ErrCodeTooLong {
			t.Errorf("expected %s for company, got %q", utils.ErrCodeTooLong, verrs["company"].Code)
		}
		if verrs["timeline"].Code != utils.ErrCodeTooLong {
			t.Errorf("expected %s for timeline, got %q", utils.ErrCodeTooLong, verrs["timeline"].Code)
		}
	})

	t.Run("invalid email rejected", func(t *testing.T) {
		in := models.CreateDeckRequestInput{
			Name:  "Budi",
			Email: "not-an-email",
		}
		err := in.Validate()
		var verrs utils.ValidationErrors
		if !errors.As(err, &verrs) {
			t.Fatalf("expected utils.ValidationErrors, got %T", err)
		}
		if verrs["email"].Code != utils.ErrCodeInvalidEmail {
			t.Errorf("expected %s code, got %q", utils.ErrCodeInvalidEmail, verrs["email"].Code)
		}
	})
}
