package main

import "fmt"

// --- 1. Component (Bileşen) Arayüzü ---
//
// Fiyatı hesaplanabilen her şey (tekil ürün veya kutu)
// bu arayüzü uygulamalıdır.
type Priceable interface {
	GetPrice() int
	GetName() string
	Print(indent string)
}

// --- 2. Leaf (Yaprak) ---
//
// Arayüzü uygulayan *tekil* nesne.
// İçinde başka bir şey barındırmaz.
type Product struct {
	Name  string
	Price int
}

// Arayüzü uygulayalım:
func (p *Product) GetPrice() int {
	// Bir ürünün fiyatı sadece kendisidir.
	return p.Price
}
func (p *Product) GetName() string {
	return p.Name
}
func (p *Product) Print(indent string) {
	fmt.Printf("%s- %s (%d TL)\n", indent, p.Name, p.Price)
}

// --- 3. Composite (Bileşik) ---
//
// Arayüzü uygulayan *grup* nesnesi.
// İçinde bir 'Priceable' listesi tutar.
type Box struct {
	Name     string
	Children []Priceable // <-- Sihir burada!
	// Bu liste hem 'Product' hem de başka 'Box' tutabilir.
}

// Arayüzü uygulayalım:
func (b *Box) GetPrice() int {
	// BİR KUTUNUN FİYATI, İÇİNDEKİLERİN TOPLAM FİYATIDIR.
	totalPrice := 0

	for _, child := range b.Children {
		// İçindeki her bir çocuğa (ürün VEYA kutu)
		// "Fiyatın ne?" diye sorar (özyinelemeli/recursive).
		totalPrice += child.GetPrice()
	}
	return totalPrice
}
func (b *Box) GetName() string {
	return b.Name
}
func (b *Box) Print(indent string) {
	fmt.Printf("%s+ %s Paketi (%d TL)\n", indent, b.Name, b.GetPrice())
	for _, child := range b.Children {
		child.Print(indent + "  ")
	}
}

// Kutuya bir şeyler eklemek için yardımcı metot
func (b *Box) Add(item Priceable) {
	b.Children = append(b.Children, item)
}

// --- KULLANIM ---
func main() {
	// 1. Tekil ürünleri (Yaprakları) oluşturalım
	mouse := &Product{Name: "Gaming Mouse", Price: 300}
	keyboard := &Product{Name: "Mekanik Klavye", Price: 700}
	headset := &Product{Name: "Kulaklık", Price: 500}

	// 2. Bir "Kutu" (Bileşik) oluşturalım
	gamingBox := &Box{Name: "Gaming Seti"}
	gamingBox.Add(mouse)
	gamingBox.Add(keyboard)
	gamingBox.Add(headset)

	// 3. Başka bir tekil ürün
	usbCable := &Product{Name: "USB-C Kablo", Price: 50}

	// 4. Kutu içinde kutu yapalım
	// Ana siparişi temsil eden "Sepet" kutusu
	shoppingCart := &Box{Name: "Alışveriş Sepeti"}

	// Sepete "Gaming Seti"ni (Kutu) ekle
	shoppingCart.Add(gamingBox)
	// Sepete "USB Kablo"yu (Tekil Ürün) ekle
	shoppingCart.Add(usbCable)

	// --- ASIL GÜZELLİĞİ ---

	fmt.Println("--- Sipariş Detayları ---")
	// 'shoppingCart'ı yazdır dediğimizde, o da 'gamingBox'ı
	// yazdıracak, o da kendi ürünlerini yazdıracak.
	shoppingCart.Print("")

	fmt.Println("\n--- Toplam Fiyat Hesaplanıyor ---")

	// Client kod (Kasa), sepette ne olduğunu bilmek zorunda değil.
	// Sadece 'GetPrice()' çağırıyor.

	// Fiyatı hesapla:
	// (300 + 700 + 500) -> 1500 (gamingBox)
	// (1500) + 50 (usbCable) -> 1550 (shoppingCart)

	totalPrice := shoppingCart.GetPrice()
	fmt.Printf("\nSEPET TOPLAMI: %d TL\n", totalPrice)
}
