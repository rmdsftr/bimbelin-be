package laporan

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/signintech/gopdf"
)

const (
	lebarHalaman    = 595.32
	tinggiHalaman   = 841.92
	marginSamping   = 64.0
	awalIsi         = 108.0
	batasBawah      = tinggiHalaman - 60
	lebarIsi        = lebarHalaman - 2*marginSamping
	ukuranHuruf     = 12.0
	ukuranJudul     = 12.0
	tinggiBaris     = 16.0
	jarakParagraf   = 7.0
	jarakBagian     = 14.0
	posisiTitikDua  = marginSamping + 116
	posisiNilai     = posisiTitikDua + 10
	hurufBiasa      = "biasa"
	hurufTebal      = "tebal"
	kotakTemplate   = "/MediaBox"
	jarakNomorTeks  = 6.0
	barisSetelahSub = 2
)

//go:embed laporan_template.pdf
var templatePDF []byte

//go:embed font/Carlito-Regular.ttf
var fontBiasa []byte

//go:embed font/Carlito-Bold.ttf
var fontTebal []byte

var namaBulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

type penulisPDF struct {
	pdf      *gopdf.GoPdf
	template int
	y        float64
	err      error
}

func buatPDF(d DataPDF) (isi []byte, err error) {
	defer func() {
		if p := recover(); p != nil {
			isi, err = nil, fmt.Errorf("buat pdf laporan: %v", p)
		}
	}()

	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: gopdf.Rect{W: lebarHalaman, H: tinggiHalaman}})
	if err := pdf.AddTTFFontData(hurufBiasa, fontBiasa); err != nil {
		return nil, fmt.Errorf("muat font biasa: %w", err)
	}
	if err := pdf.AddTTFFontData(hurufTebal, fontTebal); err != nil {
		return nil, fmt.Errorf("muat font tebal: %w", err)
	}

	var sumber io.ReadSeeker = bytes.NewReader(templatePDF)
	p := &penulisPDF{pdf: pdf}
	pdf.AddPage()
	p.template = pdf.ImportPageStream(&sumber, 1, kotakTemplate)
	p.pasangTemplate()

	p.judul("Data Siswa")
	p.data("Nama Siswa", d.NamaSiswa)
	p.data("Kelas / Jenjang", fmt.Sprintf("%d / %s", d.Kelas, d.NamaJenjang))
	p.data("Sekolah", d.Sekolah)
	p.y += jarakBagian

	p.judul("Ringkasan Pertemuan")
	p.data("Mata Pelajaran", d.NamaMapel)
	p.data("Periode", tanggalIndonesia(d.PeriodeMulai)+" - "+tanggalIndonesia(d.PeriodeSelesai))
	p.data("Jumlah Pertemuan", strconv.FormatInt(d.JumlahPertemuan, 10))
	p.daftar("Materi", d.Materi)
	p.y += jarakBagian

	p.judul("Hasil Bimbingan Belajar")
	p.paragraf(d.Narasi)

	if p.err != nil {
		return nil, fmt.Errorf("tulis pdf laporan: %w", p.err)
	}
	isi, err = pdf.GetBytesPdfReturnErr()
	if err != nil {
		return nil, fmt.Errorf("susun pdf laporan: %w", err)
	}
	return isi, nil
}

func (p *penulisPDF) pasangTemplate() {
	p.pdf.UseImportedTemplate(p.template, 0, 0, lebarHalaman, tinggiHalaman)
	p.y = awalIsi
}

func (p *penulisPDF) sediakan(tinggi float64) {
	if p.y+tinggi > batasBawah {
		p.pdf.AddPage()
		p.pasangTemplate()
	}
}

func (p *penulisPDF) huruf(jenis string, ukuran float64) {
	if err := p.pdf.SetFont(jenis, "", ukuran); err != nil && p.err == nil {
		p.err = err
	}
}

func (p *penulisPDF) tulis(x float64, teks string) {
	if teks == "" {
		return
	}
	p.pdf.SetXY(x, p.y)
	if err := p.pdf.Cell(nil, teks); err != nil && p.err == nil {
		p.err = err
	}
}

func (p *penulisPDF) lebar(teks string) float64 {
	w, err := p.pdf.MeasureTextWidth(teks)
	if err != nil && p.err == nil {
		p.err = err
	}
	return w
}

func (p *penulisPDF) judul(teks string) {
	p.sediakan((barisSetelahSub + 1) * tinggiBaris)
	p.huruf(hurufTebal, ukuranJudul)
	p.tulis(marginSamping, teks)
	p.y += tinggiBaris + 3
	p.huruf(hurufBiasa, ukuranHuruf)
}

func (p *penulisPDF) label(teks string) {
	p.tulis(marginSamping, teks)
	p.tulis(posisiTitikDua, ":")
}

func (p *penulisPDF) data(label, nilai string) {
	p.sediakan(tinggiBaris)
	p.label(label)
	p.baris(posisiNilai, p.pecah(nilai, marginSamping+lebarIsi-posisiNilai))
}

func (p *penulisPDF) daftar(label string, isi []string) {
	if len(isi) == 0 {
		p.data(label, "-")
		return
	}
	p.sediakan(tinggiBaris)
	p.label(label)

	x := posisiNilai + p.lebar(strconv.Itoa(len(isi))+".") + jarakNomorTeks
	for i, teks := range isi {
		p.sediakan(tinggiBaris)
		p.tulis(posisiNilai, strconv.Itoa(i+1)+".")
		p.baris(x, p.pecah(teks, marginSamping+lebarIsi-x))
	}
}

func (p *penulisPDF) paragraf(teks string) {
	for _, bagian := range strings.Split(strings.ReplaceAll(teks, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(bagian) == "" {
			continue
		}
		p.baris(marginSamping, p.pecah(bagian, lebarIsi))
		p.y += jarakParagraf
	}
}

func (p *penulisPDF) baris(x float64, daftar []string) {
	for _, teks := range daftar {
		p.sediakan(tinggiBaris)
		p.tulis(x, teks)
		p.y += tinggiBaris
	}
}

func (p *penulisPDF) pecah(teks string, maks float64) []string {
	var hasil []string
	sekarang := ""
	for _, kata := range strings.Fields(p.saring(teks)) {
		gabung := kata
		if sekarang != "" {
			gabung = sekarang + " " + kata
		}
		if p.lebar(gabung) <= maks {
			sekarang = gabung
			continue
		}
		if sekarang != "" {
			hasil = append(hasil, sekarang)
		}
		sekarang = ""
		for _, r := range kata {
			if sekarang != "" && p.lebar(sekarang+string(r)) > maks {
				hasil = append(hasil, sekarang)
				sekarang = ""
			}
			sekarang += string(r)
		}
	}
	if sekarang != "" || len(hasil) == 0 {
		hasil = append(hasil, sekarang)
	}
	return hasil
}

func (p *penulisPDF) saring(teks string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		ada, err := p.pdf.IsCurrFontContainGlyph(r)
		if err != nil || !ada || !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, teks)
}

func tanggalIndonesia(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), namaBulan[t.Month()-1], t.Year())
}

func namaFilePDF(namaSiswa string, periodeSelesai time.Time) string {
	var sb strings.Builder
	for _, r := range strings.ToLower(namaSiswa) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			sb.WriteRune(r)
		case sb.Len() > 0 && !strings.HasSuffix(sb.String(), "-"):
			sb.WriteByte('-')
		}
	}
	nama := strings.Trim(sb.String(), "-")
	if nama == "" {
		nama = "siswa"
	}
	return "laporan-" + nama + "-" + periodeSelesai.Format("2006-01-02") + ".pdf"
}
