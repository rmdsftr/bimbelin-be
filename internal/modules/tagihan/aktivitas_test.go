package tagihan

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type fakeAktivitas struct {
	pelaku   []uuid.UUID
	tercatat []string
}

func (f *fakeAktivitas) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	f.pelaku = append(f.pelaku, userID)
	f.tercatat = append(f.tercatat, aktivitas)
}

type fakeTagihanRepo struct {
	repository
	detail DetailTagihan
	err    error
	id     uuid.UUID
}

func (r *fakeTagihanRepo) UbahStatusTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error) {
	r.id = id
	return r.detail, r.err
}

func (r *fakeTagihanRepo) CatatPembayaran(ctx context.Context, p PembayaranBaru) (DetailTagihan, error) {
	r.id = p.TagihanID
	return r.detail, r.err
}

func tagihanUji(diskon, total, sisa int64) DetailTagihan {
	return DetailTagihan{
		Nomor:  "INV/20261230/001",
		Siswa:  SiswaDetailTagihan{NamaSiswa: "Connie Springer"},
		Diskon: decimal.NewFromInt(diskon),
		Total:  decimal.NewFromInt(total),
		Sisa:   decimal.NewFromInt(sisa),
	}
}

func TestFinalkanTagihanTercatat(t *testing.T) {
	owner, tagihanID := uuid.New(), uuid.New()
	cases := []struct {
		test   string
		repo   *fakeTagihanRepo
		status string
		want   []string
	}{
		{test: "tanpa diskon", repo: &fakeTagihanRepo{detail: tagihanUji(0, 300_000, 300_000)}, status: "final", want: []string{"Memfinalkan tagihan INV/20261230/001 (Connie Springer), total Rp300.000"}},
		{test: "dengan diskon", repo: &fakeTagihanRepo{detail: tagihanUji(30_000, 270_000, 270_000)}, status: "final", want: []string{"Memfinalkan tagihan INV/20261230/001 (Connie Springer), total Rp270.000 setelah diskon Rp30.000"}},
		{test: "sudah final", repo: &fakeTagihanRepo{err: ErrTagihanSudahFinal}, status: "final"},
		{test: "status salah", repo: &fakeTagihanRepo{}, status: "draft"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			_, err := NewService(c.repo, aktivitas).UbahStatusTagihan(context.Background(), owner, tagihanID, UbahStatusTagihanRequest{Status: c.status})
			periksaTercatat(t, aktivitas, c.want, owner, err)
			if len(c.want) > 0 && c.repo.id != tagihanID {
				t.Errorf("id tagihan = %v, seharusnya %v", c.repo.id, tagihanID)
			}
		})
	}
}

func TestPembayaranTercatat(t *testing.T) {
	owner, tagihanID := uuid.New(), uuid.New()
	cases := []struct {
		test    string
		repo    *fakeTagihanRepo
		jumlah  int64
		tanggal string
		want    []string
	}{
		{test: "sebagian", repo: &fakeTagihanRepo{detail: tagihanUji(30_000, 270_000, 70_000)}, jumlah: 200_000, tanggal: "2026-12-28", want: []string{"Mencatat pembayaran tagihan INV/20261230/001 (Connie Springer): Rp200.000 tanggal 28 Des 2026, sisa Rp70.000"}},
		{test: "lunas", repo: &fakeTagihanRepo{detail: tagihanUji(30_000, 270_000, 0)}, jumlah: 70_000, tanggal: "2026-12-30", want: []string{"Mencatat pembayaran tagihan INV/20261230/001 (Connie Springer): Rp70.000 tanggal 30 Des 2026, tagihan lunas"}},
		{test: "tanpa tanggal", repo: &fakeTagihanRepo{detail: tagihanUji(0, 300_000, 100_000)}, jumlah: 200_000, want: []string{"Mencatat pembayaran tagihan INV/20261230/001 (Connie Springer): Rp200.000, sisa Rp100.000"}},
		{test: "melebihi sisa", repo: &fakeTagihanRepo{err: &PembayaranMelebihiSisa{}}, jumlah: 200_000},
		{test: "jumlah nol", repo: &fakeTagihanRepo{}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			jumlah := decimal.NewFromInt(c.jumlah)
			_, err := NewService(c.repo, aktivitas).CatatPembayaran(context.Background(), owner, CatatPembayaranRequest{
				TagihanID:    tagihanID.String(),
				Jumlah:       &jumlah,
				TanggalBayar: c.tanggal,
				Catatan:      "transfer dari rekening wali",
			})
			periksaTercatat(t, aktivitas, c.want, owner, err)
		})
	}
}

func TestJumlahPecahan(t *testing.T) {
	tanggal := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	d := tagihanUji(0, 0, 0)
	d.Sisa = decimal.RequireFromString("0.5")
	got := aktivitasPembayaran(d, PembayaranBaru{Jumlah: decimal.RequireFromString("1000.25"), TanggalBayar: &tanggal})
	want := "Mencatat pembayaran tagihan INV/20261230/001 (Connie Springer): Rp1.000,25 tanggal 28 Des 2026, sisa Rp0,50"
	if got != want {
		t.Errorf("aktivitas = %q, seharusnya %q", got, want)
	}
}

func periksaTercatat(t *testing.T, aktivitas *fakeAktivitas, want []string, pelaku uuid.UUID, err error) {
	t.Helper()
	if (err == nil) != (len(want) > 0) {
		t.Fatalf("error = %v", err)
	}
	if !slices.Equal(aktivitas.tercatat, want) {
		t.Errorf("tercatat = %v, seharusnya %v", aktivitas.tercatat, want)
	}
	if len(want) > 0 && !slices.Equal(aktivitas.pelaku, []uuid.UUID{pelaku}) {
		t.Errorf("pelaku = %v, seharusnya %v", aktivitas.pelaku, pelaku)
	}
}
