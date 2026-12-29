package honor

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
)

type fakeEmail struct {
	terkirim []mailer.Surat
}

func (f *fakeEmail) Kirim(s mailer.Surat) {
	f.terkirim = append(f.terkirim, s)
}

type fakeHonorRepo struct {
	repository
	tutor PenerimaEmail
	err   error
}

func (r *fakeHonorRepo) CatatPembayaran(ctx context.Context, p PembayaranBaru) (PembayaranTercatat, error) {
	if r.err != nil {
		return PembayaranTercatat{}, r.err
	}
	return PembayaranTercatat{
		Detail: DetailHonor{HonorID: p.HonorID, Nomor: "HNR-0001"},
		Tutor:  r.tutor,
		Jumlah: p.Jumlah,
	}, nil
}

func TestPenerimaEmailHonor(t *testing.T) {
	owner, andi := uuid.New(), uuid.New()
	cases := []struct {
		test  string
		tutor PenerimaEmail
		err   error
		want  int
	}{
		{test: "tutor yang dibayar", tutor: PenerimaEmail{ID: andi, Email: "andi", Aktif: true}, want: 1},
		{test: "owner membayar dirinya sendiri", tutor: PenerimaEmail{ID: owner, Email: "owner", Aktif: true}},
		{test: "tutor nonaktif", tutor: PenerimaEmail{ID: andi, Email: "andi"}},
		{test: "pembayaran ditolak", tutor: PenerimaEmail{ID: andi, Email: "andi", Aktif: true}, err: ErrHonorSudahLunas},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			jumlah := decimal.NewFromInt(500000)
			email := &fakeEmail{}
			svc := NewService(&fakeHonorRepo{tutor: c.tutor, err: c.err}, email)

			_, err := svc.CatatPembayaran(context.Background(), owner, CatatPembayaranRequest{HonorID: uuid.NewString(), Jumlah: &jumlah})
			if (err != nil) != (c.err != nil) {
				t.Fatalf("err = %v", err)
			}
			if len(email.terkirim) != c.want {
				t.Fatalf("email terkirim = %d, seharusnya %d", len(email.terkirim), c.want)
			}
			if c.want > 0 && email.terkirim[0].Kepada != c.tutor.Email {
				t.Errorf("penerima = %q, seharusnya %q", email.terkirim[0].Kepada, c.tutor.Email)
			}
		})
	}
}

func TestSuratDibayar(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	p := PembayaranTercatat{
		Detail:       DetailHonor{HonorID: id, Nomor: "HNR-0001", Sisa: decimal.NewFromInt(250000)},
		Tutor:        PenerimaEmail{Nickname: "Andi", Email: "andi@gmail.com", Role: "tutor"},
		Jumlah:       decimal.NewFromInt(500000),
		TanggalBayar: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
	}

	s := suratDibayar(p)
	if s.Judul != "Pembayaran honor" || s.Isi != "Honor kamu sudah dibayar." || s.Nominal != "Rp500.000" {
		t.Errorf("surat = %+v", s)
	}
	if s.Cuplikan != "Rp500.000 sudah dibayar, sisa Rp250.000" {
		t.Errorf("cuplikan = %q", s.Cuplikan)
	}
	if s.Tujuan != "/tutor/honor/"+id.String() {
		t.Errorf("tujuan = %q", s.Tujuan)
	}
	want := []mailer.Baris{
		{Label: "Nomor", Nilai: "HNR-0001"},
		{Label: "Tanggal bayar", Nilai: "29 Des 2026"},
		{Label: "Sisa honor", Nilai: "Rp250.000"},
	}
	if !slices.Equal(s.Rincian, want) {
		t.Errorf("rincian = %+v", s.Rincian)
	}

	p.Detail.Sisa = decimal.Zero
	p.Tutor.Role = auth.RoleOwner
	s = suratDibayar(p)
	if s.Cuplikan != "Rp500.000 sudah dibayar, lunas" {
		t.Errorf("cuplikan lunas = %q", s.Cuplikan)
	}
	if s.Rincian[2].Nilai != "Lunas" {
		t.Errorf("sisa lunas = %q", s.Rincian[2].Nilai)
	}
	if s.Tujuan != "/owner/tagihan/honor/"+id.String() {
		t.Errorf("tujuan owner = %q", s.Tujuan)
	}
}

func TestRupiah(t *testing.T) {
	cases := []struct {
		nilai string
		want  string
	}{
		{nilai: "0.5", want: "Rp0,50"},
		{nilai: "500", want: "Rp500"},
		{nilai: "1000", want: "Rp1.000"},
		{nilai: "75000.25", want: "Rp75.000,25"},
		{nilai: "150000", want: "Rp150.000"},
		{nilai: "12500000", want: "Rp12.500.000"},
	}
	for _, c := range cases {
		if got := rupiah(decimal.RequireFromString(c.nilai)); got != c.want {
			t.Errorf("rupiah(%s) = %q, seharusnya %q", c.nilai, got, c.want)
		}
	}
}
