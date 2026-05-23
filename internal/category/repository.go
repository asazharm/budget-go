package category

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrorCategoryNotFound = errors.New("category not found")

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindAll(ctx context.Context) ([]Category, error) {
	rows, err := r.db.Query(ctx, `
	    SELECT id, name, type, created_at
		FROM categories
		ORDER BY id ASC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []Category{}

	for rows.Next() {
		var category Category
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.Type,
			&category.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

func (r *Repository) FindByID(ctx context.Context, id int) (Category, error) {
	var category Category

	err := r.db.QueryRow(ctx, `
        SELECT id, name, type, created_at
        FROM categories
        WHERE id = $1
        `, id).Scan(
		&category.ID,
		&category.Name,
		&category.Type,
		&category.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Category{}, ErrorCategoryNotFound
		}

		return Category{}, err
	}
	return category, nil
}

func (r *Repository) Create(ctx context.Context, category Category) (Category, error) {
	err := r.db.QueryRow(ctx, `

		INSERT INTO categories (name, type)
		VALUES ($1, $2)
		RETURNING id, name, type, created_at
	`, category.Name, category.Type).Scan(
		&category.ID,
		&category.Name,
		&category.Type,
		&category.CreatedAt,
	)
	if err != nil {
		return Category{}, err
	}
	return category, nil
}

func (r *Repository) Update(ctx context.Context, id int, category Category) (Category, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE categories
		SET name = $1, type = $2
		WHERE id = $3
		RETURNING id, name, type, created_at
	`, category.Name, category.Type, id).Scan(
		&category.ID,
		&category.Name,
		&category.Type,
		&category.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Category{}, ErrorCategoryNotFound
		}
		return Category{}, err
	}
	return category, nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	commandTag, err := r.db.Exec(ctx, `
		DELETE FROM categories
		WHERE id = $1
	`, id)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return ErrorCategoryNotFound
	}
	return nil
}
