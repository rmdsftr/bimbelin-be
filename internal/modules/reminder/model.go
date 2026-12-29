package reminder

import "github.com/google/uuid"

type Tutor struct {
	ID       uuid.UUID
	Nickname string
	Email    string
	Role     string
	Kelas    []Kelas
}

type Kelas struct {
	NamaMapel   string
	Lokasi      string
	MulaiMenit  int
	DurasiMenit int
	JumlahSiswa int64
}
