package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository/sqlc"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

var (
	ErrProjectNotFound   = errors.New("project not found")
	ErrProjectSlugExists = errors.New("project slug is already in use")
)

type ProjectRepository interface {
	Create(ctx context.Context, project *models.Project) error
	GetByID(ctx context.Context, id string) (*models.Project, error)
	GetBySlug(ctx context.Context, slug string) (*models.Project, error)
	GetPublishedBySlug(ctx context.Context, slug string) (*models.Project, error)
	ListPublic(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error)
	ListAdmin(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error)
	Update(ctx context.Context, project *models.Project) error
	Delete(ctx context.Context, id string) error
	Reorder(ctx context.Context, ids []string) error
}

type sqlProjectRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func NewProjectRepository(db *sql.DB) ProjectRepository {
	return &sqlProjectRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *sqlProjectRepository) Create(ctx context.Context, project *models.Project) error {
	if project.ID == "" {
		project.ID = utils.NewULID()
	}
	now := time.Now().UTC()
	project.CreatedAt = now
	project.UpdatedAt = now

	deliverablesJSON, metricsJSON, err := marshalProjectJSONFields(project.Deliverables, project.Metrics)
	if err != nil {
		return err
	}

	err = r.queries.CreateProject(ctx, sqlc.CreateProjectParams{
		ID:                  project.ID,
		Slug:                project.Slug,
		Name:                project.Name,
		Tagline:             project.Tagline,
		Category:            project.Category,
		Year:                project.Year,
		Summary:             project.Summary,
		Challenge:           project.Challenge,
		Solution:            project.Solution,
		Deliverables:        deliverablesJSON,
		Metrics:             metricsJSON,
		BannerMediaID:       toNullString(project.BannerMediaID),
		MobileBannerMediaID: toNullString(project.MobileBannerMediaID),
		IsFeatured:          project.IsFeatured,
		Status:              sqlc.ProjectsStatus(project.Status),
		SortOrder:           int32(project.SortOrder),
		CreatedAt:           project.CreatedAt,
		UpdatedAt:           project.UpdatedAt,
	})
	if err != nil {
		if IsDuplicateKeyError(err) {
			return ErrProjectSlugExists
		}
		if IsForeignKeyAddError(err) {
			return ErrMediaNotFound
		}
		return err
	}
	return nil
}

func (r *sqlProjectRepository) GetByID(ctx context.Context, id string) (*models.Project, error) {
	row, err := r.queries.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	return mapSQLCProjectRow(
		row.ID, row.Slug, row.Name, row.Tagline, row.Category, row.Year,
		row.Summary, row.Challenge, row.Solution, row.Deliverables, row.Metrics,
		row.BannerMediaID, row.BannerUrl, row.MobileBannerMediaID, row.MobileBannerUrl,
		row.IsFeatured, row.Status, row.SortOrder, row.CreatedAt, row.UpdatedAt,
	)
}

func (r *sqlProjectRepository) GetBySlug(ctx context.Context, slug string) (*models.Project, error) {
	row, err := r.queries.GetProjectBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	return mapSQLCProjectRow(
		row.ID, row.Slug, row.Name, row.Tagline, row.Category, row.Year,
		row.Summary, row.Challenge, row.Solution, row.Deliverables, row.Metrics,
		row.BannerMediaID, row.BannerUrl, row.MobileBannerMediaID, row.MobileBannerUrl,
		row.IsFeatured, row.Status, row.SortOrder, row.CreatedAt, row.UpdatedAt,
	)
}

func (r *sqlProjectRepository) GetPublishedBySlug(ctx context.Context, slug string) (*models.Project, error) {
	row, err := r.queries.GetPublishedProjectBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	return mapSQLCProjectRow(
		row.ID, row.Slug, row.Name, row.Tagline, row.Category, row.Year,
		row.Summary, row.Challenge, row.Solution, row.Deliverables, row.Metrics,
		row.BannerMediaID, row.BannerUrl, row.MobileBannerMediaID, row.MobileBannerUrl,
		row.IsFeatured, row.Status, row.SortOrder, row.CreatedAt, row.UpdatedAt,
	)
}

func (r *sqlProjectRepository) ListPublic(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error) {
	return r.listWithFilter(ctx, filter, true)
}

