package models

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

const (
	DeckRequestEmailStatusSent   = "sent"
	DeckRequestEmailStatusFailed = "failed"
)

// DeckRequest represents a lead submission from the "Request Full Deck" form.
type DeckRequest struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Company     string    `json:"company"`
	Timeline    string    `json:"timeline"`
	EmailStatus string    `json:"email_status"`
	IPAddress   *string   `json:"ip_address"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateDeckRequestInput is the payload for POST /api/v1/deck-requests.
type CreateDeckRequestInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Company  string `json:"company"`
	Timeline string `json:"timeline"`
}

// DeckRequestFilter holds query parameters for GET /api/v1/admin/deck-requests.
type DeckRequestFilter struct {
	Page        int
	PerPage     int
	Search      string
	EmailStatus string
}

// IsValidDeckRequestEmailStatus checks whether a status string is a valid email delivery status.
func IsValidDeckRequestEmailStatus(status string) bool {
	return status == DeckRequestEmailStatusSent || status == DeckRequestEmailStatusFailed
}

// Validate normalizes and validates all fields of CreateDeckRequestInput without early return.
func (in *CreateDeckRequestInput) Validate() error {
	errs := make(utils.ValidationErrors)

	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Company = strings.TrimSpace(in.Company)
	in.Timeline = strings.TrimSpace(in.Timeline)

	if in.Name == "" {
		errs.Add("name", utils.ErrCodeRequired, "name is required")
	} else if utf8.RuneCountInString(in.Name) > 120 {
		errs.Add("name", utils.ErrCodeTooLong, "name must not exceed 120 characters")
	}

	if in.Email == "" {
		errs.Add("email", utils.ErrCodeRequired, "email is required")
	} else if utf8.RuneCountInString(in.Email) > 255 {
		errs.Add("email", utils.ErrCodeTooLong, "email must not exceed 255 characters")
	} else {
		addr, err := mail.ParseAddress(in.Email)
		if err != nil || strings.ToLower(addr.Address) != in.Email {
			errs.Add("email", utils.ErrCodeInvalidEmail, "must be a valid email address")
		}
	}

	if utf8.RuneCountInString(in.Company) > 150 {
		errs.Add("company", utils.ErrCodeTooLong, "company must not exceed 150 characters")
	}

	if utf8.RuneCountInString(in.Timeline) > 100 {
		errs.Add("timeline", utils.ErrCodeTooLong, "timeline must not exceed 100 characters")
	}

	if errs.HasErrors() {
		return errs
	}
	return nil
}
