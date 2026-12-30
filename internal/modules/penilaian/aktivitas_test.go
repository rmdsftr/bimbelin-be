package penilaian

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/middleware/auth"
)

type fakeAktivitas struct {
	pelaku   []uuid.UUID
	tercatat []string
}

func (f *fakeAktivitas) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	f.pelaku = append(f.pelaku, userID)
	f.tercatat = append(f.tercatat, aktivitas)
}

type fakeKehadiranRepo struct {
	repository
	hasil KehadiranTersimpan
	err   error
}

func (r *fakeKehadiranRepo) SimpanKehadiran(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID, list []KehadiranSiswa) (KehadiranTersimpan, error) {
	return r.hasil, r.err
}

func TestAktivitasKehadiran(t *testing.T) {
	type siswa struct {
		nama       string
		hadir      bool
		durasi     int16
		biaya      int64
		jadiHadir  bool
		jadiDurasi int16
	}
	cases := []struct {
		test        string
		pertamaKali bool
		siswa       []siswa
		want        string
	}{
		{test: "pertama kali, semua hadir", pertamaKali: true, siswa: []siswa{{nama: "Armin", hadir: true, jadiHadir: true}}, want: "Mengisi absensi pertemuan Matematika 5 Jan 2027, 10.00: semua siswa hadir"},
		{test: "pertama kali, ada yang tidak hadir", pertamaKali: true, siswa: []siswa{{nama: "Armin", hadir: true, jadiHadir: true, jadiDurasi: 30}, {nama: "Connie", hadir: true}}, want: "Mengisi absensi pertemuan Matematika 5 Jan 2027, 10.00: durasi tambahan Armin 30 menit, Connie tidak hadir"},
		{test: "pertama kali, dari awal sudah tidak hadir", pertamaKali: true, siswa: []siswa{{nama: "Armin", hadir: true, jadiHadir: true}, {nama: "Connie"}}, want: "Mengisi absensi pertemuan Matematika 5 Jan 2027, 10.00: Connie tidak hadir"},
		{test: "disimpan lagi tanpa perubahan", siswa: []siswa{{nama: "Armin", hadir: true, durasi: 30, biaya: 20_000, jadiHadir: true, jadiDurasi: 30}, {nama: "Connie"}}},
		{test: "jadi tidak hadir", siswa: []siswa{{nama: "Armin", hadir: true, durasi: 30}}, want: "Mengubah absensi pertemuan Matematika 5 Jan 2027, 10.00: Armin jadi tidak hadir"},
		{test: "biaya tambahan ikut hilang", siswa: []siswa{{nama: "Armin", hadir: true, biaya: 20_000}, {nama: "Connie", jadiHadir: true}}, want: "Mengubah absensi pertemuan Matematika 5 Jan 2027, 10.00: Armin jadi tidak hadir, biaya tambahannya dari Rp20.000 jadi Rp0, Connie jadi hadir"},
		{test: "durasi berubah", siswa: []siswa{{nama: "Armin", hadir: true, durasi: 30, biaya: 20_000, jadiHadir: true, jadiDurasi: 45}}, want: "Mengubah absensi pertemuan Matematika 5 Jan 2027, 10.00: durasi tambahan Armin dari 30 jadi 45 menit"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			var rows []sqlc.ListSiswaUntukAbsensiRow
			var list []KehadiranSiswa
			for _, s := range c.siswa {
				id := uuid.New()
				rows = append(rows, sqlc.ListSiswaUntukAbsensiRow{SiswaID: id, NamaSiswa: s.nama, IsHadir: s.hadir, DurasiTambahan: s.durasi, BiayaTambahan: decimal.NewFromInt(s.biaya)})
				list = append(list, KehadiranSiswa{SiswaID: id, Hadir: s.jadiHadir, DurasiTambahan: s.jadiDurasi})
			}
			got := aktivitasKehadiran(KehadiranTersimpan{
				NamaMapel:   "Matematika",
				Tanggal:     time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC),
				MulaiMenit:  10 * 60,
				PertamaKali: c.pertamaKali,
				Perubahan:   susunPerubahanKehadiran(rows, list),
			})
			if got != c.want {
				t.Errorf("aktivitas = %q, seharusnya %q", got, c.want)
			}
		})
	}
}

func TestSimpanKehadiranTercatat(t *testing.T) {
	tutor := auth.Actor{UserID: uuid.New()}
	ya := true
	body := SimpanKehadiranRequest{Kehadiran: []KehadiranInput{{SiswaID: uuid.NewString(), StatusHadir: &ya}}}
	pertama := KehadiranTersimpan{NamaMapel: "Matematika", Tanggal: time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), MulaiMenit: 600, PertamaKali: true, Siswa: []SiswaPenilaian{{NamaSiswa: "Armin"}}}
	ulang := pertama
	ulang.PertamaKali = false

	cases := []struct {
		test string
		repo *fakeKehadiranRepo
		want []string
	}{
		{test: "tersimpan", repo: &fakeKehadiranRepo{hasil: pertama}, want: []string{"Mengisi absensi pertemuan Matematika 5 Jan 2027, 10.00: semua siswa hadir"}},
		{test: "tidak ada yang berubah", repo: &fakeKehadiranRepo{hasil: ulang}},
		{test: "gagal", repo: &fakeKehadiranRepo{err: ErrPertemuanSelesai}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			siswa, err := NewService(c.repo, aktivitas).SimpanKehadiran(context.Background(), tutor, uuid.New(), body)
			if (err != nil) != (c.repo.err != nil) {
				t.Fatalf("error = %v", err)
			}
			if err == nil && len(siswa) != 1 {
				t.Errorf("siswa = %v, seharusnya satu", siswa)
			}
			if !slices.Equal(aktivitas.tercatat, c.want) {
				t.Errorf("tercatat = %v, seharusnya %v", aktivitas.tercatat, c.want)
			}
			if len(c.want) > 0 && !slices.Equal(aktivitas.pelaku, []uuid.UUID{tutor.UserID}) {
				t.Errorf("pelaku = %v, seharusnya %v", aktivitas.pelaku, tutor.UserID)
			}
		})
	}
}
