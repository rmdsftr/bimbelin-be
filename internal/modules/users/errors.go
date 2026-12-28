package users

import (
	"errors"
	"fmt"
)

var (
	ErrUserNotFound        = errors.New("user tidak ditemukan")
	ErrEmailSudahTerdaftar = errors.New("email sudah terdaftar")
	ErrAkunDipakai         = errors.New("akun sudah punya riwayat")
	ErrFotoBelumAda        = errors.New("foto profil belum ada")
	ErrOwnerSudahAda       = errors.New("akun owner sudah ada, tidak ada yang diubah")
)

type AkunMasihTerjadwal struct {
	NamaMapel string
	Tanggal   string
}

func (e *AkunMasihTerjadwal) Error() string {
	return fmt.Sprintf("akun masih terdaftar sebagai tutor di pertemuan %s tanggal %s yang masih terjadwal", e.NamaMapel, e.Tanggal)
}
