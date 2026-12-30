package laporan

import (
	"context"
	"strings"
	"testing"

	"bimbelin/internal/sources/ai"
)

type fakePenulis struct {
	potongan []string
}

func (p fakePenulis) TulisStream(ctx context.Context, _ ai.Permintaan, kirim func(teks string) error) (ai.Hasil, error) {
	for _, teks := range p.potongan {
		if err := kirim(teks); err != nil {
			return ai.Hasil{}, err
		}
	}
	return ai.Hasil{Teks: strings.Join(p.potongan, "")}, nil
}

func bahanContoh(nicknameSiswa, catatan string) BahanLaporan {
	catatanBudi := "Rasyid sudah dibantu Rara minggu lalu."
	return BahanLaporan{
		NamaSiswa:     "Muhammad Rasyid",
		NicknameSiswa: nicknameSiswa,
		NamaMapel:     "Matematika",
		Pertemuan: []BahanPertemuan{
			{Tanggal: "2026-12-01", Penilaian: []BahanPenilaian{{NamaTutor: "Zahra Amelia", NicknameTutor: "Rara", Catatan: &catatan}}},
			{Tanggal: "2026-12-08", Penilaian: []BahanPenilaian{{NamaTutor: "Budi Santoso", NicknameTutor: "Tobi", Catatan: &catatanBudi}}},
			{Tanggal: "2026-12-15", Penilaian: []BahanPenilaian{{NamaTutor: "Zahra Amelia", NicknameTutor: "Rara"}}},
		},
	}
}

func TestSamaranMenyembunyikanNama(t *testing.T) {
	cases := []struct {
		test     string
		nickname string
		catatan  string
		want     string
	}{
		{
			test:     "nickname siswa dan tutor disamarkan",
			nickname: "Acil",
			catatan:  "acil makin lancar, kata kak Rara dan Tobi.",
			want:     "[SISWA] makin lancar, kata kak [TUTOR_1] dan [TUTOR_2].",
		},
		{
			test:     "nama lengkap dan potongannya tetap disamarkan",
			nickname: "Acil",
			catatan:  "Muhammad Rasyid dan Zahra latihan bareng, Rasyid teliti.",
			want:     "[SISWA] dan [TUTOR_1] latihan bareng, [SISWA] teliti.",
		},
		{
			test:     "nickname dua huruf tidak merusak kata biasa",
			nickname: "Di",
			catatan:  "Latihan di rumah sudah rutin.",
			want:     "Latihan di rumah sudah rutin.",
		},
		{
			test:     "nickname lebih dari satu kata disamarkan utuh",
			nickname: "Bang Acil",
			catatan:  "Bang Acil rajin, abang dan bang lain juga.",
			want:     "[SISWA] rajin, abang dan bang lain juga.",
		},
		{
			test:     "nickname di dalam kata lain dibiarkan",
			nickname: "Acil",
			catatan:  "Kacil bukan nama siswa.",
			want:     "Kacil bukan nama siswa.",
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			samar, _ := buatSamaran(bahanContoh(c.nickname, c.catatan))

			if got := *samar.Pertemuan[0].Penilaian[0].Catatan; got != c.want {
				t.Errorf("catatan = %q, seharusnya %q", got, c.want)
			}

			isi := susunIsiNarasi(samar, LaporanBaru{})
			for _, nama := range []string{"Muhammad", "Rasyid", "Acil", "Zahra", "Amelia", "Rara", "Budi", "Santoso", "Tobi"} {
				if strings.Contains(strings.ReplaceAll(isi, "Kacil", ""), nama) {
					t.Errorf("nama %q ikut terkirim ke AI:\n%s", nama, isi)
				}
			}
		})
	}
}

func TestTulisNarasiMemakaiNickname(t *testing.T) {
	const want = "Acil makin lancar bareng kak Rara. Kata kak Tobi, Acil juga teliti."

	cases := []struct {
		test     string
		potongan []string
	}{
		{
			test:     "penanda utuh",
			potongan: []string{"[SISWA] makin lancar bareng kak [TUTOR_1]. ", "Kata kak [TUTOR_2], [SISWA] juga teliti."},
		},
		{
			test:     "penanda terpotong di tengah stream",
			potongan: []string{"[SIS", "WA] makin lancar bareng kak [TUTOR", "_1", "]. Kata kak ", "[", "TUTOR_2], [SISWA", "] juga teliti."},
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			_, sm := buatSamaran(bahanContoh("Acil", "Latihan rutin."))
			var stream strings.Builder

			narasi, err := NewService(nil, fakePenulis{potongan: c.potongan}, &fakeAktivitas{}).TulisNarasi(context.Background(), NarasiSiap{samaran: sm}, func(teks string) error {
				stream.WriteString(teks)
				return nil
			})

			if err != nil {
				t.Fatalf("error = %v, seharusnya kosong", err)
			}
			if narasi != want {
				t.Errorf("narasi = %q, seharusnya %q", narasi, want)
			}
			if stream.String() != want {
				t.Errorf("stream = %q, seharusnya %q", stream.String(), want)
			}
		})
	}
}
