# 💡 SOLID Prensipleri: Akılda Kalıcı Özet

SOLID, bakımı kolay, esnek ve anlaşılır yazılımlar oluşturmak için kullanılan 5 temel tasarım prensibinin kısaltmasıdır.

---

### S - Tek Sorumluluk Prensibi 🎯

**(Single Responsibility Principle)**

- **Analoji (İsviçre Çakısı):** \* **Kötü:** Hem testere, hem fener, hem de MP3 çalar olan bir çakı. Fenerin pili bittiğinde, tüm aleti (MP3 çalar dahil) tamire göndermen gerekir.
  - **İyi:** Ayrı ayrı `Testere`, `Fener`, `MP3 Çalar`. Biri bozulursa, sadece onu değiştirirsin.
- **Go'daki Yeri:** `User` (kullanıcı) struct'ı _sadece_ kullanıcı verisini tutmalı. Veritabanına kaydetme işini (`UserRepository`) veya e-posta gönderme işini (`EmailService`) _yapmamalıdır_.

---

### O - Açık/Kapalı Prensibi 🚪

**(Open/Closed Principle)**

- **Analoji (Prize Takmak):**
  - **Kötü:** Yeni bir lamba (yeni özellik) için duvarı kırıp (mevcut kodu değiştirip) yeni kablo çekmek.
  - **İyi:** Evin duvarında hazır bir `Priz` (arayüz/interface) olması. Yeni lambayı (yeni özellik) sadece o prize takarak sistemi genişletmek.
- **Go'daki Yeri:** Bir `switch paymentType { ... }` bloğunu _değiştirmek_ yerine, `PaymentStrategy` arayüzünü uygulayan _yeni_ bir `CryptoStrategy` struct'ı eklemek.

---

### L - Liskov Yerine Geçme Prensibi 🔋

**(Liskov Substitution Principle)**

- **Analoji (Piller):**
  - **İstemci:** `Oyuncak Araba`. İçine `AA_Pil` (Arayüz) takılmasını bekler.
  - **Arayüz Kuralı:** `AA_Pil` 1.5 Volt güç verir.
  - **Struct 1 (Doğru):** `Duracell` (1.5V verir). Arabaya takarsın, **çalışır**.
  - **Struct 2 (Doğru):** `Energizer` (1.5V verir). Arabaya takarsın, **çalışır**.
  - **Struct 3 (YANLIŞ - Liskov İhlali):** `SahtePil`. Şekli `AA_Pil` gibidir ama 1.5V yerine **9 Volt** verir (Arayüzün _davranış_ kuralını bozar). Arabaya takarsın, motoru **yanar** (Kod patlar).
- **Go'daki Yeri:** `io.Reader` bekleyen bir kod, `bytes.Buffer` veya `net.Conn` (ağ bağlantısı) aldığını umursamaz; ikisi de _beklendiği gibi_ (sadece okuyarak) çalışır ve "diski formatlamaz".

---

### I - Arayüz Ayrıştırma Prensibi 🥢

**(Interface Segregation Principle)**

- **Analoji (İşçi):**
  - **Kötü (Şişman Arayüz):** Bir `Insan` arayüzü düşün: `YemekYe()`, `Uyu()`, `KodYaz()`, `ArabaSur()`.
  - **Problem:** `Asci` (Aşçı) struct'ı `Insan` arayüzünü uyguladığında, `ArabaSur()` ve `KodYaz()` metotlarına da sahip olmak _zorundadır_ (belki de boş metotlar olarak). Bu anlamsızdır.
  - **İyi (Küçük Arayüzler):** `YemekYiyen`, `Uyuyan`, `Programci`, `Sofor` gibi küçük arayüzler yap. `Asci` sadece `YemekYiyen` ve `Uyuyan`ı uygular.
- **Go'daki Yeri:** Go'nun `io.Reader`, `io.Writer`, `io.Closer` gibi küçük, amaca yönelik arayüzleri bu prensibin zirvesidir.

---

### D - Bağımlılık Tersine Çevirme Prensibi 🔌

**(Dependency Inversion Principle)**

- **Analoji (Patron ve İşçi):**
  - **Kötü:** Patron (`main`), "Ahmet" (`Paypal` struct'ı) olmadan iş yapamaz. `main.go` dosyasında `import "paypal"` yazar. Ahmet işten ayrılırsa (Paypal API değişirse) Patronun (main) tüm işi durur.
  - **İyi (Tersine Çevirme):** Patron (`main`), sadece `OdemeAlabilen` (Arayüz) diye bir "iş tanımı" bilir. `main.go` `paypal`'ı _bilmez_.
  - Ahmet (`Paypal`) gelir ve "Ben bu iş tanımına (`OdemeAlabilen`) uyuyorum" der.
  - Patron (`main`), bu `Ahmet` (Paypal) nesnesini dışarıdan (Dependency Injection) alır ve onunla `OdemeAlabilen` arayüzü üzerinden konuşur. Ahmet giderse, "Zeynep" (`Stripe`) gelir ve patronun haberi bile olmaz.
- **Go'daki Yeri:** Üst seviye iş mantığı (`main`), alt seviye detaylara (`PaypalGateway`) değil, soyutlamalara (`PaymentGateway`) bağlıdır.
