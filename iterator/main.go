package main

import "fmt"

// --- 1. Arayüzler ---

// 'Iterator' arayüzü, gezinme metotlarını tanımlar.
type Iterator interface {
	HasNext() bool // Sırada eleman var mı?
	Next() *User   // Sıradaki elemanı getir
}

// 'Collection' (Koleksiyon) arayüzü,
// bir yineleyici yaratma metodu tanımlar.
type Collection interface {
	CreateIterator() Iterator
}

// --- 2. Somut Koleksiyon (Concrete Collection) ---

type User struct {
	Name string
}

// 'UserCollection', 'Collection' arayüzünü uygular.
// DİKKAT: 'users' alanı 'private' (küçük harfli).
// Dışarıdan kimse buna DOKUNAMAZ.
type UserCollection struct {
	users []*User
}

// Bu metot, bu koleksiyona özel bir
// 'UserIterator' oluşturur ve döndürür.
func (c *UserCollection) CreateIterator() Iterator {
	return &UserIterator{
		collection: c,
		index:      0,
	}
}

// (Koleksiyona veri eklemek için yardımcı metot)
func (c *UserCollection) Add(user *User) {
	c.users = append(c.users, user)
}

// --- 3. Somut Yineleyici (Concrete Iterator) ---

// 'UserIterator', 'Iterator' arayüzünü uygular.
// Gezinmenin "durumunu" (state) (örn: 'index') tutar.
type UserIterator struct {
	collection *UserCollection // Hangi koleksiyonda gezindiği
	index      int             // Şu anki pozisyon
}

// 'HasNext', koleksiyonun sonuna gelip gelmediğimizi kontrol eder.
func (it *UserIterator) HasNext() bool {
	// 'index', koleksiyondaki toplam eleman sayısından küçükse,
	// demek ki sırada eleman var.
	return it.index < len(it.collection.users)
}

// 'Next', sıradaki elemanı döndürür ve 'index'i bir artırır.
func (it *UserIterator) Next() *User {
	if it.HasNext() {
		user := it.collection.users[it.index]
		it.index++ // Bir sonrakine geç
		return user
	}
	return nil // Sona gelindi
}

// --- KULLANIM (Client / main) ---
func main() {
	// 1. Koleksiyonu oluştur
	user1 := &User{Name: "Ahmet"}
	user2 := &User{Name: "Zeynep"}

	collection := &UserCollection{}
	collection.Add(user1)
	collection.Add(user2)

	// 2. İstemci (main) koleksiyondan bir 'Yineleyici' ister.
	// DİKKAT: 'main' fonksiyonu, 'UserCollection'ın içinde
	// 'users' adında bir 'slice' olduğunu BİLMİYOR.
	iterator := collection.CreateIterator()

	// 3. 'main' SADECE 'HasNext' ve 'Next' metotlarını kullanır.
	// Bu 'for' döngüsü, 'range'in yaptığı işin elle yapılmış halidir.

	fmt.Println("Kullanıcılar (Iterator ile):")
	for iterator.HasNext() {
		user := iterator.Next()
		fmt.Printf("- %s\n", user.Name)
	}

	// Bu sayede, yarın 'UserCollection' iç yapısını
	// 'slice'tan 'map'e veya 'linked list'e çevirse bile,
	// 'UserIterator'ın iç mantığı değişir ama
	// bu 'main' fonksiyonu ASLA DEĞİŞMEZ.
}
