package main

import "fmt"

// --- 1. Visitor (Ziyaretçi) Arayüzü ---
// Ziyaretçi, ziyaret edebileceği HER bir somut
// 'Element' (nesne) için bir metoda sahip olmalıdır.
type Visitor interface {
	VisitCircle(c *Circle)
	VisitSquare(s *Square)
}

// --- 2. Element (Nesne) Arayüzü ---
// Üzerinde operasyon yapılacak her nesne
// 'Accept' metoduna sahip olmalıdır.
type Shape interface {
	Accept(v Visitor)
}

// --- 3. Concrete Elements (Somut Nesneler) ---
// Bunlar, kodunu DEĞİŞTİRMEK istemediğimiz
// çekirdek nesnelerdir.

type Circle struct {
	Radius int
}

// ✨ Double-Dispatch Adım 1:
// Daire 'Accept' çağrısını alır...
func (c *Circle) Accept(v Visitor) {
	// ✨ Double-Dispatch Adım 2:
	// ...ve hemen 'v.VisitCircle'ı KENDİSİ ile çağırır.
	v.VisitCircle(c)
}

type Square struct {
	Side int
}

func (s *Square) Accept(v Visitor) {
	v.VisitSquare(s)
}

// --- 4. Concrete Visitors (Somut Ziyaretçiler / Operasyonlar) ---
// Artık 'Shape' nesnelerine dokunmadan
// istediğimiz kadar YENİ operasyon ekleyebiliriz.

// --- Operasyon 1: Alan Hesabı ---
type AreaCalculator struct {
	TotalArea float64
}

func (v *AreaCalculator) VisitCircle(c *Circle) {
	// Daire için alan hesabı operasyonu
	area := 3.14 * float64(c.Radius*c.Radius)
	fmt.Printf("Daire Alanı: %.2f\n", area)
	v.TotalArea += area
}
func (v *AreaCalculator) VisitSquare(s *Square) {
	// Kare için alan hesabı operasyonu
	area := float64(s.Side * s.Side)
	fmt.Printf("Kare Alanı: %.2f\n", area)
	v.TotalArea += area
}

// --- Operasyon 2: Çevre Hesabı (Yeni Operasyon) ---
// DİKKAT: 'Circle' veya 'Square' kodunu HİÇ DEĞİŞTİRMEDİK.
type PerimeterCalculator struct {
	TotalPerimeter float64
}

func (v *PerimeterCalculator) VisitCircle(c *Circle) {
	p := 2 * 3.14 * float64(c.Radius)
	fmt.Printf("Daire Çevresi: %.2f\n", p)
	v.TotalPerimeter += p
}
func (v *PerimeterCalculator) VisitSquare(s *Square) {
	p := float64(4 * s.Side)
	fmt.Printf("Kare Çevresi: %.2f\n", p)
	v.TotalPerimeter += p
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Üzerinde çalışacağımız nesne (Element) listesi
	shapes := []Shape{
		&Circle{Radius: 10}, // Alan: 314
		&Square{Side: 5},    // Alan: 25
		&Circle{Radius: 2},  // Alan: 12.56
	}

	fmt.Println("--- 1. Operasyon: Alan Hesabı (Ziyaretçi 1) ---")
	// 2. Alan hesabı operasyonunu (Visitor) oluştur
	areaVisitor := &AreaCalculator{}

	// 3. Ziyaretçiyi her bir nesneye "gönder"
	for _, shape := range shapes {
		shape.Accept(areaVisitor)
	}
	fmt.Printf(">>> Toplam Alan: %.2f\n", areaVisitor.TotalArea)

	fmt.Println("\n--- 2. Operasyon: Çevre Hesabı (Ziyaretçi 2) ---")
	// 4. Çevre hesabı operasyonunu (Visitor) oluştur
	perimeterVisitor := &PerimeterCalculator{}

	// 5. AYNI NESNELERİN üzerine bu kez farklı bir
	//    ziyaretçi gönderiyoruz.
	for _, shape := range shapes {
		shape.Accept(perimeterVisitor)
	}
	fmt.Printf(">>> Toplam Çevre: %.2f\n", perimeterVisitor.TotalPerimeter)
}
