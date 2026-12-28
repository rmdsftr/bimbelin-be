package tutoring

type TambahTutorMapelRequest struct {
	MapelID int64    `json:"mapel_id"`
	UserIDs []string `json:"user_ids"`
}
