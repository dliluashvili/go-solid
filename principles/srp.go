package principles

import "fmt"

// models
type Product struct {
	ID    int64
	Name  string
	Price float64
}

// repositories
type ProductRepository struct{}

func (r *ProductRepository) Save(product *Product) error {
	return nil
}

// services
type PriceAlertService struct{}

func (s *PriceAlertService) Notify(product *Product) error {
	return nil
}

type ProductFormatter struct{}

func (f *ProductFormatter) Format(product *Product) string {
	return fmt.Sprintf("%s - $%.2f", product.Name, product.Price)
}

func RunSRP() {
	product := &Product{ID: 1, Name: "Laptop", Price: 999.99}

	repo := &ProductRepository{}
	alert := &PriceAlertService{}
	formatter := &ProductFormatter{}

	repo.Save(product)
	alert.Notify(product)
	fmt.Println(formatter.Format(product))
}
