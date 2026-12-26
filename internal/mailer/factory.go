package mailer

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
)

// New initializes the appropriate Mailer adapter based on configuration.
// In non-production environments, missing Resend credentials fall back to LogMailer.
func New(cfg *config.Config) Mailer {
	m, err := NewWithError(cfg)
	if err != nil {
		slog.Warn("Mailer initialization warning, falling back to LogMailer", slog.Any("error", err))
		return NewLogMailer()
	}
	return m
}

// NewWithError initializes the Mailer adapter and returns an error in production
// when an external driver is configured with missing credentials.
func NewWithError(cfg *config.Config) (Mailer, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.MailerDriver))
	isProd := strings.EqualFold(strings.TrimSpace(cfg.AppEnv), "production")

	if driver == "resend" {
		if strings.TrimSpace(cfg.ResendAPIKey) == "" {
			if isProd {
				return nil, fmt.Errorf("MAILER_DRIVER is set to 'resend' in production but RESEND_API_KEY is empty")
			}
			slog.Warn("Peringatan: MAILER_DRIVER disetel 'resend' tetapi RESEND_API_KEY kosong. Fallback otomatis ke LogMailer.")
			return NewLogMailer(), nil
		}
		slog.Info("Menginisialisasi ResendMailer (Mode Production)", slog.String("from", cfg.MailFrom))
		return NewResendMailer(cfg.ResendAPIKey, cfg.MailFrom), nil
	}

	slog.Info("Menginisialisasi LogMailer (Mode Development / Outbox Terminal)")
	return NewLogMailer(), nil
}
