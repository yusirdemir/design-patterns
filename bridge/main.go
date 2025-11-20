package main

import "fmt"

// --- 1. UYGULAMA (Implementation) Hiyerarşisi ---
//
// Bu, "arkada" işi yapan kısımdır.
// Go'da bu neredeyse her zaman bir ARAYÜZ (Interface) olur.
type Device interface {
	TurnOn()
	TurnOff()
	SetVolume(percent int)
	GetVolume() int
}

// --- 2. SOMUT UYGULAMALAR (Concrete Implementations) ---
//
// Arayüzü uygulayan asıl cihazlar.
// Bu 'Device'ları istediğimiz kadar çoğaltabiliriz (LgTV, Radio...).

type SonyTV struct {
	volume int
	on     bool
}

func (s *SonyTV) TurnOn() {
	s.on = true
	fmt.Println("Sony TV: Açıldı")
}
func (s *SonyTV) TurnOff() {
	s.on = false
	fmt.Println("Sony TV: Kapandı")
}
func (s *SonyTV) SetVolume(percent int) {
	s.volume = percent
	fmt.Printf("Sony TV: Ses %d olarak ayarlandı\n", s.volume)
}
func (s *SonyTV) GetVolume() int { return s.volume }

type SamsungTV struct {
	currentVolume int
	isPoweredOn   bool
}

func (s *SamsungTV) TurnOn() {
	s.isPoweredOn = true
	fmt.Println("Samsung TV: Açıldı")
}
func (s *SamsungTV) TurnOff() {
	s.isPoweredOn = false
	fmt.Println("Samsung TV: Kapandı")
}
func (s *SamsungTV) SetVolume(percent int) {
	s.currentVolume = percent
	fmt.Printf("Samsung TV: Ses %d olarak ayarlandı\n", s.currentVolume)
}
func (s *SamsungTV) GetVolume() int { return s.currentVolume }

// --- 3. SOYUTLAMA (Abstraction) Hiyerarşisi ---
//
// Bu, "önde" kullanıcının gördüğü kısımdır (Kumanda).
// DİKKAT: İçinde 'Device' arayüzünü tutar.
// İşte 'Bridge' (Köprü) tam olarak bu 'device' alanıdır.
type RemoteControl struct {
	device Device // <-- KÖPRÜ (THE BRIDGE)
}

// Kurucu (Constructor), kumandayı bir cihaza "bağlar".
func NewRemoteControl(d Device) *RemoteControl {
	return &RemoteControl{device: d}
}

// Kumandanın metodları, kullanıcının 'Device'ın
// karmaşasını bilmesini engeller. Sadece 'device'ı çağırır.
func (r *RemoteControl) PowerOn() {
	r.device.TurnOn()
}
func (r *RemoteControl) PowerOff() {
	r.device.TurnOff()
}
func (r *RemoteControl) VolumeUp() {
	current := r.device.GetVolume()
	r.device.SetVolume(current + 10)
}

// --- 4. GELİŞTİRİLMİŞ SOYUTLAMA (Refined Abstraction) ---
//
// Artık 'RemoteControl'u genişleten yeni kumandalar
// yapabiliriz, TV'lere dokunmadan.
type AdvancedRemote struct {
	RemoteControl // 'RemoteControl'u gömüyoruz (Embedding)
}

func NewAdvancedRemote(d Device) *AdvancedRemote {
	return &AdvancedRemote{
		RemoteControl: RemoteControl{device: d},
	}
}

// Yeni bir özellik ekleyelim: Mute
func (ar *AdvancedRemote) Mute() {
	fmt.Println("Advanced Remote: Sesi Kapat (Mute)")
	ar.device.SetVolume(0)
}

// --- KULLANIM ---
func main() {
	// 1. Cihazları (Uygulamaları) oluştur
	sony := &SonyTV{}
	samsung := &SamsungTV{}

	fmt.Println("--- Basit Kumanda (Sony) Testi ---")
	// 2. Basit kumandayı oluştur ve Sony'ye BAĞLA (Köprüle)
	remote := NewRemoteControl(sony)
	remote.PowerOn()
	remote.VolumeUp()
	remote.PowerOff()

	fmt.Println("\n--- Gelişmiş Kumanda (Samsung) Testi ---")
	// 3. Gelişmiş kumandayı oluştur ve Samsung'a BAĞLA
	advRemote := NewAdvancedRemote(samsung)
	advRemote.PowerOn()
	advRemote.VolumeUp()
	advRemote.Mute() // <-- Yeni özellik
	advRemote.PowerOff()

	fmt.Println("\n--- Köprüyü Değiştirme (Dinamik) ---")
	// 4. Gelişmiş kumandayı şimdi de Sony'ye bağlayalım.
	// Cihazı (uygulamayı) değiştirmek çok kolay!
	advRemote.device = sony
	advRemote.PowerOn()
	advRemote.Mute()
}
