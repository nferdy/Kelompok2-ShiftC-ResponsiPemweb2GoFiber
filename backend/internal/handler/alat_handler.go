package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"lab-api/internal/config"
	"lab-api/internal/model"
	"lab-api/internal/validasi"
)

type permintaanAlat struct {
	KategoriID uint   `json:"kategori_id" validate:"required,gte=1"`
	KodeAlat   string `json:"kode_alat" validate:"required,min=3,max=30"`
	NamaAlat   string `json:"nama_alat" validate:"required,min=3,max=120"`
	Stok       int    `json:"stok" validate:"gte=0"`
	Kondisi    string `json:"kondisi" validate:"required,oneof=Baik 'Rusak Ringan' Perbaikan"`
}

func DaftarAlat(c fiber.Ctx) error {
	halaman, _ := strconv.Atoi(c.Query("halaman", "1"))
	perHalaman, _ := strconv.Atoi(c.Query("per_halaman", "10"))
	kategoriID, _ := strconv.Atoi(c.Query("kategori_id", "0"))
	cari := c.Query("cari", "")

	if halaman < 1 {
		halaman = 1
	}
	if perHalaman < 1 || perHalaman > 100 {
		perHalaman = 10
	}

	query := config.DB.Model(&model.Alat{})

	if cari != "" {
		pola := "%" + cari + "%"
		query = query.Where("nama_alat LIKE ? OR kode_alat LIKE ?", pola, pola)
	}
	if kategoriID > 0 {
		query = query.Where("kategori_id = ?", kategoriID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghitung data alat")
	}

	var daftar []model.Alat
	offset := (halaman - 1) * perHalaman
	if err := query.Preload("Kategori").Order("nama_alat ASC").Limit(perHalaman).Offset(offset).Find(&daftar).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data alat")
	}

	totalHalaman := int(total) / perHalaman
	if int(total)%perHalaman != 0 {
		totalHalaman++
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   daftar,
		"meta": fiber.Map{
			"halaman":       halaman,
			"per_halaman":   perHalaman,
			"total":         total,
			"total_halaman": totalHalaman,
		},
	})
}

func DetailAlat(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID alat harus berupa angka")
	}

	var alat model.Alat
	if err := config.DB.Preload("Kategori").First(&alat, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Alat tidak ditemukan")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil detail alat")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   alat,
	})
}

func BuatAlat(c fiber.Ctx) error {
	var req permintaanAlat
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data alat tidak valid",
			"galat":  galat,
		})
	}

	var kategori model.Kategori
	if err := config.DB.First(&kategori, req.KategoriID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Kategori tidak ditemukan")
	}

	alat := model.Alat{
		KategoriID: req.KategoriID,
		KodeAlat:   req.KodeAlat,
		NamaAlat:   req.NamaAlat,
		Stok:       req.Stok,
		Kondisi:    req.Kondisi,
	}

	if err := config.DB.Create(&alat).Error; err != nil {
		return fiber.NewError(fiber.StatusConflict, "Kode alat sudah digunakan")
	}

	config.DB.Preload("Kategori").First(&alat, alat.ID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data alat berhasil ditambahkan",
		"data":   alat,
	})
}

func PerbaruiAlat(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID alat harus berupa angka")
	}

	var alat model.Alat
	if err := config.DB.First(&alat, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Alat tidak ditemukan")
	}

	var req permintaanAlat
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data alat tidak valid",
			"galat":  galat,
		})
	}

	alat.KategoriID = req.KategoriID
	alat.KodeAlat = req.KodeAlat
	alat.NamaAlat = req.NamaAlat
	alat.Stok = req.Stok
	alat.Kondisi = req.Kondisi

	if err := config.DB.Save(&alat).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui data alat")
	}

	config.DB.Preload("Kategori").First(&alat, alat.ID)

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data alat berhasil diperbarui",
		"data":   alat,
	})
}

func HapusAlat(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID alat harus berupa angka")
	}

	var alat model.Alat
	if err := config.DB.First(&alat, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Alat tidak ditemukan")
	}

	if err := config.DB.Delete(&alat).Error; err != nil {
		return fiber.NewError(fiber.StatusConflict, "Alat gagal dihapus karena masih terkait riwayat peminjaman")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data alat berhasil dihapus",
	})
}
