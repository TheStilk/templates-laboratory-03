package main

import (
	"fmt"

	"lab03/discount"
	"lab03/invoice"
	"lab03/notification"
	"lab03/worker"
)

func main() {
	inv := &invoice.Invoice{
		ID:      1,
		Items:   []invoice.Item{{Price: 90_000}, {Price: 200_000}},
		TaxRate: 0.16,
	}
	calc := &invoice.InvoiceCalculator{}
	total := calc.CalculateTotal(inv)
	fmt.Printf("Invoice total: %.2f kzt\n", total)

	repo := &invoice.InvoiceRepository{}
	repo.Save(inv)

	discountCalc := &discount.DiscountCalculator{}
	gold := &discount.GoldDiscount{}
	discountedTest := discountCalc.Apply(1000, gold)
	fmt.Printf("Test Gold discounted price: %.2f kzt. You save 30%%\n", discountedTest)
	discountedTotal := discountCalc.Apply(total, gold)
	fmt.Printf("Total Gold discounted price: %.2f kzt\n", discountedTotal)
	fmt.Println()

	human := &worker.HumanWorker{}
	human.Work()
	human.Eat()
	human.Sleep()

	roboto := &worker.RobotWorker{}
	roboto.Work()
	fmt.Println()

	emailNoti := notification.NewNotification(&notification.EmailService{})
	emailNoti.Send("Hello from email, bruh")

	smsNoti := notification.NewNotification(&notification.SMSService{})
	smsNoti.Send("Hey yo it's sms, bro")
}
