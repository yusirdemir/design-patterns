package main

import "fmt"

// --- 1. İstek (Request) ---
// Zincir boyunca aktarılacak veri.
type Expense struct {
	Amount  int
	Purpose string
}

// --- 2. Handler (İşleyici) Arayüzü ---
// Zincirdeki her halkanın uyması gereken kural.
type Approver interface {
	SetNext(approver Approver)     // Bir sonraki halkayı belirler
	Approve(expense *Expense) bool // İsteği işler
}

// --- 3. Temel İşleyici (Base Handler) ---
// Go'da 'abstract class' olmadığı için,
// 'next' (sonraki) halkayı tutma görevini
// "embedding" (gömme) ile çözebiliriz.
type BaseApprover struct {
	next Approver // Zincirdeki bir sonraki halka
}

func (b *BaseApprover) SetNext(next Approver) {
	b.next = next
}

// Bu, isteği bir sonrakine geçiren varsayılan davranıştır
func (b *BaseApprover) passToNext(expense *Expense) bool {
	if b.next != nil {
		// İsteği bir sonraki halkaya pasla
		return b.next.Approve(expense)
	}
	// Zincirin sonu, kimse onaylamadı.
	fmt.Printf("%d TL'lik masraf için onaylayıcı bulunamadı (Reddedildi).\n", expense.Amount)
	return false
}

// --- 4. Somut İşleyiciler (Concrete Handlers) ---

// --- Takım Lideri ---
type TeamLead struct {
	BaseApprover // 'SetNext' ve 'passToNext' metotlarını miras alır
	limit        int
}

func (t *TeamLead) Approve(expense *Expense) bool {
	if expense.Amount <= t.limit {
		// Bu halka isteği işledi. Zincir durur.
		fmt.Printf("Takım Lideri, %d TL'lik masrafı onayladı.\n", expense.Amount)
		return true
	}
	// Yetkisi yetmedi, bir sonrakine paslıyor.
	fmt.Printf("Takım Lideri: %d TL yetkimi aşıyor. Müdüre iletiyorum...\n", expense.Amount)
	return t.passToNext(expense)
}

// --- Müdür ---
type Manager struct {
	BaseApprover
	limit int
}

func (m *Manager) Approve(expense *Expense) bool {
	if expense.Amount <= m.limit {
		fmt.Printf("Müdür, %d TL'lik masrafı onayladı.\n", expense.Amount)
		return true
	}
	fmt.Printf("Müdür: %d TL yetkimi aşıyor. Direktöre iletiyorum...\n", expense.Amount)
	return m.passToNext(expense)
}

// --- Direktör ---
type Director struct {
	BaseApprover
	limit int
}

func (d *Director) Approve(expense *Expense) bool {
	if expense.Amount <= d.limit {
		fmt.Printf("Direktör, %d TL'lik masrafı onayladı.\n", expense.Amount)
		return true
	}
	// Direktör bile onaylayamadıysa, bir sonrakine (eğer varsa) paslar
	fmt.Printf("Direktör: %d TL yetkimi aşıyor. Bir üst makama...\n", expense.Amount)
	return d.passToNext(expense)
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Halkaları (işleyicileri) oluştur
	lead := &TeamLead{limit: 1000}
	manager := &Manager{limit: 3000}
	director := &Director{limit: 10000}

	// 2. ZİNCİRİ BAĞLA:
	// lead -> manager -> director
	lead.SetNext(manager)
	manager.SetNext(director)

	// 3. İstemci (Client) kodu
	fmt.Println("--- Masraf 1: 500 TL (Lider onaylayacak) ---")
	// İstemci, isteği SADECE zincirin başına (lead) gönderir.
	lead.Approve(&Expense{Amount: 500, Purpose: "Ofis Malzemesi"})

	fmt.Println("\n--- Masraf 2: 2500 TL (Müdür onaylayacak) ---")
	lead.Approve(&Expense{Amount: 2500, Purpose: "Müşteri Yemeği"})

	fmt.Println("\n--- Masraf 3: 15000 TL (Reddedilecek) ---")
	lead.Approve(&Expense{Amount: 15000, Purpose: "Yeni Sunucu"})
}
