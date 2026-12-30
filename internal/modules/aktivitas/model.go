package aktivitas

import (
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/pagination"
)

type UserLog struct {
	UserID uuid.UUID `json:"user_id"`
	Nama   string    `json:"nama"`
}

type LogAktivitas struct {
	ID        uuid.UUID `json:"id"`
	User      *UserLog  `json:"user"`
	Aktivitas string    `json:"aktivitas"`
	CreatedAt time.Time `json:"created_at"`
}

type ListLogParams struct {
	TanggalDari   string
	TanggalSampai string
	Search        string
	Paging        pagination.Params
}

type LogFilter struct {
	Dari    *time.Time
	Sebelum *time.Time
	Search  *string
	Paging  pagination.Params
}
