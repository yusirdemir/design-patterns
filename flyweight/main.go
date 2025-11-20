package main

import (
	"errors"
	"fmt"
)

// --- 1. Flyweight Nesneleri (Hafif Sıkletler) ---
//
// Bunlar, tüm uygulama tarafından PAYLAŞILACAK olan
// tekil, değişmez (immutable) hata nesneleridir.
// Bunlar 'sql.ErrNoRows' veya 'io.EOF' gibi davranırlar.
var ErrKayitBulunamadi = errors.New("veritabanında kayıt bulunamadı")
var ErrYetkisizErisim = errors.New("kullanıcının bu işleme yetkisi yok")

// --- 2. UYGULAMA (Veritabanı Katmanı Simülasyonu) ---
//
// Bu struct, bizim veritabanımızı temsil ediyor
type Database struct {
	// ... (connection pool vb. burada olurdu)
}

// Bu fonksiyon, "kötü" (Flyweight olmayan) yöntemi kullanır
func (db *Database) GetUser_KotuYontem(id int) (string, error) {
	if id == 1 {
		return "Ahmet", nil
	}
	// KÖTÜ: Her çağrıda hafızada YENİ bir hata nesnesi oluşturulur.
	return "", errors.New("veritabanında kayıt bulunamadı")
}

// Bu fonksiyon, "iyi" (Flyweight) yöntemini kullanır
func (db *Database) GetUser_IyiYontem(id int) (string, error) {
	if id == 1 {
		return "Ahmet", nil
	}
	// İYİ: Yeni nesne OLUŞTURULMAZ.
	// Hafızadaki mevcut, paylaşılan (global) nesneye referans döndürülür.
	return "", ErrKayitBulunamadi
}

// --- 3. KULLANIM (Client / main) ---
func main() {
	db := &Database{}

	fmt.Println("--- 1. KÖTÜ YÖNTEM (Flyweight Olmadan) ---")
	// İki farklı çağrı, "kayıt bulunamadı" hatası alsın
	_, err1 := db.GetUser_KotuYontem(100)
	_, err2 := db.GetUser_KotuYontem(200)

	// Hafıza adreslerini kontrol et (%p)
	fmt.Printf("Hata 1 Adresi: %p\n", err1)
	fmt.Printf("Hata 2 Adresi: %p\n", err2)

	// BU KONTROL BAŞARISIZ OLUR!
	// Çünkü err1 ve err2, aynı metne sahip olsalar da
	// hafızada FARKLI yerlerdeki nesnelerdir.
	if err1 == err2 {
		fmt.Println("Hatalar aynı (Bu mesajı GÖREMEZSİN)")
	} else {
		fmt.Println("Hatalar FARKLI! (Bellek israfı ve karşılaştırma sorunu)")
	}

	fmt.Println("\n--- 2. İYİ YÖNTEM (Flyweight Kullanarak) ---")
	// İki farklı çağrı, paylaşılan (Flyweight) hatayı alsın
	_, errA := db.GetUser_IyiYontem(100)
	_, errB := db.GetUser_IyiYontem(200)

	// Hafıza adreslerini kontrol et
	fmt.Printf("Hata A Adresi: %p\n", errA)
	fmt.Printf("Hata B Adresi: %p\n", errB)
	fmt.Printf("Flyweight Adresi: %p\n", ErrKayitBulunamadi)

	// BU KONTROL BAŞARILI OLUR!
	// Çünkü errA, errB ve ErrKayitBulunamadi,
	// hafızadaki AYNI nesneye işaret eder.
	if errA == ErrKayitBulunamadi {
		fmt.Println("Hata A, 'ErrKayitBulunamadi' ile AYNI! (Doğrudan karşılaştırma başarılı)")
	}

	if errA == errB {
		fmt.Println("Hata A ve Hata B AYNI! (Bellekten tasarruf edildi)")
	}
}
