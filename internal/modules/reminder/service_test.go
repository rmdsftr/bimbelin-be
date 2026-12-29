package reminder

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/sources/mailer"
)

type fakeRepo struct {
	tutor   []Tutor
	err     error
	tanggal time.Time
}

func (r *fakeRepo) ListTutorMengajar(ctx context.Context, tanggal time.Time) ([]Tutor, error) {
	r.tanggal = tanggal
	return r.tutor, r.err
}

type fakeEmail struct {
	terkirim []mailer.Surat
}

func (f *fakeEmail) Kirim(s mailer.Surat) {
	f.terkirim = append(f.terkirim, s)
}

var besok = time.Date(2026, 12, 30, jamKirim, 0, 0, 0, zonaWIB)

func TestKirimReminder(t *testing.T) {
	andi := Tutor{ID: uuid.New(), Email: "andi", Kelas: []Kelas{{NamaMapel: "Matematika"}, {NamaMapel: "Fisika"}}}
	budi := Tutor{ID: uuid.New(), Email: "budi", Kelas: []Kelas{{NamaMapel: "Matematika"}}}
	cases := []struct {
		test  string
		tutor []Tutor
		err   error
		want  []string
	}{
		{test: "satu email per tutor", tutor: []Tutor{andi, budi}, want: []string{"andi", "budi"}},
		{test: "besok tidak ada kelas"},
		{test: "database gagal", err: errors.New("database mati")},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := &fakeRepo{tutor: c.tutor, err: c.err}
			email := &fakeEmail{}
			if err := NewService(repo, email).KirimReminder(context.Background(), besok); !errors.Is(err, c.err) {
				t.Fatalf("err = %v, seharusnya %v", err, c.err)
			}
			if !repo.tanggal.Equal(besok) {
				t.Errorf("tanggal = %v", repo.tanggal)
			}

			var penerima, kunci []string
			for _, s := range email.terkirim {
				penerima = append(penerima, s.Kepada)
				kunci = append(kunci, s.Kunci)
			}
			if !slices.Equal(penerima, c.want) {
				t.Errorf("penerima = %v, seharusnya %v", penerima, c.want)
			}
			slices.Sort(kunci)
			if len(slices.Compact(kunci)) != len(c.want) {
				t.Errorf("kunci tidak unik: %v", kunci)
			}
		})
	}
}

func TestSuratReminder(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	s := suratReminder(Tutor{
		ID:       id,
		Nickname: "Andi",
		Email:    "andi@gmail.com",
		Role:     "tutor",
		Kelas: []Kelas{
			{NamaMapel: "Matematika", Lokasi: "Kopkit", MulaiMenit: 9 * 60, DurasiMenit: 90, JumlahSiswa: 2},
			{NamaMapel: "Fisika", MulaiMenit: 13 * 60, DurasiMenit: 45, JumlahSiswa: 30},
		},
	}, besok)

	if s.Judul != "Reminder jadwal mengajar" {
		t.Errorf("judul = %q", s.Judul)
	}
	if s.Isi != "Besok Rabu, 30 Des 2026, kamu mengajar 2 kelas." {
		t.Errorf("isi = %q", s.Isi)
	}
	if s.Cuplikan != "Besok 2 kelas, mulai 09.00" {
		t.Errorf("cuplikan = %q", s.Cuplikan)
	}
	if s.Tujuan != "/tutor/pertemuan" {
		t.Errorf("tujuan = %q", s.Tujuan)
	}
	if s.Kunci != "reminder/2026-12-30/"+id.String() {
		t.Errorf("kunci = %q", s.Kunci)
	}
	want := []mailer.Baris{
		{Label: "09.00 – 10.30", Nilai: "Matematika", Tambahan: "Kopkit\n2 siswa"},
		{Label: "13.00 – 13.45", Nilai: "Fisika", Tambahan: "30 siswa"},
	}
	if !slices.Equal(s.Rincian, want) {
		t.Errorf("rincian = %+v", s.Rincian)
	}

	if s := suratReminder(Tutor{Role: "owner", Kelas: []Kelas{{}}}, besok); s.Tujuan != "/owner/pertemuan" {
		t.Errorf("tujuan owner = %q", s.Tujuan)
	}
}
