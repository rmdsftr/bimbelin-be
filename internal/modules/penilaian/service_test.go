package penilaian

import (
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/httpx"
)

func TestValidasiKehadiran(t *testing.T) {
	andini, ivana := uuid.New(), uuid.New()
	ya, tidak := true, false

	cases := []struct {
		test  string
		body  []KehadiranInput
		want  []KehadiranSiswa
		pesan string
	}{
		{
			test: "durasi tambahan default 0",
			body: []KehadiranInput{{SiswaID: andini.String(), StatusHadir: &ya}},
			want: []KehadiranSiswa{{SiswaID: andini, Hadir: true}},
		},
		{
			test: "durasi siswa yang tidak hadir otomatis 0",
			body: []KehadiranInput{
				{SiswaID: andini.String(), StatusHadir: &ya, DurasiTambahan: 30},
				{SiswaID: ivana.String(), StatusHadir: &tidak, DurasiTambahan: 30},
			},
			want: []KehadiranSiswa{{SiswaID: andini, Hadir: true, DurasiTambahan: 30}, {SiswaID: ivana}},
		},
		{
			test: "durasi tambahan paling besar",
			body: []KehadiranInput{{SiswaID: andini.String(), StatusHadir: &ya, DurasiTambahan: 1440}},
			want: []KehadiranSiswa{{SiswaID: andini, Hadir: true, DurasiTambahan: 1440}},
		},
		{
			test:  "durasi minus",
			body:  []KehadiranInput{{SiswaID: andini.String(), StatusHadir: &ya, DurasiTambahan: -1}},
			pesan: "Durasi tambahan siswa ke-1 tidak boleh minus",
		},
		{
			test:  "durasi melebihi sehari",
			body:  []KehadiranInput{{SiswaID: andini.String(), StatusHadir: &ya, DurasiTambahan: 1441}},
			pesan: "Durasi tambahan siswa ke-1 maksimal 1440 menit",
		},
		{
			test: "semua siswa tidak hadir",
			body: []KehadiranInput{
				{SiswaID: andini.String(), StatusHadir: &tidak},
				{SiswaID: ivana.String(), StatusHadir: &tidak},
			},
			pesan: "Tidak ada siswa yang hadir. Batalkan pertemuannya kalau memang tidak ada yang datang",
		},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			list, err := validasiKehadiran(SimpanKehadiranRequest{Kehadiran: c.body})
			if c.pesan == "" {
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(list, c.want) {
					t.Errorf("hasil = %+v, seharusnya %+v", list, c.want)
				}
				return
			}
			var appErr *httpx.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("err = %v, seharusnya AppError", err)
			}
			if appErr.Code() != http.StatusBadRequest || appErr.Reason != c.pesan {
				t.Errorf("respons = %d %q, seharusnya %q", appErr.Code(), appErr.Reason, c.pesan)
			}
		})
	}
}

func TestSusunUbahKehadiran(t *testing.T) {
	pertemuanID := uuid.New()
	baris := func(hadir bool, durasi int16, dinilai, ditagih bool) sqlc.ListSiswaUntukAbsensiRow {
		return sqlc.ListSiswaUntukAbsensiRow{
			ID:             uuid.New(),
			SiswaID:        uuid.New(),
			NamaSiswa:      "Budi",
			IsHadir:        hadir,
			DurasiTambahan: durasi,
			SudahDinilai:   dinilai,
			SudahDitagih:   ditagih,
		}
	}

	cases := []struct {
		test   string
		row    sqlc.ListSiswaUntukAbsensiRow
		hadir  bool
		durasi int16
		ubah   bool
		want   any
	}{
		{test: "tidak ada yang berubah", row: baris(true, 15, true, false), hadir: true, durasi: 15},
		{test: "durasi siswa yang sudah dinilai masih bisa diubah", row: baris(true, 0, true, false), hadir: true, durasi: 30, ubah: true},
		{test: "kehadiran berubah", row: baris(true, 30, false, false), ubah: true},
		{test: "kehadiran siswa yang sudah dinilai ditolak", row: baris(true, 0, true, false), want: new(*SiswaSudahDinilai)},
		{test: "kehadiran siswa yang sudah ditagih ditolak", row: baris(true, 0, false, true), want: new(*SiswaSudahDitagih)},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			list := []KehadiranSiswa{{SiswaID: c.row.SiswaID, Hadir: c.hadir, DurasiTambahan: c.durasi}}
			hasil, err := susunUbahKehadiran(pertemuanID, []sqlc.ListSiswaUntukAbsensiRow{c.row}, list)
			if c.want != nil {
				if err == nil || !errors.As(err, c.want) {
					t.Fatalf("error = %v, seharusnya %T", err, c.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !c.ubah {
				if len(hasil.Ids) > 0 {
					t.Errorf("hasil = %+v, seharusnya kosong", hasil)
				}
				return
			}
			if !slices.Equal(hasil.Ids, []uuid.UUID{c.row.ID}) || !slices.Equal(hasil.Hadir, []bool{c.hadir}) || !slices.Equal(hasil.DurasiTambahan, []int16{c.durasi}) {
				t.Errorf("hasil = %+v", hasil)
			}
		})
	}
}

func TestCekSudahMulai(t *testing.T) {
	tanggal := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	mulai := time.Date(2026, 12, 28, 7, 0, 0, 0, time.UTC)

	var belum *SesiBelumMulai
	if err := cekSudahMulai(tanggal, 14*60, mulai.Add(-time.Second)); !errors.As(err, &belum) {
		t.Fatalf("error = %v, seharusnya belum mulai", err)
	}
	if belum.Tanggal != "2026-12-28" || belum.JamMulai != "14:00" {
		t.Errorf("belum mulai = %+v", belum)
	}
	if err := cekSudahMulai(tanggal, 14*60, mulai); err != nil {
		t.Errorf("error = %v, seharusnya boleh tepat jam 14.00 WIB", err)
	}
}
