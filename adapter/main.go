package main

import (
	"fmt"
	"strings"
)

// --- 1. HEDEF ARAYÜZ (Yeni ve Temiz) ---
//
// Bizim 'main' (client) kodumuzun çalışmak istediği
// modern arayüz budur.
type MediaPlayer interface {
	Play(medyaAdi string)
}

// --- 2. UYUMSUZ STRUCT (Eski Sistem / Adaptee) ---
//
// Değiştiremediğimiz veya dış bir kütüphaneden gelen
// eski struct.
type LegacyAudioPlayer struct {
	// Bu struct'ın kendi karmaşık ayarları olabilir...
}

// DİKKAT: Bu metod, 'MediaPlayer' arayüzü ile UYUMLU DEĞİL.
// Hem adı farklı, hem de iki parametre alıyor.
func (l *LegacyAudioPlayer) PlayAudio(parcaIsmi string, format string) {
	fmt.Printf("ESKİ SİSTEM: '%s' formatında '%s' parçası çalınıyor.\n", format, parcaIsmi)
}

// --- 3. ADAPTER STRUCT (Çevirici) ---
//
// Bu, iki dünya arasında köprü kuran çeviricidir.
type AudioAdapter struct {
	// İçinde, uyumsuz olan eski oynatıcıyı saklar (sarmalar).
	legacyPlayer *LegacyAudioPlayer
}

// Adapter için kurucu (Constructor)
func NewAudioAdapter(player *LegacyAudioPlayer) *AudioAdapter {
	return &AudioAdapter{legacyPlayer: player}
}

// ✨ SİHİR BURADA: Adapter, bizim YENİ 'MediaPlayer' arayüzümüzü UYGULAR.
func (a *AudioAdapter) Play(medyaAdi string) {
	// Adapter'ın görevi "çeviri" yapmaktır.
	// Yeni 'Play' metoduna gelen tek 'medyaAdi' string'ini alır
	// ve onu eski 'PlayAudio'nun istediği formata (iki string) böler.

	fmt.Println("ADAPTER: Yeni 'Play' çağrısını eski 'PlayAudio' formatına çeviriyor...")

	// Çeviri Kuralı (Örnek): Dosya adını '.'ya göre ayır.
	// (örn: "sarki.mp3" -> "sarki" ve "mp3")
	parcaIsmi := medyaAdi
	format := "unknown" // Varsayılan

	if strings.Contains(medyaAdi, ".") {
		parts := strings.SplitN(medyaAdi, ".", 2)
		parcaIsmi = parts[0]
		format = parts[1]
	}

	// Çevrilmiş veriyi, sardığı (wrapped) eski oynatıcıya gönderir.
	a.legacyPlayer.PlayAudio(parcaIsmi, format)
}

// --- 4. KULLANICI KOD (Client) ---
//
// Bu fonksiyon, SADECE 'MediaPlayer' arayüzünü bilir.
// 'LegacyAudioPlayer'ın varlığından haberi yoktur.
func Calistir(player MediaPlayer, medya string) {
	fmt.Println("\n>>> Müzik Çalar Başlatılıyor...")
	player.Play(medya)
	fmt.Println(">>> Müzik Çalar Kapatılıyor...")
}

// --- 5. MAIN ---
func main() {
	// 1. Uyumsuz olan eski nesneyi oluştur.
	legacyPlayer := &LegacyAudioPlayer{}

	// 2. Eski nesneyi, onu "çevirecek" olan Adapter ile sar.
	adapter := NewAudioAdapter(legacyPlayer)

	// 3. 'Calistir' fonksiyonu 'legacyPlayer'ı kabul ETMEZ,
	//    ama 'adapter'ı mutlu bir şekilde kabul EDER,
	//    çünkü 'adapter', 'MediaPlayer' arayüzünü uygular.
	Calistir(adapter, "harika_sarki.mp3")

	// 4. Başka bir uyumsuz formatı deneyelim (WAV)
	// Client (main) kodu hiç değişmeden çalışır.
	Calistir(adapter, "kayit_001.wav")

	// 5. Formatı olmayan bir dosya (Adapter'ın kuralı 'unknown' diyecek)
	Calistir(adapter, "sadece_isim")
}
