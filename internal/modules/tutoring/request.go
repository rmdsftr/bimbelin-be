package tutoring

type TambahTutorMapelRequest struct {
	MapelID int64    `json:"mapel_id"`
	UserIDs []string `json:"user_ids"`
}

type TambahSiswaTutorRequest struct {
	SiswaID  string   `json:"siswa_id"`
	MapelID  int64    `json:"mapel_id"`
	TutorIDs []string `json:"tutor_ids"`
}
