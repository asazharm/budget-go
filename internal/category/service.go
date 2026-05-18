package category

import (
	"context"
	"errors"
)

var (
	ErrorNameRequired = errors.New("name is required")
	ErrorInvalidType  = errors.New("invalid category type")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetCategories(ctx context.Context) ([]Category, error) {
	return s.repo.FindAll(ctx)
}

func (s *Service) GetCategoryByID(ctx context.Context, id int) (Category, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) CreateCategory(ctx context.Context, req CreateCategoryRequest) (Category, error) {
	if req.Name == "" {
		return Category{}, ErrorNameRequired
	}

	if req.Type != Income && req.Type != Expense {
		return Category{}, ErrorInvalidType
	}

	category := Category{
		Name: req.Name,
		Type: req.Type,
	}

	return s.repo.Create(ctx, category)
}

// func (s *Service) UpdateCategory(id int, req UpdateCategoryRequest) (Category, error) {
// 	ctg, err := s.repo.FindByID(id) //check if needed
// 	if err != nil {
// 		return Category{}, ErrorCategoryNotFound
// 	}

// 	if req.Name != nil {
// 		if *req.Name == "" {
// 			return Category{}, ErrorNameRequired
// 		}

// 		ctg.Name = *req.Name
// 	}

// 	if req.Type != nil {
// 		if *req.Type != Income && *req.Type != Expense {
// 			return Category{}, ErrorInvalidType
// 		}

// 		ctg.Type = *req.Type
// 	}

// 	return s.repo.Update(id, ctg)
// }

// func (s *Service) DeleteCategory(id int) error {
// 	return s.repo.Delete(id)
// }
