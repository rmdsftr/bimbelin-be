package laporan

import (
	"slices"
	"strings"
	"testing"
)

func TestPisahTebal(t *testing.T) {
	cases := []struct {
		test string
		teks string
		want []potonganTeks
	}{
		{
			test: "tanpa bintang",
			teks: "Sudah lancar.",
			want: []potonganTeks{{teks: "Sudah lancar."}},
		},
		{
			test: "nama materi di tengah kalimat",
			teks: "Materi **Kalkulus Dasar**, lalu **Peluang**.",
			want: []potonganTeks{{teks: "Materi "}, {teks: "Kalkulus Dasar", tebal: true}, {teks: ", lalu "}, {teks: "Peluang", tebal: true}, {teks: "."}},
		},
		{
			test: "bintang tanpa pasangan dibiarkan",
			teks: "Materi **Kalkulus sudah lancar.",
			want: []potonganTeks{{teks: "Materi **Kalkulus sudah lancar."}},
		},
		{
			test: "bintang yang diapit spasi dibiarkan",
			teks: "2 ** 3 ** 4",
			want: []potonganTeks{{teks: "2 ** 3 ** 4"}},
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := pisahTebal(c.teks); !slices.Equal(got, c.want) {
				t.Errorf("potongan = %+v, seharusnya %+v", got, c.want)
			}
		})
	}
}

func TestPecahNarasi(t *testing.T) {
	cases := []struct {
		test  string
		teks  string
		tebal string
	}{
		{
			test:  "tebal terbawa ke baris berikutnya",
			teks:  "Ia sudah menguasai **Persamaan Linear Dua Variabel dan Sistem Pertidaksamaan Kuadrat Lanjutan untuk Kelas Sepuluh**, lalu lanjut.",
			tebal: "Persamaan Linear Dua Variabel dan Sistem Pertidaksamaan Kuadrat Lanjutan untuk Kelas Sepuluh",
		},
		{
			test:  "kata yang lebih panjang dari satu baris",
			teks:  "Materi **" + strings.Repeat("panjang", 30) + "** selesai.",
			tebal: strings.Repeat("panjang", 30),
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			p, err := mulaiPDF()
			if err != nil {
				t.Fatal(err)
			}

			daftar := p.pecahNarasi(c.teks, lebarIsi)
			if len(daftar) < 2 {
				t.Fatalf("jumlah baris = %d, seharusnya lebih dari 1", len(daftar))
			}

			var tebal strings.Builder
			for i, baris := range daftar {
				if lebar := p.lebarPotongan(baris); lebar > lebarIsi {
					t.Errorf("lebar baris %d = %.2f, seharusnya paling besar %.2f", i+1, lebar, lebarIsi)
				}
				for _, pt := range baris {
					if pt.tebal {
						tebal.WriteString(pt.teks)
					}
				}
			}
			tanpaSpasi := func(teks string) string { return strings.ReplaceAll(teks, " ", "") }
			if got := tanpaSpasi(tebal.String()); got != tanpaSpasi(c.tebal) {
				t.Errorf("teks tebal = %q, seharusnya %q", got, tanpaSpasi(c.tebal))
			}
			if p.err != nil {
				t.Errorf("error = %v, seharusnya kosong", p.err)
			}
		})
	}
}
