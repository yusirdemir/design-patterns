package main

import (
	"fmt"
	"sync"
)

// --- 1. Observer (Gözlemci/Abone) Arayüzü ---
// Kanaldan bildirim almak isteyen herkes
// (User, MobileApp vb.) bunu uygulamalıdır.
type Subscriber interface {
	OnUpdate(channelName string, videoTitle string)
}

// --- 2. Subject (Konu/Yayıncı) Arayüzü ---
// Abone olunabilen ve bildirim gönderebilen nesne (Kanal).
type Channel interface {
	Subscribe(sub Subscriber)
	Unsubscribe(sub Subscriber)
	NotifySubscribers(videoTitle string)
}

// --- 3. Concrete Subject (Somut Konu) ---
// Bu, asıl takip edilen YouTube Kanalıdır.

type YouTubeChannel struct {
	Name string

	// Abone (Observer) listesi
	subscribers map[Subscriber]bool // 'map' kullanmak, abonelikten çıkarmayı kolaylaştırır
	lock        sync.RWMutex        // Eşzamanlılık (concurrency) için
}

func NewYouTubeChannel(name string) *YouTubeChannel {
	return &YouTubeChannel{
		Name:        name,
		subscribers: make(map[Subscriber]bool),
	}
}

// Abone Ekle
func (c *YouTubeChannel) Subscribe(sub Subscriber) {
	c.lock.Lock()
	defer c.lock.Unlock()

	c.subscribers[sub] = true
	fmt.Printf("[KANAL: %s] -> %T abonesi eklendi.\n", c.Name, sub)
}

// Abonelikten Çıkar
func (c *YouTubeChannel) Unsubscribe(sub Subscriber) {
	c.lock.Lock()
	defer c.lock.Unlock()

	delete(c.subscribers, sub)
	fmt.Printf("[KANAL: %s] -> %T abonesi çıkarıldı.\n", c.Name, sub)
}

// ✨ SİHİR BURADA: Abonelere Haber Ver
func (c *YouTubeChannel) NotifySubscribers(videoTitle string) {
	c.lock.RLock()
	defer c.lock.RUnlock()

	fmt.Printf("\n[KANAL: %s] YENİ VİDEO! '%s' yüklendi. %d aboneye haber veriliyor...\n", c.Name, videoTitle, len(c.subscribers))

	// 'Kanal', abonenin 'User' mı 'MobileApp' mi olduğunu BİLMEZ.
	// Sadece 'OnUpdate' metodunu çağırır.
	for sub := range c.subscribers {
		sub.OnUpdate(c.Name, videoTitle)
	}
}

// Kanalın asıl işlevi (Durumu değiştiren)
func (c *YouTubeChannel) UploadVideo(title string) {
	// Video yüklendi...

	// Şimdi abonelere haber ver!
	c.NotifySubscribers(title)
}

// --- 4. Concrete Observers (Somut Gözlemciler/Aboneler) ---

// --- 1. Abone: Kullanıcı ---
type User struct {
	Username string
}

// 'User', 'Subscriber' arayüzünü uygular
func (u *User) OnUpdate(channelName string, videoTitle string) {
	fmt.Printf("  >> [KULLANICI: %s] Bildirim! '%s' kanalı '%s' videosunu yükledi.\n",
		u.Username, channelName, videoTitle)
}

// --- 2. Abone: Mobil Uygulama ---
type MobileApp struct {
	DeviceID string
}

// 'MobileApp' de 'Subscriber' arayüzünü uygular
func (a *MobileApp) OnUpdate(channelName string, videoTitle string) {
	fmt.Printf("  >> [MOBİL PUSH] Cihaz(%s): '%s' kanalından yeni video: '%s'.\n",
		a.DeviceID, channelName, videoTitle)
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Konuyu (Kanalı) oluştur
	goEgitim := NewYouTubeChannel("GoEğitim")

	// 2. Gözlemcileri (Aboneleri) oluştur
	user1 := &User{Username: "ahmet_y"}
	user2 := new(User)
	user2.Username = "zeynep_k"
	app1 := &MobileApp{DeviceID: "iPhone15Pro"}

	// 3. Abonelikleri Başlat
	goEgitim.Subscribe(user1)
	goEgitim.Subscribe(user2)
	goEgitim.Subscribe(app1)

	// 4. Olayı Tetikle! (Yeni video yükle)
	// Bu, 'NotifySubscribers'ı çağıracak ve 3 aboneye de haber gidecek.
	goEgitim.UploadVideo("Go ile Observer Deseni")

	// 5. Bir aboneyi çıkar
	goEgitim.Unsubscribe(user1) // Ahmet abonelikten çıktı

	// 6. Olayı Tekrar Tetikle!
	// Bu kez SADECE Zeynep ve Mobil Uygulamaya haber gidecek.
	goEgitim.UploadVideo("Go ile Kanallar (Channels)")
}
