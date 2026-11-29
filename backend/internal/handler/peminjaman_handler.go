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

type permintaanBuatPeminjaman struct {
	AlatID         uint   `json:"alat_id" validate:"required,gte=1"`
	Jumlah         int    `json:"jumlah" validate:"required,gte=1"`
	TanggalPinjam  string `json:"tanggal_pinjam" validate:"required,min=8,max=20"`
	TanggalKembali string `json:"tanggal_kembali" validate:"required,min=8,max=20"`
	Keperluan      string `json:"keperluan" validate:"required,min=5,max=255"`
}

type permintaanStatusPeminjaman struct {
	Status string `json:"status" validate:"required,oneof=dipinjam dikembalikan"`
}

func DaftarPeminjaman(c fiber.Ctx) error {
	idPengguna, _ := c.Locals("id_pengguna").(uint)
	peran, _ := c.Locals("peran").(string)

	query := config.DB.Preload("User").Preload("Alat.Kategori")
	if peran != "admin" {
		query = query.Where("user_id = ?", idPengguna)
	}

	var daftar []model.Peminjaman
	if err := query.Order("created_at DESC").Find(&daftar).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil data peminjaman")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   daftar,
	})
}

func DetailPeminjaman(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID peminjaman harus berupa angka")
	}

	var peminjaman model.Peminjaman
	if err := config.DB.Preload("User").Preload("Alat").First(&peminjaman, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
		}
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil detail peminjaman")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   peminjaman,
	})
}

func BuatPeminjaman(c fiber.Ctx) error {
	idPengguna, _ := c.Locals("id_pengguna").(uint)

	var req permintaanBuatPeminjaman
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Data peminjaman tidak valid",
			"galat":  galat,
		})
	}

	var alat model.Alat
	if err := config.DB.First(&alat, req.AlatID).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Alat yang dipilih tidak ditemukan")
	}

	if alat.Stok < req.Jumlah {
		return fiber.NewError(fiber.StatusBadRequest, "Stok alat tidak mencukupi untuk dipinjam")
	}

	peminjaman := model.Peminjaman{
		UserID:         idPengguna,
		AlatID:         req.AlatID,
		Jumlah:         req.Jumlah,
		TanggalPinjam:  req.TanggalPinjam,
		TanggalKembali: req.TanggalKembali,
		Keperluan:      req.Keperluan,
		Status:         "dipinjam",
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&peminjaman).Error; err != nil {
			return err
		}
		alat.Stok -= req.Jumlah
		if err := tx.Save(&alat).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menyimpan transaksi peminjaman")
	}

	config.DB.Preload("User").Preload("Alat").First(&peminjaman, peminjaman.ID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Peminjaman alat berhasil diajukan",
		"data":   peminjaman,
	})
}

func PerbaruiPeminjaman(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID peminjaman harus berupa angka")
	}

	var peminjaman model.Peminjaman
	if err := config.DB.First(&peminjaman, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
	}

	var req permintaanStatusPeminjaman
	if err := c.Bind().Body(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format body JSON tidak valid")
	}

	if galat := validasi.Periksa(req); galat != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"sukses": false,
			"pesan":  "Status peminjaman tidak valid",
			"galat":  galat,
		})
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if peminjaman.Status == "dipinjam" && req.Status == "dikembalikan" {
			var alat model.Alat
			if err := tx.First(&alat, peminjaman.AlatID).Error; err != nil {
				return err
			}
			alat.Stok += peminjaman.Jumlah
			if err := tx.Save(&alat).Error; err != nil {
				return err
			}
		}

		peminjaman.Status = req.Status
		return tx.Save(&peminjaman).Error
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui status peminjaman")
	}

	config.DB.Preload("User").Preload("Alat").First(&peminjaman, peminjaman.ID)

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Status peminjaman berhasil diperbarui",
		"data":   peminjaman,
	})
}

func HapusPeminjaman(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID peminjaman harus berupa angka")
	}

	var peminjaman model.Peminjaman
	if err := config.DB.First(&peminjaman, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Data peminjaman tidak ditemukan")
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if peminjaman.Status == "dipinjam" {
			var alat model.Alat
			if err := tx.First(&alat, peminjaman.AlatID).Error; err == nil {
				alat.Stok += peminjaman.Jumlah
				if err := tx.Save(&alat).Error; err != nil {
					return err
				}
			}
		}
		return tx.Delete(&peminjaman).Error
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus data peminjaman")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Data peminjaman berhasil dihapus",
	})
}
