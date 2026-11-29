package router

import (
	"github.com/gofiber/fiber/v3"

	"lab-api/internal/handler"
	"lab-api/internal/middleware"
)

func Daftarkan(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"sukses": true,
			"pesan":  "API Peminjaman Alat Lab aktif",
		})
	})

	// Autentikasi Publik
	api.Post("/auth/register", handler.Registrasi)
	api.Post("/auth/login", handler.Login)

	// Rute Terlindungi (Harus Login)
	terlindungi := api.Group("", middleware.Autentikasi())
	terlindungi.Get("/auth/profil", handler.Profil)
	terlindungi.Post("/auth/logout", handler.Logout)

	// CRUD 1: Kategori (Read semua user login, Create/Update/Delete khusus admin)
	kategori := terlindungi.Group("/kategori")
	kategori.Get("/", handler.DaftarKategori)
	kategori.Get("/:id", handler.DetailKategori)
	kategori.Post("/", middleware.HanyaPeran("admin"), handler.BuatKategori)
	kategori.Put("/:id", middleware.HanyaPeran("admin"), handler.PerbaruiKategori)
	kategori.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusKategori)

	// CRUD 2: Alat (Read semua user login, Create/Update/Delete khusus admin)
	alat := terlindungi.Group("/alat")
	alat.Get("/", handler.DaftarAlat)
	alat.Get("/:id", handler.DetailAlat)
	alat.Post("/", middleware.HanyaPeran("admin"), handler.BuatAlat)
	alat.Put("/:id", middleware.HanyaPeran("admin"), handler.PerbaruiAlat)
	alat.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusAlat)

	// CRUD 3: Peminjaman (Read & Create semua user login, Update status & Delete khusus admin)
	peminjaman := terlindungi.Group("/peminjaman")
	peminjaman.Get("/", handler.DaftarPeminjaman)
	peminjaman.Get("/:id", handler.DetailPeminjaman)
	peminjaman.Post("/", handler.BuatPeminjaman)
	peminjaman.Put("/:id", middleware.HanyaPeran("admin"), handler.PerbaruiPeminjaman)
	peminjaman.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusPeminjaman)
}
