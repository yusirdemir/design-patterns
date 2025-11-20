package main

import "fmt"

// --- 1. Arayüz (Değişken Adımlar) ---
//
// Bu, "alt sınıfların" (PDF, CSV)
// doldurmak zorunda olduğu "boşlukları" tanımlar.
type ReportGenerator interface {
	formatHeader() string // Değişken Adım 1
	formatBody() string   // Değişken Adım 2
}

// --- 2. Şablon Metot (Template Method) ---
//
// Bu, algoritmanın "iskeletidir".
// Go'da bu, genellikle arayüzü parametre olarak
// alan bir fonksiyondur.
// Bu fonksiyon, İŞİN SIRALAMASINI DİKTE EDER.
func GenerateReport(r ReportGenerator) string {
	// 1. ADIM: Başlık (Değişken)
	header := r.formatHeader()

	// 2. ADIM: Ayraç (Sabit - Şablon'a ait)
	separator := "\n=====================\n"

	// 3. ADIM: İçerik (Değişken)
	body := r.formatBody()

	// 4. ADIM: Alt Bilgi (Sabit - Şablon'a ait)
	footer := "\n\n© 2025 Tüm Hakları Saklıdır."

	// İskeleti birleştir
	return header + separator + body + footer
}

// --- 3. Somut Uygulamalar (Concrete Implementations) ---
// Bunlar, arayüzü uygulayan "değişken" parçalardır.

// --- PDF Raporu ---
type PDFReport struct{}

// Değişken adımı uygula:
func (p *PDFReport) formatHeader() string {
	return "[PDF Başlığı: Aylık Rapor]"
}

// Değişken adımı uygula:
func (p *PDFReport) formatBody() string {
	return "PDF İçeriği: ...Grafikler ve Tablolar..."
}

// --- CSV Raporu ---
type CSVReport struct{}

// Değişken adımı uygula:
func (c *CSVReport) formatHeader() string {
	return "ID,ISIM,TARIH"
}

// Değişken adımı uygula:
func (c *CSVReport) formatBody() string {
	return "1,Ahmet,15.11.2025\n2,Zeynep,16.11.2025"
}

// --- KULLANIM (Client / main) ---
func main() {
	// Client (main), hangi "iskeletin" çalışacağını bilmez,
	// sadece "değişken" parçaları (PDF, CSV) oluşturur.

	// 1. PDF uygulamasını oluştur
	pdfGenerator := &PDFReport{}

	// 2. PDF uygulamasını 'GenerateReport' ŞABLONUNA gönder
	// Şablon, 'pdfGenerator'ın metotlarını doğru
	// sırada (iskelete göre) çağırır.
	fmt.Println("--- PDF Raporu Üretiliyor ---")
	pdfResult := GenerateReport(pdfGenerator)
	fmt.Println(pdfResult)

	fmt.Printf("\n-------------------------------\n")

	// 3. CSV uygulamasını oluştur
	csvGenerator := &CSVReport{}

	// 4. CSV uygulamasını AYNI ŞABLONA gönder
	// Şablon, bu kez 'csvGenerator'ın metotlarını çağırır
	// ama İSKELET (sıralama, ayraç, alt bilgi) aynı kalır.
	fmt.Println("--- CSV Raporu Üretiliyor ---")
	csvResult := GenerateReport(csvGenerator)
	fmt.Println(csvResult)
}
