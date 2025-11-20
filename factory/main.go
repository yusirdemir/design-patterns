package main

import "fmt"

type PaymentGateway interface {
	Pay(amount float64) error
}

type CreditCardGateway struct{}

func (c *CreditCardGateway) Pay(amount float64) error {
	fmt.Printf("Kredi kartı ile %.2f ödeme alındı.\n", amount)
	return nil
}

type PaypalGateway struct{}

func (p *PaypalGateway) Pay(amount float64) error {
	fmt.Printf("Paypal ile %.2f ödeme alındı.\n", amount)
	return nil
}

type StripeGateway struct{}

func (s *StripeGateway) Pay(amount float64) error {
	fmt.Printf("Stripe ile %.2f ödeme alındı.\n", amount)
	return nil
}

func NewPaymentGateway(method string) (PaymentGateway, error) {
	switch method {
	case "creditcard":
		return &CreditCardGateway{}, nil
	case "paypal":
		return &PaypalGateway{}, nil
	case "stripe": // Yeni eklediğimiz Stripe
		return &StripeGateway{}, nil
	default:
		return nil, fmt.Errorf("Bilinmeyen ödeme yöntemi: %s", method)
	}
}

func main() {
	paymentType := "paypal"

	gateway, err := NewPaymentGateway(paymentType)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Gelen şeyin 'PaypalGateway' olduğunu BİLMİYORUZ, umrumuzda da değil.
	// Sadece 'Pay()' metodunu çağırabildiğimizi biliyoruz.
	gateway.Pay(150.75)

	paymentType = "stripe"
	gateway2, _ := NewPaymentGateway(paymentType)
	gateway2.Pay(50.25)
}
