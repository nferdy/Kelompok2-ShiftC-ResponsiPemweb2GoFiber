package validasi

import "github.com/go-playground/validator/v10"

var pemeriksa = validator.New()

type PesanGalat struct {
	Field string `json:"field"`
	Pesan string `json:"pesan"`
}

func Periksa(data any) []PesanGalat {
	err := pemeriksa.Struct(data)
	if err == nil {
		return nil
	}

	var daftar []PesanGalat
	for _, item := range err.(validator.ValidationErrors) {
		daftar = append(daftar, PesanGalat{
			Field: item.Field(),
			Pesan: susunPesan(item),
		})
	}
	return daftar
}

func susunPesan(item validator.FieldError) string {
	switch item.Tag() {
	case "required":
		return "Field ini wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min":
		return "Panjang atau nilai minimal adalah " + item.Param()
	case "max":
		return "Panjang atau nilai maksimal adalah " + item.Param()
	case "gte":
		return "Nilai tidak boleh kurang dari " + item.Param()
	case "lte":
		return "Nilai tidak boleh lebih dari " + item.Param()
	case "oneof":
		return "Pilihan yang diperbolehkan: " + item.Param()
	default:
		return "Nilai tidak memenuhi aturan " + item.Tag()
	}
}
