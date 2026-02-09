package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/moonshot/golang-crud/internal/dto"
	"github.com/moonshot/golang-crud/pkg/errors"
)

type Menu struct {
	ID          int64
	Name        string
	Description string
	Price       float64
	Category    string
	IsAvailable bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type MenuRepository interface {
	Create(ctx context.Context, menu *Menu) error
	FindByID(ctx context.Context, id int64) (*Menu, error)
	FindAll(ctx context.Context, query *dto.PaginationQuery) ([]*Menu, int64, error)
	Update(ctx context.Context, menu *Menu) error
	Delete(ctx context.Context, id int64) error
}

type menuRepository struct {
	db *pgxpool.Pool
}

func NewMenuRepository(db *pgxpool.Pool) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) Create(ctx context.Context, menu *Menu) error {
	query := `
		INSERT INTO menus (name, description, price, category, is_available, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	now := time.Now()
	menu.CreatedAt = now
	menu.UpdatedAt = now

	err := r.db.QueryRow(
		ctx,
		query,
		menu.Name,
		menu.Description,
		menu.Price,
		menu.Category,
		menu.IsAvailable,
		menu.CreatedAt,
		menu.UpdatedAt,
	).Scan(&menu.ID)

	if err != nil {
		return fmt.Errorf("failed to create menu: %w", err)
	}

	return nil
}

func (r *menuRepository) FindByID(ctx context.Context, id int64) (*Menu, error) {
	query := `
		SELECT id, name, description, price, category, is_available, created_at, updated_at
		FROM menus
		WHERE id = $1
	`

	menu := &Menu{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&menu.ID,
		&menu.Name,
		&menu.Description,
		&menu.Price,
		&menu.Category,
		&menu.IsAvailable,
		&menu.CreatedAt,
		&menu.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, errors.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find menu: %w", err)
	}

	return menu, nil
}

func (r *menuRepository) FindAll(ctx context.Context, query *dto.PaginationQuery) ([]*Menu, int64, error) {
	// Build WHERE clause
	whereClause := ""
	args := []interface{}{}
	argCount := 1

	if query.Search != "" {
		whereClause += fmt.Sprintf(" AND name ILIKE $%d", argCount)
		args = append(args, "%"+query.Search+"%")
		argCount++
	}

	if query.Category != "" {
		whereClause += fmt.Sprintf(" AND category = $%d", argCount)
		args = append(args, query.Category)
		argCount++
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM menus WHERE 1=1" + whereClause
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count menus: %w", err)
	}

	// Build main query
	mainQuery := fmt.Sprintf(`
		SELECT id, name, description, price, category, is_available, created_at, updated_at
		FROM menus
		WHERE 1=1 %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereClause, query.SortBy, query.SortDir, argCount, argCount+1)

	args = append(args, query.PageSize, query.Offset())

	rows, err := r.db.Query(ctx, mainQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query menus: %w", err)
	}
	defer rows.Close()

	menus := make([]*Menu, 0)
	for rows.Next() {
		menu := &Menu{}
		err := rows.Scan(
			&menu.ID,
			&menu.Name,
			&menu.Description,
			&menu.Price,
			&menu.Category,
			&menu.IsAvailable,
			&menu.CreatedAt,
			&menu.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan menu: %w", err)
		}
		menus = append(menus, menu)
	}

	return menus, total, nil
}

func (r *menuRepository) Update(ctx context.Context, menu *Menu) error {
	query := `
		UPDATE menus
		SET name = $1, description = $2, price = $3, category = $4, is_available = $5, updated_at = $6
		WHERE id = $7
	`

	menu.UpdatedAt = time.Now()

	result, err := r.db.Exec(
		ctx,
		query,
		menu.Name,
		menu.Description,
		menu.Price,
		menu.Category,
		menu.IsAvailable,
		menu.UpdatedAt,
		menu.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update menu: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

func (r *menuRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM menus WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete menu: %w", err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}
