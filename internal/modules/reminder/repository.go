package reminder

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"bimbelin/internal/platform/database/sqlc"
)

type Repository struct {
	q *sqlc.Queries
}

func NewRepository(q *sqlc.Queries) *Repository {
	return &Repository{
		q: q,
	}
}

func (r *Repository) ListTutorMengajar(ctx context.Context, tanggal time.Time) ([]Tutor, error) {
	rows, err := r.q.ListJadwalReminder(ctx, pgtype.Date{Time: tanggal, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("ambil jadwal reminder: %w", err)
	}

	var tutor []Tutor
	for _, row := range rows {
		if len(tutor) == 0 || tutor[len(tutor)-1].ID != row.TutorID {
			tutor = append(tutor, Tutor{
				ID:       row.TutorID,
				Nickname: row.Nickname,
				Email:    row.Email,
				Role:     string(row.Role),
			})
		}

		kelas := Kelas{
			NamaMapel:   row.NamaMapel,
			MulaiMenit:  int(row.JamMulai.Microseconds / 60_000_000),
			DurasiMenit: int(row.DurasiMenit),
			JumlahSiswa: row.JumlahSiswa,
		}
		if row.Lokasi != nil {
			kelas.Lokasi = *row.Lokasi
		}
		t := &tutor[len(tutor)-1]
		t.Kelas = append(t.Kelas, kelas)
	}
	return tutor, nil
}
