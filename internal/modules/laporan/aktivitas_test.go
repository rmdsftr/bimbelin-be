package laporan

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeAktivitas struct {
	pelaku   []uuid.UUID
	tercatat []string
}

func (f *fakeAktivitas) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	f.pelaku = append(f.pelaku, userID)
	f.tercatat = append(f.tercatat, aktivitas)
}

type fakeLaporanRepo struct {
	repository
	ringkasan RingkasanLaporan
	err       error
	id        uuid.UUID
}

func (r *fakeLaporanRepo) FinalkanLaporan(ctx context.Context, id uuid.UUID) (LaporanDifinalkan, error) {
	r.id = id
	return LaporanDifinalkan{Detail: DetailLaporan{LaporanID: id}, Ringkasan: r.ringkasan}, r.err
}

func (r *fakeLaporanRepo) HapusLaporan(ctx context.Context, id uuid.UUID) (RingkasanLaporan, error) {
	r.id = id
	return r.ringkasan, r.err
}

func ringkasanUji(mulai, selesai int) RingkasanLaporan {
	return RingkasanLaporan{
		NamaSiswa:      "Connie Springer",
		NamaMapel:      "Matematika",
		PeriodeMulai:   time.Date(2026, 12, mulai, 0, 0, 0, 0, time.UTC),
		PeriodeSelesai: time.Date(2026, 12, selesai, 0, 0, 0, 0, time.UTC),
	}
}

func TestFinalkanLaporanTercatat(t *testing.T) {
	owner, laporanID := uuid.New(), uuid.New()
	cases := []struct {
		test   string
		repo   *fakeLaporanRepo
		status string
		want   []string
	}{
		{test: "difinalkan", repo: &fakeLaporanRepo{ringkasan: ringkasanUji(1, 30)}, status: "final", want: []string{"Memfinalkan laporan Matematika Connie Springer, periode 1 Des 2026 sampai 30 Des 2026"}},
		{test: "periode satu hari", repo: &fakeLaporanRepo{ringkasan: ringkasanUji(5, 5)}, status: "final", want: []string{"Memfinalkan laporan Matematika Connie Springer, periode 5 Des 2026"}},
		{test: "sudah final", repo: &fakeLaporanRepo{err: ErrLaporanSudahFinal}, status: "final"},
		{test: "status salah", repo: &fakeLaporanRepo{}, status: "draft"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			detail, err := NewService(c.repo, nil, aktivitas).UbahStatusLaporan(context.Background(), owner, laporanID, UbahStatusLaporanRequest{Status: c.status})
			periksaTercatat(t, aktivitas, c.want, owner, err)
			if len(c.want) > 0 && detail.LaporanID != laporanID {
				t.Errorf("id laporan = %v, seharusnya %v", detail.LaporanID, laporanID)
			}
		})
	}
}

func TestHapusLaporanTercatat(t *testing.T) {
	owner, laporanID := uuid.New(), uuid.New()
	cases := []struct {
		test string
		repo *fakeLaporanRepo
		want []string
	}{
		{test: "dihapus", repo: &fakeLaporanRepo{ringkasan: ringkasanUji(1, 30)}, want: []string{"Menghapus laporan Matematika Connie Springer, periode 1 Des 2026 sampai 30 Des 2026"}},
		{test: "tidak ditemukan", repo: &fakeLaporanRepo{err: ErrLaporanTidakDitemukan}},
		{test: "sudah final", repo: &fakeLaporanRepo{err: ErrLaporanSudahFinal}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			err := NewService(c.repo, nil, aktivitas).HapusLaporan(context.Background(), owner, laporanID)
			periksaTercatat(t, aktivitas, c.want, owner, err)
			if c.repo.id != laporanID {
				t.Errorf("id laporan = %v, seharusnya %v", c.repo.id, laporanID)
			}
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
