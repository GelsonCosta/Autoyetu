package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gelsoncosta/autoyetu/internal/model"
)

var (
	ErrWorkflowNotFound = errors.New("workflow not found")
)

type WorkflowRepository interface {
	Create(ctx context.Context, workflow *model.Workflow) error
	GetByID(ctx context.Context, id string, userID int) (*model.Workflow, error)
	FindAllByUser(ctx context.Context, userID int, search string, offset, limit int) ([]model.Workflow, int, error)
	Update(ctx context.Context, workflow *model.Workflow) error
	Delete(ctx context.Context, id string, userID int) error
}

type workflowRepository struct {
	db *sql.DB
}

func NewWorkflowRepository(db *sql.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) Create(ctx context.Context, w *model.Workflow) error {
	query := `
		INSERT INTO workflows (name, user_id)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowContext(ctx, query, w.Name, w.UserID).Scan(&w.ID, &w.CreatedAt, &w.UpdatedAt)
}

func (r *workflowRepository) GetByID(ctx context.Context, id string, userID int) (*model.Workflow, error) {
	query := `
		SELECT id, name, user_id, created_at, updated_at
		FROM workflows
		WHERE id = $1 AND user_id = $2
	`
	w := &model.Workflow{}
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(&w.ID, &w.Name, &w.UserID, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrWorkflowNotFound
		}
		return nil, err
	}
	return w, nil
}

func (r *workflowRepository) FindAllByUser(ctx context.Context, userID int, search string, offset, limit int) ([]model.Workflow, int, error) {
	countQuery := `SELECT COUNT(*) FROM workflows WHERE user_id = $1 AND name ILIKE $2`
	searchParam := "%" + search + "%"
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, userID, searchParam).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT id, name, user_id, created_at, updated_at
		FROM workflows
		WHERE user_id = $1 AND name ILIKE $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.db.QueryContext(ctx, query, userID, searchParam, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	workflows := []model.Workflow{}
	for rows.Next() {
		var w model.Workflow
		if err := rows.Scan(&w.ID, &w.Name, &w.UserID, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, 0, err
		}
		workflows = append(workflows, w)
	}

	return workflows, total, rows.Err()
}

func (r *workflowRepository) Update(ctx context.Context, w *model.Workflow) error {
	query := `
		UPDATE workflows
		SET name = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND user_id = $3
		RETURNING updated_at
	`
	err := r.db.QueryRowContext(ctx, query, w.Name, w.ID, w.UserID).Scan(&w.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkflowNotFound
		}
		return err
	}
	return nil
}

func (r *workflowRepository) Delete(ctx context.Context, id string, userID int) error {
	query := `DELETE FROM workflows WHERE id = $1 AND user_id = $2`
	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrWorkflowNotFound
	}
	return nil
}
