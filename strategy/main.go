package main

import "fmt"

// --- 1. Strategy (Strateji) Arayüzü ---
// Her bir farklı ödeme "algoritması" (yöntemi)
// bu arayüzü uygulamalıdır.
type PaymentStrategy interface {
	Pay(amount int) error
}

// --- 2. Concrete Strategies (Somut Stratejiler) ---
// Her biri 'Pay' metodunu FARKLI şekilde uygular.

// --- Kredi Kartı Stratejisi ---
type CreditCardStrategy struct {
	CardNumber string
}

func (c *CreditCardStrategy) Pay(amount int) error {
	fmt.Printf("%d TL, '%s' numaralı Kredi Kartı ile ödeniyor.\n", amount, c.CardNumber)
	// (Burada Kredi Kartı API çağrısı olurdu...)
	fmt.Println("Ödeme başarılı (Kredi Kartı).")
	return nil
}

// --- Paypal Stratejisi ---
type PaypalStrategy struct {
	Email string
}

func (p *PaypalStrategy) Pay(amount int) error {
	fmt.Printf("%d TL, '%s' e-posta adresli Paypal ile ödeniyor.\n", amount, p.Email)
	// (Burada Paypal API çağrısı olurdu...)
	fmt.Println("Ödeme başarılı (Paypal).")
	return nil
}

// --- 3. Context (Bağlam) ---
// Bu, "işi yaptıran" ama "nasıl yapılacağını" bilmeyen
// ana nesnedir (örn: Alışveriş Sepeti).
type ShoppingCart struct {
	// O an seçili olan stratejiye bir referans tutar.
	strategy  PaymentStrategy
	TotalCost int
}

func NewShoppingCart(cost int) *ShoppingCart {
	return &ShoppingCart{TotalCost: cost}
}

// ✨ SİHİR BURADA ✨
// 'SetStrategy', istemcinin (client) çalışma anında
// (runtime) stratejiyi DEĞİŞTİRMESİNİ sağlar.
func (c *ShoppingCart) SetStrategy(strategy PaymentStrategy) {
	fmt.Printf("\n[Strateji Değişti: %T]\n", strategy)
	c.strategy = strategy
}

// 'Context' (Sepet), ödeme işini kendisi yapmaz.
// İşi, o an seçili olan stratejiye HAVALE EDER (delegate).
func (c *ShoppingCart) Pay() error {
	if c.strategy == nil {
		return fmt.Errorf("ödeme stratejisi seçilmedi")
	}
	// 'strategy'nin 'CreditCard' mı 'Paypal' mı olduğunu
	// BİLMEK ZORUNDA DEĞİL. Sadece 'Pay' metodunu çağırır.
	return c.strategy.Pay(c.TotalCost)
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Bir sepet (Context) oluştur
	cart := NewShoppingCart(1500) // 1500 TL'lik sepet

	// 2. Stratejileri oluştur
	cc := &CreditCardStrategy{CardNumber: "1234-5678-..."}
	paypal := &PaypalStrategy{Email: "ahmet@mail.com"}

	// 3. İstemci (main), sepetin stratejisini 'CreditCard'
	//    olarak SEÇER (aktif olarak).
	cart.SetStrategy(cc)

	// 4. Sepet ödemeyi yapar
	// (Arka planda 'CreditCardStrategy.Pay()' çalışır)
	cart.Pay()

	// --- Stratejiyi Çalışma Anında Değiştir! ---
	// Kullanıcı ödeme yöntemini Paypal olarak değiştirdi...

	// 5. İstemci (main), AYNI sepetin stratejisini
	//    'Paypal' olarak DEĞİŞTİRİR.
	cart.SetStrategy(paypal)

	// 6. AYNI 'cart.Pay()' metodu tekrar çağrılır,
	//    ancak bu kez davranış tamamen değişmiştir.
	// (Arka planda 'PaypalStrategy.Pay()' çalışır)
	cart.Pay()
}
