package handler

import (
	"errors"
	"strconv"

	"lab-api/internal/config"
	"lab-api/internal/model"
	"lab-api/internal/validasi"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type PermintaanKategori struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Deskripsi string `json:"deskripsi" validate:"max=255"`
}

func DaftarKategori(c fiber.Ctx) error {
	var daftar []model.Kategori
	if err := config.DB.Order("nama ASC").Find(&daftar).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data kategori")
	}
	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   daftar,
	})
}

func DetailKategori(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID kategori harus berupa angka")
	}

	var kategori model.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Kategori tidak ditemukan")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil detail kategori")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   kategori,
	})
}

func BuatKategori(c fiber.Ctx) error {
	var permintaan PermintaanKategori
	if err := c.Bind().Body(&permintaan); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(permintaan); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data kategori tidak valid",
			"galat":  galat,
		})
	}

	kategori := model.Kategori{
		Nama:      permintaan.Nama,
		Deskripsi: permintaan.Deskripsi,
	}

	if err := config.DB.Create(&kategori).Error; err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Nama kategori sudah ada")
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Kategori berhasil ditambahkan",
		"data":   kategori,
	})
}

func PerbaruiKategori(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID kategori harus berupa angka")
	}

	var kategori model.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Kategori tidak ditemukan")
	}

	var permintaan PermintaanKategori
	if err := c.Bind().Body(&permintaan); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(permintaan); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data kategori tidak valid",
			"galat":  galat,
		})
	}

	kategori.Nama = permintaan.Nama
	kategori.Deskripsi = permintaan.Deskripsi

	if err := config.DB.Save(&kategori).Error; err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Gagal memperbarui kategori")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Kategori berhasil diperbarui",
		"data":   kategori,
	})
}

func HapusKategori(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID kategori harus berupa angka")
	}

	var kategori model.Kategori
	if err := config.DB.First(&kategori, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Kategori tidak ditemukan")
	}

	if err := config.DB.Delete(&kategori).Error; err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Kategori tidak dapat dihapus karena masih digunakan alat")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Kategori berhasil dihapus",
	})
}
