package transaction

import "errors"

var (
	ErrTitleRequired      = errors.New("title is required")
	ErrAmountMustPositive = errors.New("amount must be positive")
	ErrInvalidType        = errors.New("invalid transaction type")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) GetTransactions() []Transaction {
	return s.repo.FindAll()
}

func (s *Service) GetTransactionByID(id int) (Transaction, error) {
	return s.repo.FindByID(id)
}

func (s *Service) CreateTransaction(req CreateTransactionRequest) (Transaction, error) {
	if req.Title == "" {
		return Transaction{}, ErrTitleRequired
	}

	if req.Amount <= 0 {
		return Transaction{}, ErrAmountMustPositive
	}

	if req.Type != Income && req.Type != Expense {
		return Transaction{}, ErrInvalidType
	}

	tx := Transaction{
		Title:       req.Title,
		Amount:      req.Amount,
		Type:        req.Type,
		CategoryID:  req.CategoryID,
		Description: req.Description,
	}

	return s.repo.Create(tx), nil
}

func (s *Service) UpdateTransaction(id int, req UpdateTransactionRequest) (Transaction, error) {
	tx, err := s.repo.FindByID(id)
	if err != nil {
		return Transaction{}, err
	}

	if req.Title != nil {
		if *req.Title == "" {
			return Transaction{}, ErrTitleRequired
		}

		tx.Title = *req.Title
	}

	if req.Amount != nil {
		if *req.Amount <= 0 {
			return Transaction{}, ErrAmountMustPositive
		}

		tx.Amount = *req.Amount
	}

	if req.Type != nil {
		if *req.Type != Income && *req.Type != Expense {
			return Transaction{}, ErrInvalidType
		}

		tx.Type = *req.Type
	}

	if req.CategoryID != nil {
		tx.CategoryID = *req.CategoryID
	}
	if req.Description != nil {
		tx.Description = *req.Description
	}

	return s.repo.Update(id, tx)
}

func (s *Service) DeleteTransaction(id int) error {
	return s.repo.Delete(id)
}
