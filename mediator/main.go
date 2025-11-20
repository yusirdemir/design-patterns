package main

import "fmt"

// --- 1. Arabulucu (Mediator) Arayüzü ---
// Arabulucu, nesnelerden (lambalardan) gelen
// bildirimleri (notify) alacak.
type Mediator interface {
	Notify(sender *Light, event string)
}

// --- 2. Nesne (Colleague) ---
// 'Light', artık diğer lambaları BİLMİYOR.
// Sadece 'mediator'ü biliyor.
type Light struct {
	Name     string
	IsOn     bool
	mediator Mediator // <- Sadece arabulucuyu bilir
}

func NewLight(name string, m Mediator) *Light {
	return &Light{
		Name:     name,
		mediator: m,
	}
}

// Lamba yandığında, artık 'otherLight'ı kapatmaya
// ÇALIŞMAZ. Sadece arabulucuya "Ben yandım" diye haber verir.
func (l *Light) TurnOn() {
	l.IsOn = true
	fmt.Printf("IŞIK YANDI: %s\n", l.Name)
	// Arabulucuya haber ver
	l.mediator.Notify(l, "on")
}

func (l *Light) TurnOff() {
	l.IsOn = false
	fmt.Printf("IŞIK SÖNDÜ: %s\n", l.Name)
	l.mediator.Notify(l, "off")
}

// --- 3. Somut Arabulucu (Concrete Mediator) ---
// Bu, tüm "iş mantığını" bilen Kuledir (ATC).
// Hangi lamba yandığında ne olacağına o karar verir.
type RoomMediator struct {
	// Arabulucu, yönettiği tüm nesneleri bilir
	KitchenLight    *Light
	LivingRoomLight *Light
}

func NewRoomMediator() *RoomMediator {
	return &RoomMediator{}
}

// ✨ SİHİR BURADA ✨
// Arabulucunun 'Notify' metodu, tüm mantığı merkezileştirir.
func (m *RoomMediator) Notify(sender *Light, event string) {
	// Kural: "Eğer SALON lambası yandıysa, MUTFAK lambasını söndür."
	if sender == m.LivingRoomLight && event == "on" {
		if m.KitchenLight.IsOn {
			fmt.Println("[ARABULUCU]: Salon yandı, Mutfak söndürülüyor...")
			m.KitchenLight.TurnOff()
		}
	}

	// Kural: "Eğer MUTFAK lambası yandıysa, SALON lambasını söndür."
	if sender == m.KitchenLight && event == "on" {
		if m.LivingRoomLight.IsOn {
			fmt.Println("[ARABULUCU]: Mutfak yandı, Salon söndürülüyor...")
			m.LivingRoomLight.TurnOff()
		}
	}
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Arabulucuyu (Kuleyi) oluştur
	mediator := NewRoomMediator()

	// 2. Nesneleri (Lambaları) oluştur ve onlara ARABULUCUYU göster.
	// Lambaların birbirine referansı YOK.
	kitchen := NewLight("Mutfak", mediator)
	livingRoom := NewLight("Salon", mediator)

	// 3. Arabulucuya hangi lambaları yöneteceğini söyle
	// (Bu, Kule'nin uçakları radarına eklemesi gibidir)
	mediator.KitchenLight = kitchen
	mediator.LivingRoomLight = livingRoom

	fmt.Println("--- Simülasyon Başlıyor ---")

	// 4. Client (main) sadece lambaları açar.
	// Arka plandaki mantığı Arabulucu halleder.
	livingRoom.TurnOn()

	fmt.Println("---")

	// Mutfak yanınca, arabulucu salonu söndürecek
	kitchen.TurnOn()
}
