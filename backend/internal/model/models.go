package model

import "time"

type Pengguna struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Nim       string    `gorm:"size:20;uniqueIndex;not null" json:"nim"`
	Email     string    `gorm:"size:100;uniqueIndex;not null" json:"email"`
	KataSandi string    `gorm:"size:255;not null" json:"-"`
	Peran     string    `gorm:"size:20;default:peminjam;not null" json:"peran"`
	CreatedAt time.Time `json:"dibuat_pada"`
	UpdatedAt time.Time `json:"diubah_pada"`
}

type Kategori struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;uniqueIndex;not null" json:"nama"`
	Deskripsi string    `gorm:"size:255" json:"deskripsi"`
	CreatedAt time.Time `json:"dibuat_pada"`
	UpdatedAt time.Time `json:"diubah_pada"`
}

type Alat struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	KategoriID uint      `gorm:"index;not null" json:"kategori_id"`
	Kategori   *Kategori `gorm:"foreignKey:KategoriID" json:"kategori,omitempty"`
	KodeAlat   string    `gorm:"size:30;uniqueIndex;not null" json:"kode_alat"`
	NamaAlat   string    `gorm:"size:120;not null" json:"nama_alat"`
	Stok       int       `gorm:"default:0;not null" json:"stok"`
	Kondisi    string    `gorm:"size:30;default:Baik;not null" json:"kondisi"`
	CreatedAt  time.Time `json:"dibuat_pada"`
	UpdatedAt  time.Time `json:"diubah_pada"`
}

type Peminjaman struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"index;not null" json:"user_id"`
	User           *Pengguna `gorm:"foreignKey:UserID" json:"user,omitempty"`
	AlatID         uint      `gorm:"index;not null" json:"alat_id"`
	Alat           *Alat     `gorm:"foreignKey:AlatID" json:"alat,omitempty"`
	Jumlah         int       `gorm:"not null" json:"jumlah"`
	TanggalPinjam  string    `gorm:"size:20;not null" json:"tanggal_pinjam"`
	TanggalKembali string    `gorm:"size:20;not null" json:"tanggal_kembali"`
	Keperluan      string    `gorm:"size:255;not null" json:"keperluan"`
	Status         string    `gorm:"size:20;default:dipinjam;not null" json:"status"`
	CreatedAt      time.Time `json:"dibuat_pada"`
	UpdatedAt      time.Time `json:"diubah_pada"`
}
