package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository/sqlc"
)

var (
	ErrLandingSectionNotFound = errors.New("landing section not found")
)

type LandingSectionRepository interface {
	GetByKey(ctx context.Context, key string) (*models.LandingSectionRecord, error)
	List(ctx context.Context) ([]models.LandingSectionRecord, error)
	Upsert(ctx context.Context, record *models.LandingSectionRecord) error
}

type sqlLandingSectionRepository struct {
	queries *sqlc.Queries
}

func NewLandingSectionRepository(db *sql.DB) LandingSectionRepository {
	return &sqlLandingSectionRepository{
		queries: sqlc.New(db),
	}
}

func (r *sqlLandingSectionRepository) GetByKey(ctx context.Context, key string) (*models.LandingSectionRecord, error) {
	row, err := r.queries.GetLandingSectionByKey(ctx, key)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLandingSectionNotFound
		}
		return nil, err
	}

	var updatedBy *string
	if row.UpdatedBy.Valid {
		v := row.UpdatedBy.String
		updatedBy = &v
	}

	return &models.LandingSectionRecord{
		ID:           row.ID,
		SectionKey:   row.SectionKey,
		SectionValue: row.SectionValue,
		UpdatedBy:    updatedBy,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}

func (r *sqlLandingSectionRepository) List(ctx context.Context) ([]models.LandingSectionRecord, error) {
	rows, err := r.queries.ListLandingSections(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]models.LandingSectionRecord, len(rows))
	for i, row := range rows {
		var updatedBy *string
		if row.UpdatedBy.Valid {
			v := row.UpdatedBy.String
			updatedBy = &v
		}
		items[i] = models.LandingSectionRecord{
			ID:           row.ID,
			SectionKey:   row.SectionKey,
			SectionValue: row.SectionValue,
			UpdatedBy:    updatedBy,
			CreatedAt:    row.CreatedAt,
			UpdatedAt:    row.UpdatedAt,
		}
	}
	return items, nil
}

func (r *sqlLandingSectionRepository) Upsert(ctx context.Context, record *models.LandingSectionRecord) error {
	var updatedBy sql.NullString
	if record.UpdatedBy != nil && *record.UpdatedBy != "" {
		updatedBy = sql.NullString{String: *record.UpdatedBy, Valid: true}
	}

	return r.queries.UpsertLandingSection(ctx, sqlc.UpsertLandingSectionParams{
		ID:           record.ID,
		SectionKey:   record.SectionKey,
		SectionValue: record.SectionValue,
		UpdatedBy:    updatedBy,
		CreatedAt:    record.CreatedAt,
		UpdatedAt:    record.UpdatedAt,
	})
}
