package database

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

var validDBNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// Init initializes the MySQL database connection, pool, migrations, and seed data.
func Init(cfg *config.Config, fresh bool) (*sql.DB, error) {
	// Safeguard: Prevent accidental database reset in production
	if fresh && cfg != nil && cfg.AppEnv == "production" {
		return nil, errors.New("cannot run migrations with -fresh flag in production environment to prevent data loss")
	}

	// Auto-create database if not exists (similar to Laravel artisan behavior)
	if err := ensureDatabaseExists(cfg); err != nil {
		slog.Warn("Notice: Automatic database creation check bypassed or failed", slog.String("database", cfg.DBName), slog.String("error", err.Error()))
	}

	// Run migrations on a dedicated connection with multiStatements=true, then close it
	migrationDSN := buildDSN(cfg, true)
	migDB, err := sql.Open("mysql", migrationDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open migration database connection: %w", err)
	}
	if err := migDB.Ping(); err != nil {
		_ = migDB.Close()
		return nil, fmt.Errorf("failed to ping MySQL server for migrations: %w", err)
	}
	if err := RunMigrations(migDB, cfg.DBName, fresh); err != nil {
		_ = migDB.Close()
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}
	if err := migDB.Close(); err != nil {
		slog.Warn("Failed to close dedicated migration database connection", slog.Any("error", err))
	}

	// Main runtime connection pool keeps multiStatements=false for defense-in-depth
	dsn := buildDSN(cfg, false)

	slog.Info("Connecting to MySQL database...", slog.String("host", cfg.DBHost), slog.String("port", cfg.DBPort), slog.String("database", cfg.DBName))
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Connection Pool configuration
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.DBConnMaxIdleTime)

	// Verify connection
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to ping MySQL server: %w", err)
	}

	// Seed initial data if empty
	if err := Seed(db, cfg); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to run database seeder: %w", err)
	}

	return db, nil
}

func buildDSN(cfg *config.Config, multiStatements bool) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&collation=utf8mb4_0900_ai_ci&parseTime=true&loc=UTC&time_zone='%%2B00:00'&multiStatements=%t",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, multiStatements,
	)
}

// ensureDatabaseExists connects to the MySQL instance without a database selected
// and creates the target database if it does not already exist (matching Laravel artisan behavior).
func ensureDatabaseExists(cfg *config.Config) error {
	if cfg == nil || cfg.DBName == "" {
		return nil
	}

	if !validDBNamePattern.MatchString(cfg.DBName) {
		return fmt.Errorf("invalid database name '%s': only alphanumeric and underscore characters are allowed", cfg.DBName)
	}

	serverDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&loc=UTC",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort,
	)

	serverDB, err := sql.Open("mysql", serverDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL server: %w", err)
	}
	defer serverDB.Close()

	if err := serverDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping MySQL server root connection: %w", err)
	}

	query := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;", cfg.DBName)
	if _, err := serverDB.Exec(query); err != nil {
		return fmt.Errorf("failed to create database '%s': %w", cfg.DBName, err)
	}

	slog.Info("Database schema verified/created successfully", slog.String("database", cfg.DBName))
	return nil
}
