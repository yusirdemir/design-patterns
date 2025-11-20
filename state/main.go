package main

import "fmt"

// --- 1. Context (Bağlam) ---
// Bu, durumunu değiştirecek olan ana nesnedir.
// (Bizim Otomatımız veya Dökümanımız)
// DİKKAT: İçinde HİÇ 'switch' bloğu yoktur.
type Document struct {
	// 'currentState', o anki davranış setini tutar.
	currentState State
}

func NewDocument() *Document {
	// Yeni bir döküman her zaman 'Draft' durumunda başlar.
	doc := &Document{}
	// Başlangıç durumunu ayarla
	doc.SetState(&DraftState{})
	return doc
}

// 'SetState', bir durumdan diğerine geçişi (transition) sağlar.
func (d *Document) SetState(newState State) {
	fmt.Printf("[DURUM GEÇİŞİ]: %T -> %T\n", d.currentState, newState)
	d.currentState = newState
}

// Döküman, gelen istekleri o anki durumuna havale eder (delegate).
func (d *Document) Write(text string) {
	d.currentState.Write(d, text)
}

func (d *Document) Publish() {
	d.currentState.Publish(d)
}

func (d *Document) Reject() {
	d.currentState.Reject(d)
}

// --- 2. State (Durum) Arayüzü ---
// Her bir somut durumun (Draft, Moderation)
// uygulaması gereken davranışlar.
type State interface {
	Write(doc *Document, text string)
	Publish(doc *Document)
	Reject(doc *Document)
}

// --- 3. Concrete States (Somut Durumlar) ---

// --- TASLAK (Draft) Durumu ---
type DraftState struct{}

func (s *DraftState) Write(doc *Document, text string) {
	fmt.Printf("TASLAK: Yazılıyor: '%s'\n", text)
}
func (s *DraftState) Publish(doc *Document) {
	fmt.Println("TASLAK: İncelemeye gönderiliyor.")
	// ✨ GEÇİŞ: Durumu 'Moderation' yap.
	doc.SetState(&ModerationState{})
}
func (s *DraftState) Reject(doc *Document) {
	fmt.Println("TASLAK: Zaten taslak, reddedilemez.")
}

// --- İNCELEME (Moderation) Durumu ---
type ModerationState struct{}

func (s *ModerationState) Write(doc *Document, text string) {
	fmt.Println("İNCELEME: Döküman kilitli, YAZILAMAZ.")
}
func (s *ModerationState) Publish(doc *Document) {
	fmt.Println("İNCELEME: Onaylandı ve yayınlanıyor.")
	// ✨ GEÇİŞ: Durumu 'Published' yap.
	doc.SetState(&PublishedState{})
}
func (s *ModerationState) Reject(doc *Document) {
	fmt.Println("İNCELEME: Reddedildi, taslağa geri dönülüyor.")
	// ✨ GEÇİŞ: Durumu 'Draft' yap.
	doc.SetState(&DraftState{})
}

// --- YAYINLANMIŞ (Published) Durumu ---
type PublishedState struct{}

func (s *PublishedState) Write(doc *Document, text string) {
	fmt.Println("YAYINDA: Döküman kilitli, YAZILAMAZ.")
}
func (s *PublishedState) Publish(doc *Document) {
	fmt.Println("YAYINDA: Zaten yayınlanmış.")
}
func (s *PublishedState) Reject(doc *Document) {
	fmt.Println("YAYINDA: Yayınlanmış döküman reddedilemez.")
}

// --- KULLANIM (Client / main) ---
func main() {
	doc := NewDocument() // Başlangıç durumu: *main.DraftState

	fmt.Println("\n--- 1. Taslak Aşaması ---")
	doc.Write("İlk satır") // İzin verilir
	doc.Reject()           // İzin verilmez
	doc.Publish()          // İzin verilir -> Durum 'Moderation' olur

	fmt.Println("\n--- 2. İnceleme Aşaması ---")
	// 'doc' nesnesi artık 'ModerationState'te,
	// bu yüzden davranışları DEĞİŞTİ.
	doc.Write("Düzeltme") // İzin verilmez
	doc.Publish()         // İzin verilir -> Durum 'Published' olur

	fmt.Println("\n--- 3. Yayınlanmış Aşama ---")
	// 'doc' nesnesi artık 'PublishedState'te
	doc.Write("Ek metin") // İzin verilmez
	doc.Publish()         // İzin verilmez

	fmt.Println("\n--- 4. (Başka bir senaryo) Reddetme ---")
	doc2 := NewDocument()
	doc2.Publish()                 // Draft -> Moderation
	doc2.Reject()                  // Moderation -> Draft (Geri döndü)
	doc2.Write("Düzeltme yapıldı") // Artık izin verilir
}
