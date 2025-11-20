package main

import (
	"fmt"
	"strings"
)

// --- 1. Memento (Hatıra) ---
// Bu, "kayıt" (snapshot) nesnesidir.
// Originator'ın (Editor) durumunu saklar.
type Memento struct {
	// Go'da gerçek 'private' olmadığı için,
	// bu struct'ın alanlarının sadece Originator
	// tarafından bilinmesi gerektiğini varsayarız.
	savedState string
}

func (m *Memento) GetState() string {
	return m.savedState
}

// --- 2. Originator (Kaynak) ---
// Bu, durumu kaydedilecek ve geri yüklenecek olan
// asıl nesnedir (örn: Metin Editörü).
type Editor struct {
	content string // Anlık (değişken) durum
}

// (Editörün normal işlevleri)
func (e *Editor) Write(text string) {
	e.content += text
	fmt.Printf("EDİTÖR: '%s'\n", e.content)
}

// ✨ Kaydetme işlemi
// Kendi anlık durumunu yeni bir Memento nesnesine kopyalar.
func (e *Editor) Save() *Memento {
	fmt.Println("EDİTÖR: Durum kaydediliyor...")
	return &Memento{savedState: e.content}
}

// ✨ Geri Yükleme işlemi
// Bir Memento alır ve kendi durumunu o Memento'ya
// göre günceller.
func (e *Editor) Restore(m *Memento) {
	if m == nil {
		return
	}
	e.content = m.savedState
	fmt.Printf("EDİTÖR: Durum geri yüklendi: '%s'\n", e.content)
}

// --- 3. Caretaker (Bakıcı) ---
// Bu, Memento'ları (kayıtları) tutan "Geçmiş" listesidir.
// ÖNEMLİ: Memento'nun 'savedState' alanına ASLA dokunmaz.
// Onun için Memento bir "kara kutu"dur.
type History struct {
	// Memento'ları bir yığın (stack) olarak tutar
	mementos []*Memento
}

// Caretaker (History), bir Memento'yu yığına ekler.
func (h *History) Push(m *Memento) {
	fmt.Println("GEÇMİŞ: Kayıt yığına eklendi.")
	h.mementos = append(h.mementos, m)
}

// Caretaker (History), son Memento'yu yığından çıkarır ve döndürür.
func (h *History) Pop() *Memento {
	if len(h.mementos) == 0 {
		fmt.Println("GEÇMİŞ: Boş, geri alınacak bir şey yok.")
		return nil
	}

	// Son elemanı (LIFO - Son Giren İlk Çıkar) al
	lastIndex := len(h.mementos) - 1
	memento := h.mementos[lastIndex]

	// Yığından (stack) çıkar
	h.mementos = h.mementos[:lastIndex]

	fmt.Println("GEÇMİŞ: Son kayıt yığından alındı.")
	return memento
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Aktörleri oluştur
	editor := &Editor{}
	history := &History{}

	fmt.Println("--- 1. Değişiklik ---")
	// 2. İlk değişikliği yap ve kaydet
	editor.Write("Merhaba, ")
	history.Push(editor.Save()) // 'Merhaba, ' kaydedildi

	fmt.Println(strings.Repeat("-", 20))

	fmt.Println("--- 2. Değişiklik ---")
	// 3. İkinci değişikliği yap ve kaydet
	editor.Write("bu ")
	history.Push(editor.Save()) // 'Merhaba, bu ' kaydedildi

	fmt.Println(strings.Repeat("-", 20))

	fmt.Println("--- 3. Değişiklik (Hatalı) ---")
	// 4. Üçüncü değişikliği yap (bunu beğenmeyeceğiz ve kaydetmeyeceğiz)
	editor.Write("bir HATALI YAZI.")

	fmt.Println(strings.Repeat("-", 20))

	// 'editor' şu anda: "Merhaba, bu bir HATALI YAZI."

	fmt.Println("--- GERİ AL (UNDO) ---")
	// 5. 'history.Pop()' son kaydı ('Merhaba, bu ') alır
	// ve 'editor.Restore()' ile editörün durumunu ona geri çeker.
	editor.Restore(history.Pop())
	// 'editor' şimdi: "Merhaba, bu "

	fmt.Println(strings.Repeat("-", 20))

	fmt.Println("--- GERİ AL (UNDO) ---")
	// 6. Bir daha geri al
	editor.Restore(history.Pop())
	// 'editor' şimdi: "Merhaba, "

	fmt.Println(strings.Repeat("-", 20))

	fmt.Println("--- GERİ AL (UNDO) ---")
	editor.Restore(history.Pop()) // Geçmiş boş
}
