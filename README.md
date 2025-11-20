# Go ile Tasarım Desenleri: Hızlı Başvuru Kartları


## 🎨 Yaratımsal Desenler (Creational)

Bir nesnenin _nasıl_ ve _ne zaman_ yaratılacağıyla ilgilenen desenlerdir.

| Desen            | Ana Fikir ("Heee, buydu!")                                                               | Analoji / Kilit Nokta                                                                  |
| :--------------- | :--------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------------- |
| **1. Builder**   | Çok fazla ayarı olan karmaşık nesneyi (`.With...()`) adım adım yaratırım.                | **Kendi Pizzanı Yarat:** `.WithHamur().WithPeynir().Build()`                           |
| **2. Factory**   | `switch`'e göre _hangi_ nesneyi yaratacağımı (`new(Paypal)`) gizlerim.                   | **Restoran Kasiyeri:** Sen "Menü 1" dersin, o sana `Hamburger` getirir.                |
| **3. Singleton** | Bir nesneden tüm uygulama boyunca _sadece 1 tane_ olmasını garanti ederim.               | **Ülkenin Başkenti:** Herkes "Başkent" dediğinde aynı yeri gösterir. (Go: `sync.Once`) |
| **4. Prototype** | Yaratması _pahalı/yavaş_ olan bir nesneyi _klonlayarak_ (`.Clone()`) hızlıca çoğaltırım. | **Word Şablonu:** Ana sözleşmeyi (`.dotx`) kopyalayıp yeni müşteri için doldurmak.     |

---

## 🧩 Yapısal Desenler (Structural)

Struct'ların ve arayüzlerin _nasıl bir araya gelerek_ daha büyük ve esnek yapılar oluşturduğuyla ilgilenir.

| Desen             | Ana Fikir ("Heee, buydu!")                                                                                           | Analoji / Kilit Nokta                                                           |
| :---------------- | :------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------------------------ |
| **5. Adapter**    | _Uyumsuz_ iki eski sistemi (arayüzü) _sonradan_ birbirine bağlarım.                                                  | **Priz Çevirici:** ABD fişini (Arayüz 1) Türk prizine (Arayüz 2) uydurur.       |
| **6. Bridge**     | Bir sistemi ("Kumanda" ve "TV") _en baştan_ ayırarak "kombinasyon patlamasını" (3 TV x 3 Kumanda = 9 sınıf) önlerim. | **Kumanda (Ön Yüz) vs. TV (Arka Yüz):** İkisi de ayrı ayrı gelişebilir.         |
| **7. Composite**  | Tekil bir nesneyi (Ürün) ve bir nesne grubunu (Kutu) _aynı_ arayüzle (`GetPrice()`) yönetirim.                       | **Ürün / Kutu:** Kutunun fiyatı, içindeki ürünlerin toplam fiyatıdır.           |
| **8. Decorator**  | Bir nesneyi (`Kahve`) katman katman _sarmalayarak_ (`Süt`, `Şeker`) ona dinamik özellikler eklerim.                  | **Süslü Kahve:** `Şeker( Süt( Kahve ) )`                                        |
| **9. Façade**     | Karmaşık bir alt sistemin (Stok, Ödeme, Kargo) önüne _basit tek bir düğme_ (`SiparişVer()`) koyarım.                 | **Bilgisayarın Güç Düğmesi:** Tek düğme, arkadaki 10 işlemi gizler.             |
| **10. Flyweight** | _Aynı_ olan ağır veriyi (3D Model, Font Stili) _paylaştırarak_ RAM'den (hafızadan) tasarruf ederim.                  | **Word Belgesi:** 1 Milyon 'A' harfi, 1 tane "Arial-12" stilini paylaşır.       |
| **11. Proxy**     | Gerçek nesnenin (Banka Hesabı) _yerine geçen_ bir "Vekil"im (Kredi Kartı). Erişimi kontrol ederim.                   | **Kredi Kartı:** Yetki kontrolü (PIN) veya tembel yükleme (Lazy Loading) yapar. |

