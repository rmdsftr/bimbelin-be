package users

import "time"

type meResponse struct {
	UserID        string     `json:"user_id"`
	Nama          string     `json:"nama"`
	Nickname      string     `json:"nickname"`
	Email         string     `json:"email"`
	Role          string     `json:"role"`
	Foto          *string    `json:"foto"`
	NoHp          *string    `json:"no_hp"`
	NamaBank      *string    `json:"nama_bank"`
	NoRekening    *string    `json:"no_rekening"`
	PunyaPassword bool       `json:"punya_password"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type userListItemResponse struct {
	UserID string  `json:"user_id"`
	Nama   string  `json:"nama"`
	Email  string  `json:"email"`
	Role   string  `json:"role"`
	Foto   *string `json:"foto"`
	Status string  `json:"status"`
}

type detailUserResponse struct {
	UserID          string     `json:"user_id"`
	Nama            string     `json:"nama"`
	Nickname        string     `json:"nickname"`
	Email           string     `json:"email"`
	Role            string     `json:"role"`
	Foto            *string    `json:"foto"`
	NoHp            *string    `json:"no_hp"`
	NamaBank        *string    `json:"nama_bank"`
	NoRekening      *string    `json:"no_rekening"`
	Status          string     `json:"status"`
	PunyaPassword   bool       `json:"punya_password"`
	GoogleTerhubung bool       `json:"google_terhubung"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RingkasanUsers struct {
	TotalAkun      int64 `json:"total_akun"`
	TotalTutor     int64 `json:"total_tutor"`
	TotalAkunAktif int64 `json:"total_akun_aktif"`
}
