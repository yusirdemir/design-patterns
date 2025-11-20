package main

import (
	"fmt"
	"sync"
	"time"
)

// --- 1. Komut (Command) Arayüzü ---
// Arka planda çalıştırılabilecek her "görev" (Job)
// bu arayüzü uygulamalıdır.
type Command interface {
	Execute()
}

// --- 2. Alıcılar (Receivers) ---
// Bunlar asıl işi yapan, (genellikle yavaş olan) servislerdir.
type EmailService struct{}

func (s *EmailService) SendEmail(to, body string) {
	fmt.Printf("...E-POSTA GÖNDERİLİYOR (Yavaş İşlem): '%s' adresine...\n", to)
	time.Sleep(2 * time.Second) // Yavaşlığı simüle et
	fmt.Printf("...[OK] E-posta gönderildi: '%s'\n", body)
}

type AnalyticsService struct{}

func (s *AnalyticsService) LogEvent(event string) {
	fmt.Println("...ANALİZ LOGLANIYOR (Yavaş İşlem)...")
	time.Sleep(1 * time.Second) // Yavaşlığı simüle et
	fmt.Println("...[OK] Analiz loglandı:", event)
}

// --- 3. Somut Komutlar (Concrete Commands) ---
// Bu nesneler, Alıcı'yı ve o alıcı için gereken
// tüm bilgiyi (parametreleri) içinde saklar.

// --- E-posta Gönderme Komutu ---
type EmailJob struct {
	// Alıcıya olan referans
	service *EmailService

	// Komutun çalışması için gereken veri
	To   string
	Body string
}

func (j *EmailJob) Execute() {
	// Komutun görevi, alıcıya doğru metodu çağırmaktır.
	j.service.SendEmail(j.To, j.Body)
}

// --- Analiz Loglama Komutu ---
type AnalyticsJob struct {
	service *AnalyticsService
	Event   string
}

func (j *AnalyticsJob) Execute() {
	j.service.LogEvent(j.Event)
}

// --- 4. Çağırıcı (Invoker) ---
// Bu, arka planda çalışan "Görev Yöneticisi"dir (Worker).
// Komutları (görevleri) bir kuyruktan (channel) alır.
type Worker struct {
	jobQueue chan Command // Komutların atıldığı kuyruk
	wg       *sync.WaitGroup
}

func NewWorker(wg *sync.WaitGroup) *Worker {
	return &Worker{
		jobQueue: make(chan Command, 10), // 10 kapasiteli bir kuyruk
		wg:       wg,
	}
}

// (Arka plan Goroutine'ini başlatır)
func (w *Worker) Start() {
	go func() {
		// Kuyruğu (channel) dinle
		for job := range w.jobQueue {
			// ÇAĞIRICI (Worker) elindekinin 'EmailJob' mu
			// 'AnalyticsJob' mu olduğunu BİLMEZ.
			// Sadece 'Execute()' metodunu çağırır.
			job.Execute()
			w.wg.Done() // Bekleme grubuna görevin bittiğini söyle
		}
	}()
}

// (Client bu metodu çağırarak kuyruğa HIZLICA görev atar)
func (w *Worker) Submit(job Command) {
	fmt.Printf("[HIZLI İŞLEM] '%T' görevi kuyruğa eklendi.\n", job)
	w.wg.Add(1) // Yeni bir görev ekleniyor, sayacı artır
	w.jobQueue <- job
}

func (w *Worker) Stop() {
	close(w.jobQueue)
}

// --- 5. KULLANIM (Client / main) ---
func main() {
	// 1. Alıcıları (Servisleri) oluştur
	emailSvc := &EmailService{}
	analyticsSvc := &AnalyticsService{}

	// 2. Çağırıcı'yı (Worker) oluştur ve arka planda başlat
	var wg sync.WaitGroup
	worker := NewWorker(&wg)
	worker.Start()

	fmt.Println("--- Web İsteği (Kullanıcı Kaydı) Başladı (HIZLI) ---")
	// (Kullanıcı kaydı tamamlandı...)

	// 3. Komutları oluştur ve kuyruğa HIZLICA gönder
	// Client (web isteği), bu komutları sadece 'worker'a
	// "gönderir" ve kendi işine (kullanıcıya yanıt dönme) devam eder.

	// E-posta komutu
	emailCmd := &EmailJob{
		service: emailSvc,
		To:      "yeni_kullanici@mail.com",
		Body:    "Hoş geldiniz!",
	}
	worker.Submit(emailCmd) // <- 1. Komut Gönderildi

	// Analiz komutu
	analyticsCmd := &AnalyticsJob{
		service: analyticsSvc,
		Event:   "kullanici_kayit_tamamlandi",
	}
	worker.Submit(analyticsCmd) // <- 2. Komut Gönderildi
	worker.Stop()

	fmt.Println("--- Web İsteği Bitti (Kullanıcıya 'Başarılı' dendi) ---")
	fmt.Println("\n...Arka plan görevleri çalışıyor...")

	// 4. Arka plandaki tüm görevlerin bitmesini bekle
	wg.Wait()
	fmt.Println("\n--- Tüm arka plan görevleri tamamlandı. ---")
}
