package laporan

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/jadwal"
)

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

func sebutLaporan(l RingkasanLaporan) string {
	periode := jadwal.Tanggal(l.PeriodeMulai)
	if !l.PeriodeSelesai.Equal(l.PeriodeMulai) {
		periode += " sampai " + jadwal.Tanggal(l.PeriodeSelesai)
	}
	return fmt.Sprintf("laporan %s %s, periode %s", l.NamaMapel, l.NamaSiswa, periode)
}
