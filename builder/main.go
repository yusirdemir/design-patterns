package main

import (
	"fmt"
	"strings"
)

// --- ÖRNEK 1: Functional Options Deseni (Yapılandırma için İdeal) ---
//
// Senaryo: Bir veritabanı bağlantı struct'ını (DBConfig)
// bir sürü varsayılan (default) ve opsiyonel ayar ile oluşturmak.

// 1. Yapılandırılacak asıl struct
type DBConfig struct {
	Host         string // Zorunlu
	Port         int    // Opsiyonel (varsayılan: 5432)
	User         string // Zorunlu
	Password     string // Zorunlu
	SSLMode      string // Opsiyonel (varsayılan: "disable")
	MaxIdleConns int    // Opsiyonel (varsayılan: 10)
}

// 2. Option (Seçenek) Tipi: DBConfig'i değiştiren bir fonksiyon
type DBOption func(*DBConfig)

// 3. Ana Kurucu (Constructor)
// Zorunlu alanları alır, sonra opsiyonel ayarları uygular.
func NewDBConfig(host, user, password string, options ...DBOption) *DBConfig {
	// 3a. Varsayılan (default) değerleri ayarla
	config := &DBConfig{
		Host:         host,
		User:         user,
		Password:     password,
		Port:         5432,      // Varsayılan
		SSLMode:      "disable", // Varsayılan
		MaxIdleConns: 10,        // Varsayılan
	}

	// 3b. Gelen tüm opsiyonel fonksiyonları çalıştır
	for _, opt := range options {
		opt(config) // config'i değiştirir
	}

	return config
}

// 4. Seçenek (Option) Fonksiyonları (Builder'ın "With..." metotları gibi)
func WithDBPort(port int) DBOption {
	return func(c *DBConfig) {
		c.Port = port
	}
}

func WithSSLMode(mode string) DBOption {
	return func(c *DBConfig) {
		if mode == "" {
			mode = "disable" // Küçük bir doğrulama
		}
		c.SSLMode = mode
	}
}

func WithMaxIdleConns(count int) DBOption {
	return func(c *DBConfig) {
		if count > 0 {
			c.MaxIdleConns = count
		}
	}
}

// --- ÖRNEK 2: Classic Builder Deseni (Karmaşık, Adımlı Oluşturma için İdeal) ---
//
// Senaryo: Adım adım bir SQL sorgusu oluşturmak.
// Burada "Build()" anına kadar geçici bir durum (state) tutmamız gerekiyor.

// 1. Builder Struct'ı (Asıl nesne sadece bir string olacak)
type SQLQueryBuilder struct {
	table        string
	selectCols   []string
	whereClauses []string
	// (orderBy, limit vb. eklenebilir)
}

// 2. Builder için Kurucu
func NewSQLQueryBuilder(table string) *SQLQueryBuilder {
	return &SQLQueryBuilder{
		table: table,
	}
}

// 3. Ayar Metotları (Zincirleme için *SQLQueryBuilder döndürür)
func (qb *SQLQueryBuilder) Select(cols ...string) *SQLQueryBuilder {
	qb.selectCols = append(qb.selectCols, cols...)
	return qb // Zincirleme
}

func (qb *SQLQueryBuilder) Where(clause string) *SQLQueryBuilder {
	qb.whereClauses = append(qb.whereClauses, clause)
	return qb // Zincirleme
}

// 4. Final "Build" Metodu
// Builder'daki tüm parçaları birleştirip nihai ürünü (string) oluşturur.
func (qb *SQLQueryBuilder) Build() string {
	var selectStr string
	if len(qb.selectCols) == 0 {
		selectStr = "SELECT *" // Varsayılan
	} else {
		selectStr = fmt.Sprintf("SELECT %s", strings.Join(qb.selectCols, ", "))
	}

	fromStr := fmt.Sprintf("FROM %s", qb.table)

	var whereStr string
	if len(qb.whereClauses) > 0 {
		whereStr = fmt.Sprintf("WHERE %s", strings.Join(qb.whereClauses, " AND "))
	}

	// Boşlukları yönetmek için birleştir
	queryParts := []string{selectStr, fromStr, whereStr}
	finalQuery := ""
	for _, part := range queryParts {
		if part != "" {
			finalQuery += part + " "
		}
	}
	return strings.TrimSpace(finalQuery)
}

// --- KULLANIM ---

func main() {
	fmt.Println("--- Örnek 1: Functional Options Kullanımı ---")

	// Sadece zorunlu alanlar, kalanı varsayılan
	db1 := NewDBConfig("localhost", "admin", "pass123")
	fmt.Printf("DB 1 (Varsayılan): %+v\n", db1)

	// Bazı ayarları değiştirelim
	db2 := NewDBConfig(
		"prod.db.com", "prod_user", "S3cr3t!",
		WithDBPort(5433),
		WithSSLMode("require"),
		WithMaxIdleConns(50),
	)
	fmt.Printf("DB 2 (Özelleştirilmiş): %+v\n", db2)

	fmt.Println("\n--- Örnek 2: Classic Builder Kullanımı ---")

	// Karmaşık bir sorgu oluşturalım
	query1 := NewSQLQueryBuilder("users").
		Select("id", "name", "email").
		Where("age > 30").
		Where("status = 'active'").
		Build()

	fmt.Println("Query 1:", query1)

	// Sadece WHERE kullanalım (SELECT varsayılan '*' olacak)
	query2 := NewSQLQueryBuilder("logs").
		Where("level = 'ERROR'").
		Build()

	fmt.Println("Query 2:", query2)
}
