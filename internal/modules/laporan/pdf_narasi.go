package laporan

import (
	"regexp"
	"strings"
)

var polaTebal = regexp.MustCompile(`\*\*(\S|\S[^\n]*?\S)\*\*`)

type potonganTeks struct {
	teks  string
	tebal bool
}

func pisahTebal(teks string) []potonganTeks {
	var hasil []potonganTeks
	akhir := 0
	for _, posisi := range polaTebal.FindAllStringSubmatchIndex(teks, -1) {
		hasil = sambung(hasil, potonganTeks{teks: teks[akhir:posisi[0]]})
		hasil = sambung(hasil, potonganTeks{teks: teks[posisi[2]:posisi[3]], tebal: true})
		akhir = posisi[1]
	}
	return sambung(hasil, potonganTeks{teks: teks[akhir:]})
}

func sambung(baris []potonganTeks, tambahan ...potonganTeks) []potonganTeks {
	hasil := append([]potonganTeks(nil), baris...)
	for _, t := range tambahan {
		if t.teks == "" {
			continue
		}
		if n := len(hasil); n > 0 && hasil[n-1].tebal == t.tebal {
			hasil[n-1].teks += t.teks
			continue
		}
		hasil = append(hasil, t)
	}
	return hasil
}

func pisahKata(potongan []potonganTeks) [][]potonganTeks {
	var hasil [][]potonganTeks
	var kata []potonganTeks
	for _, pt := range potongan {
		for i, bagian := range strings.Split(pt.teks, " ") {
			if i > 0 && len(kata) > 0 {
				hasil = append(hasil, kata)
				kata = nil
			}
			kata = sambung(kata, potonganTeks{teks: bagian, tebal: pt.tebal})
		}
	}
	if len(kata) > 0 {
		hasil = append(hasil, kata)
	}
	return hasil
}

func spasiAntara(kiri, kanan []potonganTeks) potonganTeks {
	return potonganTeks{teks: " ", tebal: kiri[len(kiri)-1].tebal && kanan[0].tebal}
}

func (p *penulisPDF) hurufPotongan(tebal bool) {
	jenis := hurufBiasa
	if tebal {
		jenis = hurufTebal
	}
	p.huruf(jenis, ukuranHuruf)
}

func (p *penulisPDF) lebarPotongan(baris []potonganTeks) float64 {
	total := 0.0
	for _, pt := range baris {
		p.hurufPotongan(pt.tebal)
		total += p.lebar(pt.teks)
	}
	return total
}

func (p *penulisPDF) saringPotongan(potongan []potonganTeks) []potonganTeks {
	var hasil []potonganTeks
	for _, pt := range potongan {
		p.hurufPotongan(pt.tebal)
		hasil = sambung(hasil, potonganTeks{teks: p.saring(pt.teks), tebal: pt.tebal})
	}
	return hasil
}

func (p *penulisPDF) pecahNarasi(teks string, maks float64) [][]potonganTeks {
	var hasil [][]potonganTeks
	var sekarang []potonganTeks
	for _, kata := range pisahKata(p.saringPotongan(pisahTebal(teks))) {
		gabung := kata
		if len(sekarang) > 0 {
			gabung = sambung(sekarang, append([]potonganTeks{spasiAntara(sekarang, kata)}, kata...)...)
		}
		if p.lebarPotongan(gabung) <= maks {
			sekarang = gabung
			continue
		}
		if len(sekarang) > 0 {
			hasil = append(hasil, sekarang)
		}
		sekarang = nil
		for _, pt := range kata {
			for _, r := range pt.teks {
				huruf := potonganTeks{teks: string(r), tebal: pt.tebal}
				if len(sekarang) > 0 && p.lebarPotongan(sambung(sekarang, huruf)) > maks {
					hasil = append(hasil, sekarang)
					sekarang = nil
				}
				sekarang = sambung(sekarang, huruf)
			}
		}
	}
	if len(sekarang) > 0 {
		hasil = append(hasil, sekarang)
	}
	return hasil
}

func (p *penulisPDF) narasi(teks string) {
	for _, bagian := range strings.Split(strings.ReplaceAll(teks, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(bagian) == "" {
			continue
		}
		for _, baris := range p.pecahNarasi(bagian, lebarIsi) {
			p.sediakan(tinggiBaris)
			x := marginSamping
			for _, pt := range baris {
				p.hurufPotongan(pt.tebal)
				p.tulis(x, pt.teks)
				x += p.lebar(pt.teks)
			}
			p.y += tinggiBaris
		}
		p.y += jarakParagraf
	}
	p.huruf(hurufBiasa, ukuranHuruf)
}
