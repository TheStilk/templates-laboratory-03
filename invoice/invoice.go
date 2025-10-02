// Package invoice
package invoice

import "fmt"

type Item struct {
	Price float64
}

type Invoice struct {
	ID      int
	Items   []Item
	TaxRate float64
}

type (
	InvoiceCalculator struct{}
	InvoiceRepository struct{}
)

func (c *InvoiceCalculator) CalculateTotal(inv *Invoice) float64 {
	var subTotal float64
	for _, item := range inv.Items {
		subTotal += item.Price
	}
	return subTotal + (subTotal * inv.TaxRate)
}

func (r *InvoiceRepository) Save(inv *Invoice) error {
	fmt.Printf("Saving invoice %d to DB\n", inv.ID)
	return nil
}