func (r *sqlProjectRepository) ListAdmin(ctx context.Context, filter models.ProjectFilter) ([]models.Project, int64, error) {
	return r.listWithFilter(ctx, filter, false)
}

func (r *sqlProjectRepository) listWithFilter(ctx context.Context, filter models.ProjectFilter, publicOnly bool) ([]models.Project, int64, error) {
	where := []string{"p.deleted_at IS NULL"}
	args := make([]interface{}, 0, 6)

	if publicOnly {
		where = append(where, "p.status = 'published'")
	} else if status := strings.TrimSpace(filter.Status); status != "" {
		where = append(where, "p.status = ?")
		args = append(args, status)
	}

	if filter.IsFeatured != nil {
		where = append(where, "p.is_featured = ?")
		args = append(args, *filter.IsFeatured)
	}

	if category := strings.TrimSpace(filter.Category); category != "" {
		where = append(where, "p.category = ?")
		args = append(args, category)
	}

	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + search + "%"
		where = append(where, "(p.name LIKE ? OR p.tagline LIKE ? OR p.category LIKE ?)")
		args = append(args, pattern, pattern, pattern)
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM projects p %s", whereClause)
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	listQuery := fmt.Sprintf(`
		SELECT
			p.id, p.slug, p.name, p.tagline, p.category, p.year,
			p.summary, p.challenge, p.solution, p.deliverables, p.metrics,
			p.banner_media_id, bm.url AS banner_url,
			p.mobile_banner_media_id, mbm.url AS mobile_banner_url,
			p.is_featured, p.status, p.sort_order, p.created_at, p.updated_at
		FROM projects p
		LEFT JOIN media bm ON p.banner_media_id = bm.id
		LEFT JOIN media mbm ON p.mobile_banner_media_id = mbm.id
		%s
		ORDER BY p.sort_order ASC, p.created_at DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	listArgs := append(append([]interface{}{}, args...), perPage, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	projects := make([]models.Project, 0)
	for rows.Next() {
		var (
			id, slug, name, tagline, category, year string
			summary, challenge, solution            string
			deliverablesRaw, metricsRaw             json.RawMessage
			bannerMediaID, bannerURL                sql.NullString
			mobileBannerMediaID, mobileBannerURL    sql.NullString
			isFeatured                              bool
			status                                  sqlc.ProjectsStatus
			sortOrder                               int32
			createdAt, updatedAt                    time.Time
		)
		if err := rows.Scan(
			&id, &slug, &name, &tagline, &category, &year,
			&summary, &challenge, &solution, &deliverablesRaw, &metricsRaw,
			&bannerMediaID, &bannerURL, &mobileBannerMediaID, &mobileBannerURL,
			&isFeatured, &status, &sortOrder, &createdAt, &updatedAt,
		); err != nil {
			return nil, 0, err
		}
		p, err := mapSQLCProjectRow(
			id, slug, name, tagline, category, year,
			summary, challenge, solution, deliverablesRaw, metricsRaw,
			bannerMediaID, bannerURL, mobileBannerMediaID, mobileBannerURL,
			isFeatured, status, sortOrder, createdAt, updatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		projects = append(projects, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

func (r *sqlProjectRepository) Update(ctx context.Context, project *models.Project) error {
	project.UpdatedAt = time.Now().UTC()

	deliverablesJSON, metricsJSON, err := marshalProjectJSONFields(project.Deliverables, project.Metrics)
	if err != nil {
		return err
	}

	err = r.queries.UpdateProject(ctx, sqlc.UpdateProjectParams{
		Slug:                project.Slug,
		Name:                project.Name,
		Tagline:             project.Tagline,
		Category:            project.Category,
		Year:                project.Year,
		Summary:             project.Summary,
		Challenge:           project.Challenge,
		Solution:            project.Solution,
		Deliverables:        deliverablesJSON,
		Metrics:             metricsJSON,
		BannerMediaID:       toNullString(project.BannerMediaID),
		MobileBannerMediaID: toNullString(project.MobileBannerMediaID),
		IsFeatured:          project.IsFeatured,
		Status:              sqlc.ProjectsStatus(project.Status),
		SortOrder:           int32(project.SortOrder),
		UpdatedAt:           project.UpdatedAt,
		ID:                  project.ID,
	})
	if err != nil {
		if IsDuplicateKeyError(err) {
			return ErrProjectSlugExists
		}
		if IsForeignKeyAddError(err) {
			return ErrMediaNotFound
		}
		return err
	}
	return nil
}

func (r *sqlProjectRepository) Delete(ctx context.Context, id string) error {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	baseSlug := existing.Slug
	if len(baseSlug) > 115 {
		baseSlug = baseSlug[:115]
	}
	deletedSlug := fmt.Sprintf("%s-deleted-%s", baseSlug, strings.ToLower(utils.NewULID()))

	return r.queries.SoftDeleteProject(ctx, sqlc.SoftDeleteProjectParams{
		ID:        id,
		DeletedAt: sql.NullTime{Time: now, Valid: true},
		UpdatedAt: now,
		Slug:      deletedSlug,
	})
}

func (r *sqlProjectRepository) Reorder(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	placeholders := strings.Repeat("?,", len(ids))
	placeholders = placeholders[:len(placeholders)-1]
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	checkQuery := fmt.Sprintf("SELECT id FROM projects WHERE deleted_at IS NULL AND id IN (%s) FOR UPDATE", placeholders)
	rows, err := tx.QueryContext(ctx, checkQuery, args...)
	if err != nil {
		return err
	}
	found := make(map[string]struct{}, len(ids))
	for rows.Next() {
		var existingID string
		if err := rows.Scan(&existingID); err != nil {
			rows.Close()
			return err
		}
		found[existingID] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if len(found) != len(ids) {
		return ErrProjectNotFound
	}

	qtx := r.queries.WithTx(tx)
	now := time.Now().UTC()
	for i, id := range ids {
		if err := qtx.UpdateProjectSortOrder(ctx, sqlc.UpdateProjectSortOrderParams{
			SortOrder: int32(i + 1),
			UpdatedAt: now,
			ID:        id,
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func marshalProjectJSONFields(deliverables []string, metrics []models.ProjectMetric) (json.RawMessage, json.RawMessage, error) {
	if deliverables == nil {
		deliverables = []string{}
	}
	if metrics == nil {
		metrics = []models.ProjectMetric{}
	}
	dRaw, err := json.Marshal(deliverables)
	if err != nil {
		return nil, nil, err
	}
	mRaw, err := json.Marshal(metrics)
	if err != nil {
		return nil, nil, err
	}
	return dRaw, mRaw, nil
}

func toNullString(ptr *string) sql.NullString {
	if ptr == nil || *ptr == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *ptr, Valid: true}
}

func fromNullString(ns sql.NullString) *string {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	v := ns.String
	return &v
}

func mapSQLCProjectRow(
	id, slug, name, tagline, category, year string,
	summary, challenge, solution string,
	deliverablesRaw, metricsRaw json.RawMessage,
	bannerMediaID, bannerURL, mobileBannerMediaID, mobileBannerURL sql.NullString,
	isFeatured bool,
	status sqlc.ProjectsStatus,
	sortOrder int32,
	createdAt, updatedAt time.Time,
) (*models.Project, error) {
	deliverables := make([]string, 0)
	if len(deliverablesRaw) > 0 {
		if err := json.Unmarshal(deliverablesRaw, &deliverables); err != nil {
			return nil, err
		}
	}

	metrics := make([]models.ProjectMetric, 0)
	if len(metricsRaw) > 0 {
		if err := json.Unmarshal(metricsRaw, &metrics); err != nil {
			return nil, err
		}
	}

	return &models.Project{
		ID:                  id,
		Slug:                slug,
		Name:                name,
		Tagline:             tagline,
		Category:            category,
		Year:                year,
		Summary:             summary,
		Challenge:           challenge,
		Solution:            solution,
		Deliverables:        deliverables,
		Metrics:             metrics,
		BannerMediaID:       fromNullString(bannerMediaID),
		BannerURL:           fromNullString(bannerURL),
		MobileBannerMediaID: fromNullString(mobileBannerMediaID),
		MobileBannerURL:     fromNullString(mobileBannerURL),
		IsFeatured:          isFeatured,
		Status:              string(status),
		SortOrder:           int(sortOrder),
		CreatedAt:           createdAt,
		UpdatedAt:           updatedAt,
	}, nil
}
