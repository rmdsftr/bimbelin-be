package tagihan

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

func aktivitasFinal(d DetailTagihan) string {
	kalimat := fmt.Sprintf("Memfinalkan %s, total %s", sebutTagihan(d), rupiah.Format(d.Total))
	if d.Diskon.IsPositive() {
		kalimat += " setelah diskon " + rupiah.Format(d.Diskon)
	}
	return kalimat
}

func aktivitasPembayaran(d DetailTagihan, p PembayaranBaru) string {
	kalimat := fmt.Sprintf("Mencatat pembayaran %s: %s", sebutTagihan(d), rupiah.Format(p.Jumlah))
	if p.TanggalBayar != nil {
		kalimat += " tanggal " + jadwal.Tanggal(*p.TanggalBayar)
	}
	if d.Sisa.IsPositive() {
		return kalimat + ", sisa " + rupiah.Format(d.Sisa)
	}
	return kalimat + ", tagihan lunas"
}

func sebutTagihan(d DetailTagihan) string {
	return fmt.Sprintf("tagihan %s (%s)", d.Nomor, d.Siswa.NamaSiswa)
}
