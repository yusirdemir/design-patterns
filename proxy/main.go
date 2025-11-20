package main

import (
	"fmt"
)

// --- 1. Arayüz (Subject) ---
// Hem 'Gerçek' veritabanının hem de 'Vekil'in
// uygulayacağı ortak arayüz.
type Database interface {
	GetData(key string) (string, error)
	SetData(key string, value string) error
}

// --- 2. Gerçek Nesne (Real Subject) ---
// Bu, asıl işi yapan (ve korunması gereken) ağır nesnedir.
// Kendisi yetki kontrolü BİLMEZ, sadece işini yapar.
type RealDatabase struct {
	data map[string]string
}

func NewRealDatabase() *RealDatabase {
	// (Simülasyon için biraz veri ekleyelim)
	return &RealDatabase{
		data: map[string]string{"user_count": "100"},
	}
}

func (db *RealDatabase) GetData(key string) (string, error) {
	fmt.Printf("  ...[GERÇEK DB]: '%s' anahtarı okunuyor...\n", key)
	val, ok := db.data[key]
	if !ok {
		return "", fmt.Errorf("gerçek db'de '%s' bulunamadı", key)
	}
	return val, nil
}

func (db *RealDatabase) SetData(key string, value string) error {
	fmt.Printf("  !!![GERÇEK DB]: '%s' anahtarı '%s' olarak GÜNCELLENDİ!!!\n", key, value)
	db.data[key] = value
	return nil
}

// --- 3. Vekil (Proxy) ---
// Bu, erişimi kontrol eden "Koruma Vekili"dir.
type DatabaseProxy struct {
	realDB   Database // Gerçek ve korunacak nesneye referans
	userRole string   // Proxy'nin "bilmesi" gereken ekstra bilgi (rol)
}

// Vekil oluşturucu (Kullanıcının rolünü ve gerçek DB'yi alır)
func NewDatabaseProxy(userRole string, db Database) *DatabaseProxy {
	return &DatabaseProxy{
		realDB:   db,
		userRole: userRole,
	}
}

// --- Proxy'nin Arayüz Uygulaması ---

func (p *DatabaseProxy) GetData(key string) (string, error) {
	// Okuma işlemi için rol kontrolü yapmıyoruz (herkes okuyabilir)
	fmt.Printf("[VEKİL]: Okuma isteği alındı. Rol kontrolü GEREKMİYOR.\n")
	// İsteği doğrudan gerçek nesneye iletiyoruz (delegation)
	return p.realDB.GetData(key)
}

func (p *DatabaseProxy) SetData(key string, value string) error {
	// ✨ SİHİR BURADA (Erişim Kontrolü) ✨
	fmt.Printf("[VEKİL]: YAZMA isteği alındı. Rol kontrol ediliyor: '%s'\n", p.userRole)

	// 1. KONTROL ET
	if p.userRole != "admin" {
		// 2. YETKİ YOKSA, ENGELLE.
		// Gerçek veritabanını ASLA çağırma.
		return fmt.Errorf("YETKİ YOK (403): '%s' rolü yazma işlemi yapamaz", p.userRole)
	}

	// 3. YETKİ VARSA, İSTEĞİ GERÇEK NESNEYE İLET.
	fmt.Println("[VEKİL]: Yetki 'admin'. İşlem gerçek DB'ye yönlendiriliyor.")
	return p.realDB.SetData(key, value)
}

// --- 4. KULLANIM (Client / main) ---
//
// 'ClientCode' fonksiyonu, elindekinin 'RealDatabase' mi
// yoksa 'DatabaseProxy' mi olduğunu BİLMEZ.
// Sadece 'Database' arayüzü ile konuşur.
func ClientCode(db Database, key string, value string) {
	// Okumayı dene
	val, err := db.GetData(key)
	if err != nil {
		fmt.Printf("  Okuma hatası: %s\n", err)
	} else {
		fmt.Printf("  Okunan veri: %s\n", val)
	}

	// Yazmayı dene
	err = db.SetData(key, value)
	if err != nil {
		fmt.Printf("  Yazma hatası: %s\n", err)
	} else {
		fmt.Printf("  Yazma başarılı.\n")
	}
}

func main() {
	// 1. Gerçek, korunacak veritabanını BİR KEZ oluştur.
	realDB := NewRealDatabase()

	// 2. 'guest' (misafir) rolü için bir VEKİL oluştur.
	// Bu vekil, 'realDB'ye işaret eder.
	guestUserDB := NewDatabaseProxy("guest", realDB)

	// 3. 'admin' rolü için bir VEKİL oluştur.
	// Bu vekil de AYNI 'realDB'ye işaret eder.
	adminUserDB := NewDatabaseProxy("admin", realDB)

	fmt.Println("--- 'Guest' (Misafir) Kullanıcı Denemesi ---")
	// İstemci kodu, 'guest' vekili ile çalışır.
	ClientCode(guestUserDB, "user_count", "9999")

	fmt.Printf("\n-------------------------------------\n")

	fmt.Println("--- 'Admin' Kullanıcı Denemesi ---")
	// Aynı istemci kodu, bu kez 'admin' vekili ile çalışır.
	ClientCode(adminUserDB, "user_count", "500")
}
