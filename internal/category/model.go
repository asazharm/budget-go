package category

import "time"

type CategoryType string

const (
	Income  CategoryType = "income"
	Expense CategoryType = "expense"
)

type Category struct {
	ID        int          `json:"id"`
	Name      string       `json:"name"`
	Type      CategoryType `json:"type"`
	CreatedAt time.Time    `json:"createdAt"`
}

type CreateCategoryRequest struct {
	Name string       `json:"name"`
	Type CategoryType `json:"type"`
}

type UpdateCategoryRequest struct {
	Name *string       `json:"name"`
	Type *CategoryType `json:"type"`
}
