package honor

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

type fakeCatatRepo struct {
	repository
	detail DetailHonor
	err    error
	id     uuid.UUID
}

func (r *fakeCatatRepo) UbahStatusHonor(ctx context.Context, id uuid.UUID) (DetailHonor, error) {
	r.id = id
	return r.detail, r.err
}

func (r *fakeCatatRepo) CatatPembayaran(ctx context.Context, p PembayaranBaru) (PembayaranTercatat, error) {
	r.id = p.HonorID
	if r.err != nil {
		return PembayaranTercatat{}, r.err
	}
	tanggal := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	if p.TanggalBayar != nil {
		tanggal = *p.TanggalBayar
	}
	return PembayaranTercatat{Detail: r.detail, Jumlah: p.Jumlah, TanggalBayar: tanggal}, nil
}

func honorUji(penyesuaian, total, sisa int64) DetailHonor {
	return DetailHonor{
		Nomor:       "HNR/20261230/001",
		Tutor:       TutorDetailHonor{NamaTutor: "Levi Ackerman"},
		Penyesuaian: decimal.NewFromInt(penyesuaian),
		Total:       decimal.NewFromInt(total),
		Sisa:        decimal.NewFromInt(sisa),
	}
}

func TestFinalkanHonorTercatat(t *testing.T) {
	owner, honorID := uuid.New(), uuid.New()
	cases := []struct {
		test   string
		repo   *fakeCatatRepo
		status string
		want   []string
	}{
		{test: "tanpa penyesuaian", repo: &fakeCatatRepo{detail: honorUji(0, 500_000, 500_000)}, status: "final", want: []string{"Memfinalkan honor HNR/20261230/001 (Levi Ackerman), total Rp500.000"}},
		{test: "penyesuaian minus", repo: &fakeCatatRepo{detail: honorUji(-50_000, 450_000, 450_000)}, status: "final", want: []string{"Memfinalkan honor HNR/20261230/001 (Levi Ackerman), total Rp450.000 setelah penyesuaian -Rp50.000"}},
		{test: "penyesuaian plus", repo: &fakeCatatRepo{detail: honorUji(50_000, 550_000, 550_000)}, status: "final", want: []string{"Memfinalkan honor HNR/20261230/001 (Levi Ackerman), total Rp550.000 setelah penyesuaian Rp50.000"}},
		{test: "sudah final", repo: &fakeCatatRepo{err: ErrHonorSudahFinal}, status: "final"},
		{test: "status salah", repo: &fakeCatatRepo{}, status: "draft"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			_, err := NewService(c.repo, &fakeEmail{}, aktivitas).UbahStatusHonor(context.Background(), owner, honorID, UbahStatusHonorRequest{Status: c.status})
			periksaTercatat(t, aktivitas, c.want, owner, err)
			if len(c.want) > 0 && c.repo.id != honorID {
				t.Errorf("id honor = %v, seharusnya %v", c.repo.id, honorID)
			}
		})
	}
}

func TestPembayaranTercatat(t *testing.T) {
	owner, honorID := uuid.New(), uuid.New()
	cases := []struct {
		test    string
		repo    *fakeCatatRepo
		jumlah  int64
		tanggal string
		want    []string
	}{
		{test: "sebagian", repo: &fakeCatatRepo{detail: honorUji(0, 450_000, 250_000)}, jumlah: 200_000, tanggal: "2026-12-28", want: []string{"Mencatat pembayaran honor HNR/20261230/001 (Levi Ackerman): Rp200.000 tanggal 28 Des 2026, sisa Rp250.000"}},
		{test: "lunas tanpa tanggal", repo: &fakeCatatRepo{detail: honorUji(0, 450_000, 0)}, jumlah: 250_000, want: []string{"Mencatat pembayaran honor HNR/20261230/001 (Levi Ackerman): Rp250.000 tanggal 30 Des 2026, honor lunas"}},
		{test: "melebihi sisa", repo: &fakeCatatRepo{err: &PembayaranMelebihiSisa{}}, jumlah: 200_000},
		{test: "jumlah nol", repo: &fakeCatatRepo{}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			jumlah := decimal.NewFromInt(c.jumlah)
			_, err := NewService(c.repo, &fakeEmail{}, aktivitas).CatatPembayaran(context.Background(), owner, CatatPembayaranRequest{
				HonorID:      honorID.String(),
				Jumlah:       &jumlah,
				TanggalBayar: c.tanggal,
				Catatan:      "transfer ke rekening tutor",
			})
			periksaTercatat(t, aktivitas, c.want, owner, err)
		})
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
