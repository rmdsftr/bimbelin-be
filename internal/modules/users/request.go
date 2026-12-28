package users

import "bimbelin/internal/helpers/optional"

type CreateUserRequest struct {
	Nama       string `json:"nama"`
	Nickname   string `json:"nickname"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	NoHp       string `json:"no_hp"`
	NamaBank   string `json:"nama_bank"`
	NoRekening string `json:"no_rekening"`
}

type UbahStatusUserRequest struct {
	Status string `json:"status"`
}

type UbahRoleUserRequest struct {
	Role string `json:"role"`
}

type UbahDataUserRequest struct {
	Nama       optional.Value[string] `json:"nama"`
	Nickname   optional.Value[string] `json:"nickname"`
	NoHp       optional.Value[string] `json:"no_hp"`
	NamaBank   optional.Value[string] `json:"nama_bank"`
	NoRekening optional.Value[string] `json:"no_rekening"`
}
