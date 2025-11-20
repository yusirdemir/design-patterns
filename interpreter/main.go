package main

import "fmt"

// --- 1. Abstract Expression (Soyut İfade) Arayüzü ---
// Ağaçtaki her düğüm (hem sayı hem de işlem)
// bu arayüzü uygulamalıdır.
type Expression interface {
	Interpret() int // "Yorumla" (Hesapla)
}

// --- 2. Terminal Expression (Uç İfade) ---
// Bu, "yaprak"tır (leaf). Başka bir şey içermez.
// Bizim dilimizdeki "Sayı"lar.
type Number struct {
	Value int
}

func (n *Number) Interpret() int {
	// Bir sayının yorumu... kendisidir.
	return n.Value
}

// --- 3. Non-Terminal Expressions (Uç Olmayan İfadeler) ---
// Bunlar "bileşik" (composite) ifadelerdir.
// Diğer ifadeleri (Expression) içerirler.
// Bizim dilimizdeki "Operatörler".

// --- Toplama (+) ---
type Plus struct {
	Left  Expression // Sol taraf (başka bir ifade)
	Right Expression // Sağ taraf (başka bir ifade)
}

func (p *Plus) Interpret() int {
	// Bir toplamanın yorumu:
	// Sol tarafın yorumunu AL + Sağ tarafın yorumunu AL
	return p.Left.Interpret() + p.Right.Interpret()
}

// --- Çıkarma (-) ---
type Minus struct {
	Left  Expression
	Right Expression
}

func (m *Minus) Interpret() int {
	// Bir çıkarmanın yorumu:
	// Sol tarafın yorumunu AL - Sağ tarafın yorumunu AL
	return m.Left.Interpret() - m.Right.Interpret()
}

// --- KULLANIM (Client / main) ---
func main() {
	// Normalde bir "Parser" (Ayrıştırıcı) bu ağacı
	// "(5 + 10) - 3" metninden otomatik oluşturur.
	// Biz şimdi o ağacı elle oluşturacağız:

	// 1. Yaprakları (Sayıları) oluştur
	five := &Number{Value: 5}
	ten := &Number{Value: 10}
	three := &Number{Value: 3}

	// 2. İlk işlemi (5 + 10) oluştur
	// 'plusTree', 'five' ve 'ten'i içeren bir düğümdür
	plusTree := &Plus{
		Left:  five,
		Right: ten,
	}

	// 3. Kök (root) ağacı ( (5 + 10) - 3 ) oluştur
	// 'minusTree', 'plusTree' ve 'three'yi içeren kök düğümdür
	rootExpression := &Minus{
		Left:  plusTree, // <- Diğer ağacı soluna aldı
		Right: three,
	}

	secondExpression := &Plus{
		Left:  plusTree,
		Right: rootExpression,
	}

	fmt.Println(secondExpression.Interpret())

	// 4. YORUMLA!
	// Client'ın (main) tek yapması gereken,
	// en tepedeki (kök) ifadenin 'Interpret()' metodunu çağırmaktır.

	// 'rootExpression.Interpret()' çağrısı,
	// 'plusTree.Interpret()'i, o da
	// 'five.Interpret()' ve 'ten.Interpret()'i tetikleyecektir.

	result := rootExpression.Interpret()

	fmt.Printf("Hesaplama Sonucu: %d\n", result) // 5 + 10 = 15 | 15 - 3 = 12
}
