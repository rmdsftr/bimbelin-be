package akun

import "errors"

var (
	ErrAkunNotFound       = errors.New("akun tidak ditemukan")
	ErrGoogleSudahTertaut = errors.New("akun sudah terhubung dengan akun google lain")
	ErrPasswordBerubah    = errors.New("password atau sesi sudah berubah")
)
