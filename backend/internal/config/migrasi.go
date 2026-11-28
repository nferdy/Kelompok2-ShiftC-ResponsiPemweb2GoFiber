package config

import (
	"log"

	"lab-api/internal/model"

	"golang.org/x/crypto/bcrypt"
)

func Migrasi() {
	err := DB.AutoMigrate(
		&model.Pengguna{},
		&model.Kategori{},
		&model.Alat{},
		&model.Peminjaman{},
	)
	if err != nil {
		log.Fatal("Gagal menjalankan migrasi: ", err)
	}
	log.Println("Migrasi basis data selesai")
}

func DataAwal() {
	var jumlahUser int64
	DB.Model(&model.Pengguna{}).Count(&jumlahUser)
	if jumlahUser == 0 {
		hashAdmin, _ := bcrypt.GenerateFromPassword([]byte("admin12345"), bcrypt.DefaultCost)
		hashMhs, _ := bcrypt.GenerateFromPassword([]byte("mhs12345"), bcrypt.DefaultCost)

		penggunaAwal := []model.Pengguna{
			{
				Nama:      "Admin Laboratorium",
				Nim:       "ADM001",
				Email:     "admin@lab.unsoed.ac.id",
				KataSandi: string(hashAdmin),
				Peran:     "admin",
			},
			{
				Nama:      "Budi Santoso",
				Nim:       "H1H024001",
				Email:     "budi@mhs.unsoed.ac.id",
				KataSandi: string(hashMhs),
				Peran:     "peminjam",
			},
		}
		DB.Create(&penggunaAwal)
		log.Println("Akun demo admin dan peminjam berhasil dibuat")
	}

	var jumlahKategori int64
	DB.Model(&model.Kategori{}).Count(&jumlahKategori)
	if jumlahKategori == 0 {
		kategoriAwal := []model.Kategori{
			{Nama: "Mikrokontroler & IoT", Deskripsi: "Board Arduino, ESP32, Raspberry Pi, dan sensor"},
			{Nama: "Alat Ukur Elektronik", Deskripsi: "Osiloskop, multimeter digital, dan power supply"},
			{Nama: "Perangkat Jaringan", Deskripsi: "Router Mikrotik, switch manageable, dan crimping tool"},
		}
		DB.Create(&kategoriAwal)

		alatAwal := []model.Alat{
			{KategoriID: 1, KodeAlat: "LAB-IOT-01", NamaAlat: "ESP32 DevKit V1", Stok: 15, Kondisi: "Baik"},
			{KategoriID: 2, KodeAlat: "LAB-UKR-01", NamaAlat: "Multimeter Digital Fluke", Stok: 8, Kondisi: "Baik"},
			{KategoriID: 3, KodeAlat: "LAB-JAR-01", NamaAlat: "Router Mikrotik RB750Gr3", Stok: 6, Kondisi: "Baik"},
		}
		DB.Create(&alatAwal)
		log.Println("Data awal kategori dan alat berhasil dibuat")
	}
}
