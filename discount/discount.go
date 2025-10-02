// Package discount
package discount

type DiscountStrategy interface {
	Calculate(amount float64) float64
}

type (
	DiscountCalculator struct{}
	RegularDiscount    struct{}
	SilverDiscount     struct{}
	GoldDiscount       struct{}
)

func (dc *DiscountCalculator) Apply(
	amount float64,
	strategy DiscountStrategy,
) float64 {
	return strategy.Calculate(amount)
}

func (r *RegularDiscount) Calculate(amount float64) float64 {
	return amount
}

func (s *SilverDiscount) Calculate(amount float64) float64 {
	return amount * 0.85
}

func (g *GoldDiscount) Calculate(amount float64) float64 {
	return amount * 0.7
}
