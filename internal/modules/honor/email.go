package honor

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
)

type pengirimEmail interface {
	Kirim(s mailer.Surat)
}

func (s *Service) emailDibayar(p PembayaranTercatat, pelaku uuid.UUID) {
	if !p.Tutor.Aktif || p.Tutor.ID == pelaku {
		return
	}
	s.email.Kirim(suratDibayar(p))
}

func suratDibayar(p PembayaranTercatat) mailer.Surat {
	jumlah := rupiah(p.Jumlah)
	cuplikan := jumlah + " sudah dibayar, lunas"
	sisa := "Lunas"
	if p.Detail.Sisa.IsPositive() {
		sisa = rupiah(p.Detail.Sisa)
		cuplikan = fmt.Sprintf("%s sudah dibayar, sisa %s", jumlah, sisa)
	}

	tujuan := "/tutor/honor/"
	if p.Tutor.Role == auth.RoleOwner {
		tujuan = "/owner/tagihan/honor/"
	}

	return mailer.Surat{
		Kepada:   p.Tutor.Email,
		Judul:    "Pembayaran honor",
		Cuplikan: cuplikan,
		Nickname: p.Tutor.Nickname,
		Isi:      "Honor kamu sudah dibayar.",
		Nominal:  jumlah,
		Rincian: []mailer.Baris{
			{Label: "Nomor", Nilai: p.Detail.Nomor},
			{Label: "Tanggal bayar", Nilai: mailer.TanggalTanpaHari(p.TanggalBayar)},
			{Label: "Sisa honor", Nilai: sisa},
		},
		Tombol: "Lihat honor",
		Tujuan: tujuan + p.Detail.HonorID.String(),
	}
}

func rupiah(n decimal.Decimal) string {
	bulat, pecahan, _ := strings.Cut(n.StringFixed(2), ".")
	for i := len(bulat) - 3; i > 0; i -= 3 {
		bulat = bulat[:i] + "." + bulat[i:]
	}
	if pecahan != "00" {
		bulat += "," + pecahan
	}
	return "Rp" + bulat
}
