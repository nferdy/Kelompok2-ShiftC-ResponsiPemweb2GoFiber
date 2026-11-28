package handler

import (
	"lab-api/internal/auth"
	"lab-api/internal/config"
	"lab-api/internal/model"
	"lab-api/internal/validasi"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
)

type PermintaanRegistrasi struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Nim       string `json:"nim" validate:"required,min=5,max=20"`
	Email     string `json:"email" validate:"required,email,max=100"`
	KataSandi string `json:"kata_sandi" validate:"required,min=8"`
}

type PermintaanLogin struct {
	Email     string `json:"email" validate:"required,email"`
	KataSandi string `json:"kata_sandi" validate:"required"`
}

func Registrasi(c fiber.Ctx) error {
	var permintaan PermintaanRegistrasi
	if err := c.Bind().Body(&permintaan); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(permintaan); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data registrasi tidak valid",
			"galat":  galat,
		})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(permintaan.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memproses kata sandi")
	}

	pengguna := model.Pengguna{
		Nama:      permintaan.Nama,
		Nim:       permintaan.Nim,
		Email:     permintaan.Email,
		KataSandi: string(hash),
		Peran:     "peminjam",
	}

	if err := config.DB.Create(&pengguna).Error; err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Email atau NIM sudah terdaftar")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Registrasi berhasil, silakan login",
		"data":   pengguna,
	})
}

func Login(c fiber.Ctx) error {
	var permintaan PermintaanLogin
	if err := c.Bind().Body(&permintaan); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(permintaan); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data login tidak valid",
			"galat":  galat,
		})
	}

	var pengguna model.Pengguna
	if err := config.DB.Where("email = ?", permintaan.Email).First(&pengguna).Error; err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Email atau kata sandi salah")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pengguna.KataSandi), []byte(permintaan.KataSandi)); err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Email atau kata sandi salah")
	}

	konf := config.Muat()
	token, err := auth.TerbitkanToken(pengguna.ID, pengguna.Peran, konf.JwtSecret, konf.JwtTtlMenit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat token")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Login berhasil",
		"data": fiber.Map{
			"pengguna": pengguna,
			"token":    token,
			"tipe":     "Bearer",
		},
	})
}

func Profil(c fiber.Ctx) error {
	idPengguna := c.Locals("id_pengguna")
	var pengguna model.Pengguna
	if err := config.DB.First(&pengguna, idPengguna).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Pengguna tidak ditemukan")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   pengguna,
	})
}

func Logout(c fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Logout berhasil, hapus token di sisi klien",
	})
}
