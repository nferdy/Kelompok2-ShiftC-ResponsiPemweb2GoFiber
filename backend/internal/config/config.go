package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Konfigurasi struct {
	NamaAplikasi string
	Port         string
	Lingkungan   string
	DbHost       string
	DbPort       string
	DbNama       string
	DbUser       string
	DbSandi      string
	JwtSecret    string
	JwtTtlMenit  int
	CorsOrigins  string
}

func Muat() Konfigurasi {
	_ = godotenv.Load()

	port := ambil("PORT", "")
	if port == "" {
		port = ambil("APP_PORT", "3000")
	}

	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil {
		ttl = 120
	}

	return Konfigurasi{
		NamaAplikasi: ambil("APP_NAME", "API Peminjaman Alat Lab"),
		Port:         port,
		Lingkungan:   ambil("APP_ENV", "local"),
		DbHost:       ambil("DB_HOST", "127.0.0.1"),
		DbPort:       ambil("DB_PORT", "3306"),
		DbNama:       ambil("DB_NAME", "pemweb2_lab"),
		DbUser:       ambil("DB_USER", "root"),
		DbSandi:      ambil("DB_PASS", ""),
		JwtSecret:    ambil("JWT_SECRET", "kunci-rahasia-pengembangan-lokal-jangan-dipakai-produksi"),
		JwtTtlMenit:  ttl,
		CorsOrigins:  ambil("CORS_ORIGINS", "http://localhost:5173"),
	}
}

func ambil(kunci string, bawaan string) string {
	nilai := os.Getenv(kunci)
	if nilai == "" {
		return bawaan
	}
	return nilai
}