---

## 🧠 Davranışsal Desenler (Behavioral)

Nesnelerin birbirleriyle _nasıl iletişim kurduğu_ ve _sorumlulukları nasıl paylaştığı_ ile ilgilenir.

| Desen                   | Ana Fikir ("Heee, buydu!")                                                                                                                     | Analoji / Kilit Nokta                                                                           |
| :---------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------------------------- |
| **12. Chain of Resp.**  | Bir isteği (Masraf), bir zincir (Lider -> Müdür -> Direktör) üzerinde kimin onaylayacağını bilmeden paslarım.                                  | **Masraf Onay Zinciri:** Herkes kendi yetkisine bakar, aşarsa üste atar.                        |
| **13. Command**         | Bir "eylemi" (TV'yi aç) bir _nesneye_ (`TurnOnCommand`) paketlerim.                                                                            | **Restoran Fişi:** Eylemi (Hamburger) sıraya (Queue) veya Geri Al'a (Undo) uygun hale getirir.  |
| **14. Interpreter**     | `5 + 10 - 3` gibi bir metni, nesne ağacına (DFS) dönüştürerek yorumlarım.                                                                      | **Basit Dil Yorumlayıcısı:** (SQL, Matematik). Yavaş ama esnektir.                              |
| **15. Iterator**        | Bir koleksiyonun iç yapısını (`slice`, `map`) gizleyerek gezinmek için `HasNext()` ve `Next()` sağlarım.                                       | **TV Kumandası:** "Kanal İleri" tuşu.                                                           |
| **16. Mediator**        | Nesnelerin (Uçaklar) birbirleriyle konuşmasını yasaklar, _sadece_ "Kule" (Arabulucu) ile konuşmaya zorlarım.                                   | **Hava Trafik Kontrol Kulesi:** Kaosu önler, mantığı merkezileştirir.                           |
| **17. Memento**         | Bir nesnenin o anki "Hatıra"sını (durumunu) alıp, _Geri Al (Undo)_ listesi (Caretaker) için saklarım.                                          | **Oyun Kayıt Noktası (Save Point):** Durumu kaydet ve sonra geri dön.                           |
| **18. Observer**        | Bir nesne (YouTube Kanalı) değiştiğinde, ona "abone" olanlara (Kullanıcılar) otomatik haber veririm.                                           | **YouTube "Abone Ol" Zili:** Yayıncı/Abone (Pub/Sub) modelidir.                                 |
| **19. State**           | Bir nesnenin (Otomat) davranışı, _iç durumu_ (`ParaYok`, `ParaVar`) değiştikçe otomatik olarak değişir.                                        | **Otomat:** `ParaYok` durumunda "Para At" davranışı başkadır, `ParaVar` durumunda başka.        |
| **20. Strategy**        | Bir işin _nasıl_ yapılacağını (Arabayla, Yürüyerek) _dışarıdan_ (istemci tarafından) seçip değiştiririm.                                       | **Google Maps Rotaları:** Aynı `GetRoute()` metodu, farklı stratejilerle farklı sonuçlar verir. |
| **21. Template Method** | Bir algoritmanın _iskeleti_ sabittir (Ev İnşaatı), sadece _bazı adımları_ (Dekorasyon) değiştirilebilir.                                       | **Ev İnşaat Şablonu:** Temel ve çatı aynıdır, iç dekorasyon değişir.                            |
| **22. Visitor**         | _Mevcut_ struct'lara (`Circle`) _dokunmadan_, onlara _yeni_ operasyonları (`AreaVisitor`, `JSONVisitor`) "Ziyaretçi" olarak dışarıdan eklerim. | **Veri (`Circle`) vs. Mantık (`AreaVisitor`):** Kod kirliliğini önler.                          |
