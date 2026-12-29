package laporan

import (
	"testing"
	"time"
)

func titikContoh(nilai ...int32) []TitikNilai {
	titik := make([]TitikNilai, 0, len(nilai))
	for i, n := range nilai {
		titik = append(titik, TitikNilai{Tanggal: time.Date(2026, time.December, 1+i, 0, 0, 0, 0, time.UTC), Nilai: n})
	}
	return titik
}

func TestGrafik(t *testing.T) {
	const tinggiBagian = tinggiBaris + jarakJudul + tinggiKeterangan + ruangAtasPlot + tinggiPlot + ruangBawahPlot + jarakBagian

	cases := []struct {
		test        string
		titik       []TitikNilai
		mulai       float64
		wantHalaman int
		wantY       float64
	}{
		{test: "tanpa nilai tidak digambar", mulai: 300, wantHalaman: 1, wantY: 300},
		{test: "satu pertemuan tidak digambar", titik: titikContoh(80), mulai: 300, wantHalaman: 1, wantY: 300},
		{test: "dua pertemuan digambar", titik: titikContoh(0, 100), mulai: 300, wantHalaman: 1, wantY: 300 + tinggiBagian},
		{test: "tiga puluh pertemuan digambar", titik: titikContoh(make([]int32, 30)...), mulai: 300, wantHalaman: 1, wantY: 300 + tinggiBagian},
		{test: "pindah halaman kalau sisa tempat kurang", titik: titikContoh(70, 80), mulai: batasBawah - 100, wantHalaman: 2, wantY: awalIsi + tinggiBagian},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			p, err := mulaiPDF()
			if err != nil {
				t.Fatal(err)
			}
			p.y = c.mulai

			p.grafik(c.titik)

			if p.err != nil {
				t.Fatalf("error = %v, seharusnya kosong", p.err)
			}
			if got := p.pdf.GetNumberOfPages(); got != c.wantHalaman {
				t.Errorf("jumlah halaman = %d, seharusnya %d", got, c.wantHalaman)
			}
			if p.y != c.wantY {
				t.Errorf("posisi akhir = %.2f, seharusnya %.2f", p.y, c.wantY)
			}
		})
	}
}

func TestAngkaDiAtas(t *testing.T) {
	cases := []struct {
		test  string
		titik []TitikNilai
		want  bool
	}{
		{test: "garis naik", titik: titikContoh(70, 75, 80), want: true},
		{test: "puncak", titik: titikContoh(70, 90, 70), want: true},
		{test: "lembah", titik: titikContoh(80, 60, 80), want: false},
		{test: "lembah dekat garis nol", titik: titikContoh(80, 10, 80), want: true},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := angkaDiAtas(c.titik, 1); got != c.want {
				t.Errorf("angka di atas = %v, seharusnya %v", got, c.want)
			}
		})
	}
}
