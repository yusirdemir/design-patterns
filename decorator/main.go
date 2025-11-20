package main

import (
	"fmt"
	"strings"
)

// --- 1. Component (Bileşen) Arayüzü ---
// Hem temel kahvenin hem de "süsleyicilerin" (decorator)
// uygulayacağı ortak arayüz.
type Coffee interface {
	GetCost() int
	GetDescription() string
}

// --- 2. Concrete Component (Somut Bileşen) ---
// En temel, "sade", sarmalanacak olan nesne.
type SimpleCoffee struct{}

func (s *SimpleCoffee) GetCost() int {
	return 10 // Sade kahve 10 TL
}
func (s *SimpleCoffee) GetDescription() string {
	return "Sade Kahve"
}

// --- 3. Concrete Decorators (Somut Süsleyiciler) ---
// Bunlar da 'Coffee' arayüzünü uygularlar.
// Bu sayede decorator'lar da "sarmalanabilir" (örn: duble süt).

// --- Süt Süsleyicisi ---
type Milk struct {
	// Sarmaladığı (wrapped) kahve nesnesi
	wrappedCoffee Coffee
}

// Milk de bir 'Coffee'dir.
func (m *Milk) GetCost() int {
	// Kendi fiyatı (3 TL) + sarmaladığı kahvenin fiyatı
	cost := m.wrappedCoffee.GetCost() + 3
	return cost
}
func (m *Milk) GetDescription() string {
	// Kendi açıklaması + sarmaladığı kahvenin açıklaması
	return m.wrappedCoffee.GetDescription() + ", Sütlü"
}

// --- Şeker Süsleyicisi ---
type Sugar struct {
	// Sarmaladığı (wrapped) kahve nesnesi
	wrappedCoffee Coffee
}

// Sugar da bir 'Coffee'dir.
func (s *Sugar) GetCost() int {
	// Kendi fiyatı (1 TL) + sarmaladığı kahvenin fiyatı
	return s.wrappedCoffee.GetCost() + 1
}
func (s *Sugar) GetDescription() string {
	return s.wrappedCoffee.GetDescription() + ", Şekerli"
}

// --- KULLANIM ---
func main() {
	fmt.Println("--- Decorator Pattern (Kahve Dükkanı) ---")

	// 1. Sade bir kahve alalım
	// Bu bizim temel bileşenimiz (component).
	var myCoffee Coffee = &SimpleCoffee{}
	fmt.Printf("Sipariş 1: %s, Fiyat: %d TL\n", myCoffee.GetDescription(), myCoffee.GetCost())

	printDivider()

	// 2. Şimdi bu kahveye Süt ekleyelim (Süsleyelim)
	// 'myCoffee' değişkenini, 'Milk' decorator'ı ile
	// "yeniden atıyoruz". 'Milk' şimdi 'SimpleCoffee'yi sarmalıyor.
	myCoffee = &Milk{wrappedCoffee: myCoffee}
	fmt.Printf("Sipariş 2: %s, Fiyat: %d TL\n", myCoffee.GetDescription(), myCoffee.GetCost())

	printDivider()

	// 3. Şimdi de Şeker ekleyelim
	// 'myCoffee' değişkeni şu anda 'Milk' decorator'ını tutuyor.
	// 'Sugar' decorator'ı, 'Milk' decorator'ını sarmalayacak.
	myCoffee = &Sugar{wrappedCoffee: myCoffee}
	fmt.Printf("Sipariş 3: %s, Fiyat: %d TL\n", myCoffee.GetDescription(), myCoffee.GetCost())

	printDivider()

	// 4. Duble Sütlü ve Şekerli yapalım (Decorator'ı tekrar sarmala)
	// Decorator'ların gücü: Dinamik olarak "istiflenebilirler" (stackable).
	// 'Sugar' ile süslenmiş kahveyi BİR DAHA 'Milk' ile süsleyelim.
	myCoffee = &Milk{wrappedCoffee: myCoffee}
	fmt.Printf("Sipariş 4: %s, Fiyat: %d TL\n", myCoffee.GetDescription(), myCoffee.GetCost())

	// Toplam Fiyat: 10 (Kahve) + 3 (Süt) + 1 (Şeker) + 3 (Duble Süt) = 17 TL
	// Toplam Açıklama: "Sade Kahve, Sütlü, Şekerli, Sütlü"
}

func printDivider() {
	fmt.Println(strings.Repeat("-", 40))
}
