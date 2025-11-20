package main

import (
	"fmt"
	"time"
)

// 1. PROTOTİP ARAYÜZÜ (Interface)
// Klonlanabilir her nesnenin bu metodu uygulamasını istiyoruz.
type Cloner interface {
	Clone() *Report
}

// 2. SOMUT PROTOTİP (Concrete Prototype)
// Klonlayacağımız asıl nesne.
type Report struct {
	Title          string
	Author         string
	calculatedData map[string]int // <-- Bu, "pahalı" veriyi temsil ediyor
}

// 3. MALİYETLİ OLUŞTURUCU (Sıfırdan Yaratma)
//
// Bu, Prototip'in çözdüğü sorundur.
// Bu fonksiyonu her çağırmak YAVAŞTIR.
func NewReport(author string) *Report {
	fmt.Printf("!! YENİ RAPOR OLUŞTURULUYOR (Maliyetli İşlem Başladı)...\n")

	// Veritabanı sorgusu veya karmaşık hesaplama simülasyonu
	time.Sleep(2 * time.Second)

	// "Ağır" hesaplama sonucu gelen veri
	data := map[string]int{
		"toplam_satis": 100000,
		"toplam_gider": 45000,
		"net_kar":      55000,
	}

	fmt.Println("!! ...Maliyetli İşlem Bitti.")

	return &Report{
		Title:          "Varsayılan Yıllık Rapor",
		Author:         author,
		calculatedData: data,
	}
}

// 4. KLONLAMA METODU (Hızlı Yaratma)
//
// Bu, Prototip deseninin ÇÖZÜMÜDÜR.
// Bu fonksiyon HIZLIDIR.
func (r *Report) Clone() *Report {
	fmt.Printf("-> HIZLI KLONLAMA: '%s' kopyalanıyor...\n", r.Title)

	// --- DERİN KOPYALAMA (DEEP COPY) ---
	// Eğer 'newData := r.calculatedData' yapsaydık, bu sığ (shallow)
	// kopyalama olurdu ve klon, orijinalin map'ini paylaşırdı.
	// Bu yüzden yeni bir map oluşturup, veriyi elle kopyalıyoruz.

	// 1. Yeni, boş bir map oluştur (Yeni hafıza alanı)
	newData := make(map[string]int)

	// 2. Eski map'teki verileri yeni map'e kopyala
	for key, value := range r.calculatedData {
		newData[key] = value
	}
	// --- Derin Kopyalama Bitti ---

	// 3. Yeni struct'ı yeni map ile döndür
	return &Report{
		Title:          r.Title, // String'ler kopyalanır, sorun yok
		Author:         r.Author,
		calculatedData: newData, // Klon, artık kendi özel map'ine sahip
	}
}

// (Yardımcı fonksiyon: Raporu güzel yazdırmak için)
func (r *Report) Print() {
	fmt.Printf("  Rapor Adı: %s\n", r.Title)
	fmt.Printf("  Yazar: %s\n", r.Author)
	fmt.Printf("  Veri: %v\n", r.calculatedData)
	fmt.Println("  -----------------")
}

// --- KULLANIM ---
func main() {
	fmt.Println("--- Prototype Deseni Başlıyor ---")

	// 1. ADIM: PROTOTİP'i Oluştur (Sadece 1 Kez, YAVAŞ Yöntemle)
	// Bu bizim "Altın Şablonumuz" (Prototip).
	startTime := time.Now()
	reportPrototype := NewReport("Finans Departmanı")
	fmt.Printf("Orijinal Raporu Oluşturma Süresi: %s\n\n", time.Since(startTime))

	fmt.Println("Oluşturulan Prototip (Şablon):")
	reportPrototype.Print()

	fmt.Println("\n--- Klonlama İşlemi Başlıyor ---")

	// 2. ADIM: PROTOTİP'i Klonla (HIZLI Yöntemle)
	// Artık yeni raporlara ihtiyacımız var ama 2 saniye beklemek istemiyoruz.
	startTime = time.Now()
	q1Report := reportPrototype.Clone() // Klon 1
	fmt.Printf("Klonlama Süresi: %s\n", time.Since(startTime))

	// Klonu özelleştirelim
	q1Report.Title = "1. Çeyrek Raporu"
	q1Report.Author = "Ahmet"
	// Klonun verisini DEĞİŞTİRELİM (Derin Kopyalamayı test etmek için)
	q1Report.calculatedData["yeni_gider"] = -5000
	q1Report.calculatedData["net_kar"] = 50000 // Net karı güncelle

	// 3. ADIM: Başka Bir Klon Oluştur (Yine HIZLI)
	startTime = time.Now()
	q2Report := reportPrototype.Clone() // Klon 2
	fmt.Printf("Klonlama Süresi: %s\n", time.Since(startTime))

	// Bu klonu da özelleştirelim
	q2Report.Title = "2. Çeyrek Raporu"
	q2Report.Author = "Zeynep"
	q2Report.calculatedData["toplam_satis"] = 120000 // Farklı veri

	// 4. ADIM: SONUÇLARI KONTROL ET
	fmt.Println("\n--- TÜM RAPORLARIN SON DURUMU ---")

	fmt.Println("\n1. ORİJİNAL PROTOTİP (Şablon - Değişmemeli):")
	reportPrototype.Print() // 'new_gider' veya yazar değişikliği burada GÖRÜNMEMELİ

	fmt.Println("\n2. KLON 1 (Özelleştirilmiş):")
	q1Report.Print()

	fmt.Println("\n3. KLON 2 (Özelleştirilmiş):")
	q2Report.Print()
}
