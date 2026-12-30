package honor

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/jadwal"
	"bimbelin/internal/helpers/rupiah"
)

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

func aktivitasFinal(d DetailHonor) string {
	kalimat := fmt.Sprintf("Memfinalkan %s, total %s", sebutHonor(d), rupiah.Format(d.Total))
	if !d.Penyesuaian.IsZero() {
		kalimat += " setelah penyesuaian " + rupiah.Format(d.Penyesuaian)
	}
	return kalimat
}

func aktivitasPembayaran(p PembayaranTercatat) string {
	kalimat := fmt.Sprintf("Mencatat pembayaran %s: %s tanggal %s", sebutHonor(p.Detail), rupiah.Format(p.Jumlah), jadwal.Tanggal(p.TanggalBayar))
	if p.Detail.Sisa.IsPositive() {
		return kalimat + ", sisa " + rupiah.Format(p.Detail.Sisa)
	}
	return kalimat + ", honor lunas"
}

func sebutHonor(d DetailHonor) string {
	return fmt.Sprintf("honor %s (%s)", d.Nomor, d.Tutor.NamaTutor)
}
