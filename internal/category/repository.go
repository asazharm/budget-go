package category

import "errors"

var ErrorCategoryNotFound = errors.New("category not found")

type Repository struct {
	categories []Category
	nextID     int
}

func NewRepository() *Repository {
	return &Repository{
		categories: []Category{

			{
				ID:   1,
				Name: "Salary",
				Type: Income,
			},
			{
				ID:   2,
				Name: "Rent",
				Type: Expense,
			},
		},
		nextID: 3,
	}
}

func (r *Repository) FindAll() []Category {
	return r.categories
}

func (r *Repository) FindByID(id int) (Category, error) {
	for _, ctg := range r.categories {
		if ctg.ID == id {
			return ctg, nil
		}
	}

	return Category{}, ErrorCategoryNotFound
}

func (r *Repository) Create(ctg Category) Category {
	ctg.ID = r.nextID
	r.nextID++

	r.categories = append(r.categories, ctg)

	return ctg
}

func (r *Repository) Update(id int, ctg Category) (Category, error) {
	for index, existingCtg := range r.categories {
		if existingCtg.ID == id {
			ctg.ID = id
			r.categories[index] = ctg

			return ctg, nil
		}
	}

	return Category{}, ErrorCategoryNotFound
}

func (r *Repository) Delete(id int) error {
	for index, ctg := range r.categories {
		if ctg.ID == id {
			r.categories = append(r.categories[:index], r.categories[index+1:]...)

			return nil
		}
	}

	return ErrorCategoryNotFound
}
