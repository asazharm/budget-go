package transaction

type TransactionType string

const (
	Income  TransactionType = "income"
	Expense TransactionType = "expense"
)

type Transaction struct {
	ID          int             `json:"id"`
	Title       string          `json:"title"`
	Amount      int             `json:"amount"`
	Type        TransactionType `json:"type"`
	CategoryID  int             `json:"category_id"`
	Description string          `json:"description"`
}

type CreateTransactionRequest struct {
	Title       string          `json:"title"`
	Amount      int             `json:"amount"`
	Type        TransactionType `json:"type"`
	CategoryID  int             `json:"category_id"`
	Description string          `json:"description"`
}

type UpdateTransactionRequest struct {
	Title       *string          `json:"title"`
	Amount      *int             `json:"amount"`
	Type        *TransactionType `json:"type"`
	CategoryID  *int             `json:"category_id"`
	Description *string          `json:"description"`
}
