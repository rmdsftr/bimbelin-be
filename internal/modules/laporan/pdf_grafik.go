package laporan

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/signintech/gopdf"
)

const (
	keteranganGrafik   = "Angka di grafik adalah nilai rata-rata siswa di tiap pertemuan."
	minTitikGrafik     = 2
	maksAngkaGrafik    = 10
	maksTanggalGrafik  = 6
	batasBawahAngka    = 15
	selisihLembah      = 5.0
	nilaiTertinggi     = 100.0
	tinggiPlot         = 110.0
	ruangAtasPlot      = 16.0
	ruangBawahPlot     = 22.0
	lebarSumbu         = 18.0
	jarakSumbu         = 8.0
	ukuranKeterangan   = 10.0
	tinggiKeterangan   = 20.0
	ukuranHurufGrafik  = 9.0
	tinggiHurufGrafik  = 11.0
	jarakAngkaGrafik   = 5.0
	jarakTanggalGrafik = 6.0
	jedaGarisBantu     = 2.0
	jariTitik          = 2.6
	sudutTitik         = 6
	tebalGarisBantu    = 0.5
	tebalGarisNilai    = 1.4
)

type warnaPDF struct{ r, g, b uint8 }

type angkaGrafik struct {
	x, y, lebar float64
	teks        string
}

var (
	warnaTeks       = warnaPDF{0, 0, 0}
	warnaKertas     = warnaPDF{255, 255, 255}
	warnaSumbu      = warnaPDF{88, 97, 118}
	warnaGarisBantu = warnaPDF{221, 226, 238}
	warnaNilai      = warnaPDF{93, 113, 172}
	garisBantu      = [...]int{0, 25, 50, 75, 100}
)

func (p *penulisPDF) grafik(titik []TitikNilai) {
	if len(titik) < minTitikGrafik {
		return
	}

	const tinggiGrafik = ruangAtasPlot + tinggiPlot + ruangBawahPlot
	p.sediakan(tinggiBaris + jarakJudul + tinggiKeterangan + tinggiGrafik)
	p.judul("Perkembangan Nilai")
	p.huruf(hurufBiasa, ukuranKeterangan)
	p.warna(warnaSumbu)
	p.tulis(marginSamping, keteranganGrafik)
	p.y += tinggiKeterangan

	kiri := marginSamping + lebarSumbu + jarakSumbu
	lebarPlot := marginSamping + lebarIsi - kiri
	dasar := p.y + ruangAtasPlot + tinggiPlot
	posisiX := func(i int) float64 {
		return kiri + (float64(i)+0.5)/float64(len(titik))*lebarPlot
	}
	posisiY := func(nilai float64) float64 {
		return dasar - nilai/nilaiTertinggi*tinggiPlot
	}
	angka := p.susunAngka(titik, posisiX, posisiY)

	p.pdf.SaveGraphicsState()
	p.pdf.SetLineWidth(tebalGarisBantu)
	p.pdf.SetStrokeColor(warnaGarisBantu.r, warnaGarisBantu.g, warnaGarisBantu.b)
	for _, nilai := range garisBantu {
		y := posisiY(float64(nilai))
		p.pdf.Line(kiri, y, kiri+lebarPlot, y)
	}
	p.pdf.SetFillColor(warnaKertas.r, warnaKertas.g, warnaKertas.b)
	for _, a := range angka {
		p.pdf.RectFromUpperLeftWithStyle(a.x-jedaGarisBantu, a.y, a.lebar+2*jedaGarisBantu, tinggiHurufGrafik, "F")
	}

	p.pdf.SetLineWidth(tebalGarisNilai)
	p.pdf.SetStrokeColor(warnaNilai.r, warnaNilai.g, warnaNilai.b)
	for i := 1; i < len(titik); i++ {
		p.pdf.Line(posisiX(i-1), posisiY(float64(titik[i-1].Nilai)), posisiX(i), posisiY(float64(titik[i].Nilai)))
	}

	p.pdf.SetFillColor(warnaNilai.r, warnaNilai.g, warnaNilai.b)
	for i, t := range titik {
		x, y := posisiX(i), posisiY(float64(t.Nilai))
		if err := p.pdf.Rectangle(x-jariTitik, y-jariTitik, x+jariTitik, y+jariTitik, "F", jariTitik, sudutTitik); err != nil && p.err == nil {
			p.err = err
		}
	}
	p.pdf.RestoreGraphicsState()

	p.huruf(hurufBiasa, ukuranHurufGrafik)
	p.warna(warnaSumbu)
	for _, nilai := range garisBantu {
		p.tulisKotak(marginSamping, posisiY(float64(nilai))-tinggiHurufGrafik/2, lebarSumbu, gopdf.Right, strconv.Itoa(nilai))
	}
	jarakTanggal := int(math.Ceil(float64(len(titik)) / maksTanggalGrafik))
	for i := 0; i < len(titik); i += jarakTanggal {
		p.tulisTengah(posisiX(i), dasar+jarakTanggalGrafik, tanggalPendek(titik[i].Tanggal))
	}

	p.huruf(hurufTebal, ukuranHurufGrafik)
	p.warna(warnaTeks)
	for _, a := range angka {
		p.tulisKotak(a.x, a.y, a.lebar, gopdf.Center, a.teks)
	}

	p.huruf(hurufBiasa, ukuranHuruf)
	p.y += tinggiGrafik + jarakBagian
}

func (p *penulisPDF) susunAngka(titik []TitikNilai, posisiX func(int) float64, posisiY func(float64) float64) []angkaGrafik {
	p.huruf(hurufTebal, ukuranHurufGrafik)
	daftar := make([]angkaGrafik, 0, min(len(titik), maksAngkaGrafik))
	for i, t := range titik {
		if len(titik) > maksAngkaGrafik && i > 0 && i < len(titik)-1 {
			continue
		}
		teks := strconv.Itoa(int(t.Nilai))
		lebar := p.lebar(teks)
		y := posisiY(float64(t.Nilai))
		if angkaDiAtas(titik, i) {
			y -= jarakAngkaGrafik + tinggiHurufGrafik
		} else {
			y += jarakAngkaGrafik
		}
		daftar = append(daftar, angkaGrafik{x: posisiX(i) - lebar/2, y: y, lebar: lebar, teks: teks})
	}
	return daftar
}

func angkaDiAtas(titik []TitikNilai, i int) bool {
	nilai := titik[i].Nilai
	if nilai < batasBawahAngka {
		return true
	}
	sebelum, sesudah := nilai, nilai
	if i > 0 {
		sebelum = titik[i-1].Nilai
	}
	if i < len(titik)-1 {
		sesudah = titik[i+1].Nilai
	}
	return float64(sebelum+sesudah)/2-float64(nilai) < selisihLembah
}

func (p *penulisPDF) warna(w warnaPDF) {
	p.pdf.SetTextColor(w.r, w.g, w.b)
}

func (p *penulisPDF) tulisKotak(x, y, lebar float64, rata int, teks string) {
	p.pdf.SetXY(x, y)
	err := p.pdf.CellWithOption(&gopdf.Rect{W: lebar, H: tinggiHurufGrafik}, teks, gopdf.CellOption{Align: rata | gopdf.Middle})
	if err != nil && p.err == nil {
		p.err = err
	}
}

func (p *penulisPDF) tulisTengah(tengah, y float64, teks string) {
	lebar := p.lebar(teks)
	p.tulisKotak(tengah-lebar/2, y, lebar, gopdf.Center, teks)
}

func tanggalPendek(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Day(), namaBulan[t.Month()-1][:3])
}
