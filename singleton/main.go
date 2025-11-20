package main

import (
	"fmt"
	"sync"
	"time"
)

// --- Singleton Yapmak İstediğimiz Nesne ---
//
// Uygulamamızın ayarlarını tutan ve sadece 1 tane
// olmasını istediğimiz bir struct.
type AppConfig struct {
	LogLevel string
	Version  string
}

// -----------------------------------------------------------------
// --- BÖLÜM 1: YANLIŞ YÖNTEM (Race Condition'a Açık) ---
// -----------------------------------------------------------------

// 1a. Global değişken (Henüz 'nil')
var badInstance *AppConfig

// 1b. YANLIŞ GetInstance fonksiyonu
func GetBadInstance() *AppConfig {
	// 🚨 SORUN: 10 Goroutine aynı anda bu 'if'e girerse,
	// hepsi 'badInstance'ın 'nil' olduğunu GÖRÜR.
	if badInstance == nil {

		// Yarışın (Race) gerçekleşme olasılığını artırmak için
		// kısa bir bekleme ekleyelim.
		time.Sleep(2 * time.Millisecond)

		// 10 Goroutine'in hepsi buraya gelir ve
		// KENDİ NESNELERİNİ oluştururlar.
		badInstance = &AppConfig{
			LogLevel: "DEBUG",
			Version:  "v1.0.0 (BAD)",
		}
		fmt.Println("!!! YANLIŞ: YENİ AppConfig nesnesi oluşturuldu !!!")
	}
	return badInstance
}

// -----------------------------------------------------------------
// --- BÖLÜM 2: DOĞRU YÖNTEM (Go İdiomatik - sync.Once) ---
// -----------------------------------------------------------------

// 2a. Global değişkenler
var goodInstance *AppConfig
var once sync.Once // ✨ Sihirli kilit

// 2b. DOĞRU GetInstance fonksiyonu
func GetGoodInstance() *AppConfig {

	// 'once.Do()' fonksiyonu, içine verilen fonksiyonun
	// (içeride ne kadar beklerse beklesin)
	// SADECE BİR KEZ çalıştırılacağını garanti eder.
	// Diğer tüm goroutine'ler, bu işlem bitene kadar bekler.
	once.Do(func() {
		// Bu kod, 1000 goroutine aynı anda çağırsa bile
		// sadece 1 kez çalışacak.
		fmt.Println(">>> DOĞRU: YENİ AppConfig nesnesi oluşturuluyor (Sadece Bir Kez) <<<")
		time.Sleep(50 * time.Millisecond) // Oluşturmanın yavaş olduğunu simüle et

		goodInstance = &AppConfig{
			LogLevel: "INFO",
			Version:  "v1.0.0 (GOOD)",
		}
	})

	// 'once.Do' bittiğinde, 'goodInstance'ın dolu
	// olduğu garantidir.
	return goodInstance
}

// -----------------------------------------------------------------
// --- BÖLÜM 3: LEARN
// -----------------------------------------------------------------

type GameManager struct {
	id   int
	name string
}

var gameManagerInstance *GameManager
var gameManagerInstanceOnce sync.Once

func GetGameManagerInstance() *GameManager {
	gameManagerInstanceOnce.Do(func() {
		gameManagerInstance = &GameManager{
			id:   1,
			name: "Game",
		}
	})
	return gameManagerInstance
}

// -----------------------------------------------------------------
// --- BÖLÜM 3: TEST (main) ---
// -----------------------------------------------------------------

func main() {
	// 'WaitGroup', tüm goroutine'lerin bitmesini
	// beklememiz için bir sayaçtır.
	var wg sync.WaitGroup

	// --- YANLIŞ Test ---
	fmt.Println("--- 1. YANLIŞ Singleton Testi Başlıyor (Race Condition) ---")
	// 20 goroutine'i aynı anda çalıştır
	for i := 0; i < 20; i++ {
		wg.Add(1) // Sayacı artır
		go func(id int) {
			defer wg.Done() // İş bitince sayacı azalt

			instance := GetBadInstance()
			// Alınan nesnenin hafıza adresini yazdır
			fmt.Printf("[YANLIŞ] Goroutine %d: Nesne adresi -> %p\n", id, instance)
		}(i)
	}
	wg.Wait() // Tüm goroutine'lerin bitmesini bekle
	fmt.Println("--- YANLIŞ Test Bitti ---")

	// --- DOĞRU Test ---
	fmt.Println("\n--- 2. DOĞRU Singleton Testi Başlıyor (sync.Once) ---")
	// 20 goroutine'i aynı anda çalıştır
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			instance := GetGoodInstance()
			// Alınan nesnenin hafıza adresini yazdır
			fmt.Printf("[DOĞRU] Goroutine %d: Nesne adresi -> %p\n", id, instance)
		}(i)
	}
	wg.Wait()
	fmt.Println("--- DOĞRU Test Bitti ---")
}
