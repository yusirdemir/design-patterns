package main

import "fmt"

// --- 1. KARMAŞIK ALT SİSTEM (Bunları Gizleyeceğiz) ---
//
// Bu struct'lar normalde farklı paketlerde (packages) olur
// ve kendi karmaşık mantıklarına sahiptirler.

type InventoryService struct{}

func (s *InventoryService) CheckItem(itemID string) bool {
	fmt.Printf("  [Stok] '%s' ürünü kontrol ediliyor...\n", itemID)
	// (Stokta var varsayalım)
	return true
}

type PaymentService struct{}

func (s *PaymentService) ChargeCard(userID string, amount int) bool {
	fmt.Printf("  [Ödeme] '%s' kullanıcısından %d TL çekiliyor...\n", userID, amount)
	// (Ödeme başarılı varsayalım)
	return true
}

type ShippingService struct{}

func (s *ShippingService) CreateLabel(itemID string, address string) {
	fmt.Printf("  [Kargo] '%s' adresine '%s' için etiket oluşturuldu.\n", address, itemID)
}

type EmailService struct{}

func (s *EmailService) SendConfirmation(userID string) {
	fmt.Printf("  [E-posta] '%s' kullanıcısına onay gönderildi.\n", userID)
}

// --- 2. FAÇADE (Basit Cephe) ---
//
// 'OrderFacade', tüm karmaşık alt sistemleri
// içinde saklayan ve onlar adına konuşan "Cephe"dir.
type OrderFacade struct {
	// Gizlenen alt sistemlerin referansları
	inventory *InventoryService
	payment   *PaymentService
	shipping  *ShippingService
	email     *EmailService
}

// Façade'yi oluşturmak için kurucu (constructor)
func NewOrderFacade() *OrderFacade {
	return &OrderFacade{
		// Façade, tüm alt sistemleri başlatır
		inventory: &InventoryService{},
		payment:   &PaymentService{},
		shipping:  &ShippingService{},
		email:     &EmailService{},
	}
}

// ✨ SİHİR BURADA ✨
//
// Client'ın (main) çağıracağı TEK, BASİT metod.
// Bu metod, tüm karmaşıklığı ve koordinasyonu gizler.
func (f *OrderFacade) PlaceOrder(itemID string, userID string, amount int, address string) error {
	fmt.Printf("--- Sipariş İşlemi Başlatılıyor (%s) ---\n", itemID)

	// 1. Stok kontrolü
	if !f.inventory.CheckItem(itemID) {
		return fmt.Errorf("stokta yok")
	}

	// 2. Ödeme al
	if !f.payment.ChargeCard(userID, amount) {
		return fmt.Errorf("ödeme başarısız")
	}

	// 3. Kargo ayarla
	f.shipping.CreateLabel(itemID, address)

	// 4. E-posta gönder
	f.email.SendConfirmation(userID)

	fmt.Println("--- Sipariş Başarıyla Tamamlandı ---")
	return nil
}

// --- 3. KULLANIM (Client / main) ---
func main() {
	// Client (main), 'InventoryService', 'PaymentService' vb.
	// hakkında HİÇBİR ŞEY BİLMEZ.

	// 1. Client sadece Façade'yi bilir ve oluşturur.
	orderSystem := NewOrderFacade()

	// 2. Client sadece "düğmeye basar" (tek bir metodu çağırır).
	// Arka plandaki 4 servislik karmaşık dans,
	// client'tan tamamen gizlenir.
	err := orderSystem.PlaceOrder("laptop123", "ahmet", 1500, "İstanbul")
	if err != nil {
		fmt.Println("Hata:", err)
	}

	fmt.Printf("\n-----------------------\n")

	// Başka bir sipariş...
	_ = orderSystem.PlaceOrder("mouse456", "zeynep", 75, "Ankara")
}
