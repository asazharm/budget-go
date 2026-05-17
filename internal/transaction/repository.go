package transaction

import "errors"

var ErrorTransactionNotFound = errors.New("transaction not found")

type Repository struct {
	transactions []Transaction
	nextID       int
}

func NewRepository() *Repository {
	return &Repository{
		transactions: []Transaction{

			{
				ID:          1,
				Title:       "Salary",
				Amount:      1000000,
				Type:        Income,
				CategoryID:  1,
				Description: "Monthly salary",
			},
			{
				ID:          2,
				Title:       "Rent",
				Amount:      130000,
				Type:        Expense,
				CategoryID:  2,
				Description: "Apartment rent",
			},
		},
		nextID: 3,
	}
}

func (r *Repository) FindAll() []Transaction {
	return r.transactions
}

func (r *Repository) FindByID(id int) (Transaction, error) {
	for _, tx := range r.transactions {
		if tx.ID == id {
			return tx, nil
		}
	}
	return Transaction{}, ErrorTransactionNotFound
}

func (r *Repository) Create(tx Transaction) Transaction {
	tx.ID = r.nextID
	r.nextID++

	r.transactions = append(r.transactions, tx)

	return tx
}

func (r *Repository) Update(id int, tx Transaction) (Transaction, error) {
	for index, existingTx := range r.transactions {
		if existingTx.ID == id {
			tx.ID = id
			r.transactions[index] = tx

			return tx, nil
		}
	}

	return Transaction{}, ErrorTransactionNotFound
}

func (r *Repository) Delete(id int) error {
	for index, tx := range r.transactions {
		if tx.ID == id {
			r.transactions = append(
				r.transactions[:index],
				r.transactions[index+1:]...,
			)

			return nil
		}
	}

	return ErrorTransactionNotFound
}
