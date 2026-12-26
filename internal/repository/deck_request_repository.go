package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
	"github.com/mochammadbagas/lumistudio-go-service/internal/repository/sqlc"
	"github.com/mochammadbagas/lumistudio-go-service/internal/utils"
)

var ErrDeckRequestNotFound = errors.New("deck request not found")

type DeckRequestRepository interface {
	Create(ctx context.Context, req *models.DeckRequest) error
	GetByID(ctx context.Context, id string) (*models.DeckRequest, error)
	UpdateEmailStatus(ctx context.Context, id string, status string) error
	HasRecentByEmail(ctx context.Context, email string, since time.Time) (bool, error)
	ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error)
}

type sqlDeckRequestRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

func NewDeckRequestRepository(db *sql.DB) DeckRequestRepository {
	return &sqlDeckRequestRepository{
		db:      db,
		queries: sqlc.New(db),
	}
}

func (r *sqlDeckRequestRepository) Create(ctx context.Context, req *models.DeckRequest) error {
	if req.ID == "" {
		req.ID = utils.NewULID()
	}
	if req.EmailStatus == "" {
		req.EmailStatus = models.DeckRequestEmailStatusSent
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now().UTC()
	}

	return r.queries.CreateDeckRequest(ctx, sqlc.CreateDeckRequestParams{
		ID:          req.ID,
		Name:        req.Name,
		Email:       req.Email,
		Company:     req.Company,
		Timeline:    req.Timeline,
		EmailStatus: sqlc.DeckRequestsEmailStatus(req.EmailStatus),
		IpAddress:   toNullString(req.IPAddress),
		CreatedAt:   req.CreatedAt,
	})
}

func (r *sqlDeckRequestRepository) GetByID(ctx context.Context, id string) (*models.DeckRequest, error) {
	row, err := r.queries.GetDeckRequestByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrDeckRequestNotFound
		}
		return nil, err
	}

	return &models.DeckRequest{
		ID:          row.ID,
		Name:        row.Name,
		Email:       row.Email,
		Company:     row.Company,
		Timeline:    row.Timeline,
		EmailStatus: string(row.EmailStatus),
		IPAddress:   fromNullString(row.IpAddress),
		CreatedAt:   row.CreatedAt,
	}, nil
}

func (r *sqlDeckRequestRepository) UpdateEmailStatus(ctx context.Context, id string, status string) error {
	return r.queries.UpdateDeckRequestEmailStatus(ctx, sqlc.UpdateDeckRequestEmailStatusParams{
		EmailStatus: sqlc.DeckRequestsEmailStatus(status),
		ID:          id,
	})
}

func (r *sqlDeckRequestRepository) HasRecentByEmail(ctx context.Context, email string, since time.Time) (bool, error) {
	var exists int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT 1 FROM deck_requests WHERE email = ? AND created_at >= ? LIMIT 1",
		strings.TrimSpace(email),
		since.UTC(),
	).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *sqlDeckRequestRepository) ListAdmin(ctx context.Context, filter models.DeckRequestFilter) ([]models.DeckRequest, int64, error) {
	var conditions []string
	var args []any

	if s := strings.TrimSpace(filter.EmailStatus); s != "" {
		conditions = append(conditions, "email_status = ?")
		args = append(args, s)
	}

	if q := strings.TrimSpace(filter.Search); q != "" {
		like := "%" + q + "%"
		conditions = append(conditions, "(name LIKE ? OR email LIKE ? OR company LIKE ?)")
		args = append(args, like, like, like)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM deck_requests %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	listQuery := fmt.Sprintf(`
		SELECT id, name, email, company, timeline, email_status, ip_address, created_at
		FROM deck_requests
		%s
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?
	`, whereClause)

	listArgs := append(append([]any{}, args...), perPage, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.DeckRequest, 0)
	for rows.Next() {
		var item models.DeckRequest
		var ip sql.NullString
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Email,
			&item.Company,
			&item.Timeline,
			&item.EmailStatus,
			&ip,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		item.IPAddress = fromNullString(ip)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}
