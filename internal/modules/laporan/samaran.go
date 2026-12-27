package laporan

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	penandaSiswa      = "[SISWA]"
	minHurufNama      = 3
	keteranganPenanda = "Nama siswa ditulis [SISWA] dan nama tutor ditulis [TUTOR_1], [TUTOR_2], dan seterusnya. Tulis penanda itu persis apa adanya di narasi."
)

type samaran struct {
	penanda []penanda
	varian  []varianNama
}

type penanda struct {
	teks string
	asli string
}

type varianNama struct {
	kata    []rune
	penanda string
}

func buatSamaran(b BahanLaporan) (BahanLaporan, *samaran) {
	s := &samaran{}
	s.daftar(b.NamaSiswa, b.NicknameSiswa, penandaSiswa)

	tutor := make(map[string]string)
	for _, p := range b.Pertemuan {
		for _, pn := range p.Penilaian {
			kunci := kunciNama(pn.NamaTutor)
			if _, ada := tutor[kunci]; ada {
				continue
			}
			ph := fmt.Sprintf("[TUTOR_%d]", len(tutor)+1)
			tutor[kunci] = ph
			s.daftar(pn.NamaTutor, pn.NicknameTutor, ph)
		}
	}
	sort.SliceStable(s.varian, func(i, j int) bool { return len(s.varian[i].kata) > len(s.varian[j].kata) })

	hasil := BahanLaporan{
		NamaSiswa: penandaSiswa,
		NamaMapel: b.NamaMapel,
		Pertemuan: make([]BahanPertemuan, 0, len(b.Pertemuan)),
	}
	for _, p := range b.Pertemuan {
		pertemuan := BahanPertemuan{Tanggal: p.Tanggal, Penilaian: make([]BahanPenilaian, 0, len(p.Penilaian))}
		for _, pn := range p.Penilaian {
			penilaian := BahanPenilaian{
				NamaTutor: tutor[kunciNama(pn.NamaTutor)],
				Catatan:   s.samarkanOpsional(pn.Catatan),
				Materi:    make([]BahanMateri, 0, len(pn.Materi)),
			}
			for _, m := range pn.Materi {
				materi := BahanMateri{MateriID: m.MateriID, Topik: m.Topik, Komponen: make([]BahanKomponen, 0, len(m.Komponen))}
				for _, k := range m.Komponen {
					materi.Komponen = append(materi.Komponen, BahanKomponen{
						Komponen: s.samarkan(k.Komponen),
						Capaian:  s.samarkanOpsional(k.Capaian),
						Nilai:    k.Nilai,
					})
				}
				penilaian.Materi = append(penilaian.Materi, materi)
			}
			pertemuan.Penilaian = append(pertemuan.Penilaian, penilaian)
		}
		hasil.Pertemuan = append(hasil.Pertemuan, pertemuan)
	}
	return hasil, s
}

func kunciNama(nama string) string {
	return strings.ToLower(strings.Join(strings.Fields(nama), " "))
}

func (s *samaran) daftar(nama, nickname, ph string) {
	panggilan := strings.Join(strings.Fields(nickname), " ")
	s.penanda = append(s.penanda, penanda{teks: ph, asli: panggilan})
	if utf8.RuneCountInString(panggilan) >= minHurufNama {
		s.tambahVarian(panggilan, ph)
	}

	kata := strings.Fields(nama)
	if len(kata) == 0 {
		return
	}
	s.tambahVarian(strings.Join(kata, " "), ph)
	for _, k := range kata {
		if utf8.RuneCountInString(k) >= minHurufNama {
			s.tambahVarian(k, ph)
		}
	}
}

func (s *samaran) tambahVarian(teks, ph string) {
	kata := []rune(strings.ToLower(teks))
	for _, v := range s.varian {
		if string(v.kata) == string(kata) {
			return
		}
	}
	s.varian = append(s.varian, varianNama{kata: kata, penanda: ph})
}

func (s *samaran) samarkanOpsional(teks *string) *string {
	if teks == nil {
		return nil
	}
	hasil := s.samarkan(*teks)
	return &hasil
}

func (s *samaran) samarkan(teks string) string {
	r := []rune(teks)
	var sb strings.Builder
	for i := 0; i < len(r); {
		if i == 0 || !bagianKata(r[i-1]) {
			if ph, n := s.cocokNama(r, i); n > 0 {
				sb.WriteString(ph)
				i += n
				continue
			}
		}
		sb.WriteRune(r[i])
		i++
	}
	return sb.String()
}

func (s *samaran) cocokNama(r []rune, i int) (string, int) {
	for _, v := range s.varian {
		n := len(v.kata)
		if i+n > len(r) || (i+n < len(r) && bagianKata(r[i+n])) {
			continue
		}
		sama := true
		for j, c := range v.kata {
			if unicode.ToLower(r[i+j]) != c {
				sama = false
				break
			}
		}
		if sama {
			return v.penanda, n
		}
	}
	return "", 0
}

func bagianKata(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func (s *samaran) pulihkan(teks string) string {
	var sb strings.Builder
	for i := 0; i < len(teks); {
		if teks[i] == '[' {
			if asli, n := s.penandaDi(teks[i:]); n > 0 {
				sb.WriteString(asli)
				i += n
				continue
			}
		}
		sb.WriteByte(teks[i])
		i++
	}
	return sb.String()
}

func (s *samaran) penandaDi(teks string) (string, int) {
	for _, p := range s.penanda {
		if len(teks) >= len(p.teks) && strings.EqualFold(teks[:len(p.teks)], p.teks) {
			return p.asli, len(p.teks)
		}
	}
	return "", 0
}

func (s *samaran) awalPenanda(ekor string) bool {
	for _, p := range s.penanda {
		if len(ekor) <= len(p.teks) && strings.EqualFold(ekor, p.teks[:len(ekor)]) {
			return true
		}
	}
	return false
}

type pemulih struct {
	s     *samaran
	tahan string
	maks  int
}

func (s *samaran) pemulih() *pemulih {
	p := &pemulih{s: s}
	for _, ph := range s.penanda {
		p.maks = max(p.maks, len(ph.teks))
	}
	return p
}

func (p *pemulih) tambah(potongan string) string {
	teks := p.tahan + potongan
	p.tahan = ""
	if i := strings.LastIndexByte(teks, '['); i >= 0 {
		ekor := teks[i:]
		if len(ekor) < p.maks && !strings.Contains(ekor, "]") && p.s.awalPenanda(ekor) {
			p.tahan = ekor
			teks = teks[:i]
		}
	}
	return p.s.pulihkan(teks)
}

func (p *pemulih) akhir() string {
	teks := p.tahan
	p.tahan = ""
	return p.s.pulihkan(teks)
}
