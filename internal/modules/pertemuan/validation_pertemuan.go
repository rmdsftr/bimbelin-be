package pertemuan

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

const menitSehari = 24 * 60

var (
	zonaWIB      = time.FixedZone("WIB", 7*60*60)
	batasNominal = decimal.New(1, 16)
)

func validasiPertemuanBaru(a identity.Actor, body CreatePertemuanRequest) (NewPertemuan, error) {
	if body.MapelID < 1 {
		return NewPertemuan{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}

	siswaIDs, err := validasiSiswa(body.Siswa)
	if err != nil {
		return NewPertemuan{}, err
	}

	tutor, err := tutorPertemuanBaru(a, body.Tutor)
	if err != nil {
		return NewPertemuan{}, err
	}

	tanggal, err := validasiTanggal(body.Tanggal)
	if err != nil {
		return NewPertemuan{}, err
	}
	if tanggal.Before(hariIniWIB(time.Now())) {
		return NewPertemuan{}, httpx.BadRequest("Tanggal pertemuan tidak boleh sebelum hari ini", nil)
	}

	mulai, err := validasiJamMulai(body.JamMulai)
	if err != nil {
		return NewPertemuan{}, err
	}

	if err := validasiDurasi(body.DurasiMenit); err != nil {
		return NewPertemuan{}, err
	}
	if mulai+int(body.DurasiMenit) > menitSehari {
		return NewPertemuan{}, httpx.BadRequest("Pertemuan tidak boleh melewati tengah malam", nil)
	}

	lokasi, err := validasiLokasi(body.Lokasi)
	if err != nil {
		return NewPertemuan{}, err
	}

	return NewPertemuan{
		MapelID:     body.MapelID,
		SiswaIDs:    siswaIDs,
		Tutor:       tutor,
		Tanggal:     tanggal,
		MulaiMenit:  mulai,
		DurasiMenit: body.DurasiMenit,
		Lokasi:      lokasi,
		Catatan:     opsional(body.Catatan),
		CreatedBy:   a.UserID,
	}, nil
}

func validasiUbahPertemuan(id uuid.UUID, body UbahPertemuanRequest) (UbahPertemuan, error) {
	if !body.Tanggal.Set && !body.JamMulai.Set && !body.DurasiMenit.Set && !body.Lokasi.Set && !body.Catatan.Set {
		return UbahPertemuan{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahPertemuan{PertemuanID: id}

	if body.Tanggal.Set {
		tanggal, err := validasiTanggal(body.Tanggal.V)
		if err != nil {
			return UbahPertemuan{}, err
		}
		u.Tanggal = &tanggal
	}

	if body.JamMulai.Set {
		mulai, err := validasiJamMulai(body.JamMulai.V)
		if err != nil {
			return UbahPertemuan{}, err
		}
		u.MulaiMenit = &mulai
	}

	if body.DurasiMenit.Set {
		if err := validasiDurasi(body.DurasiMenit.V); err != nil {
			return UbahPertemuan{}, err
		}
		u.DurasiMenit = &body.DurasiMenit.V
	}

	if body.Lokasi.Set {
		lokasi, err := validasiLokasi(body.Lokasi.V)
		if err != nil {
			return UbahPertemuan{}, err
		}
		u.Lokasi = &lokasi
	}

	if body.Catatan.Set {
		u.SetCatatan = true
		u.Catatan = opsional(body.Catatan.V)
	}

	return u, nil
}

func validasiTanggal(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, httpx.BadRequest("Tanggal wajib diisi", nil)
	}
	tanggal, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, httpx.BadRequest("Format tanggal harus YYYY-MM-DD", err)
	}
	return tanggal, nil
}

func validasiJamMulai(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, httpx.BadRequest("Jam mulai wajib diisi", nil)
	}
	jam, err := time.Parse("15:04", raw)
	if err != nil {
		return 0, httpx.BadRequest("Format jam mulai harus HH:MM", err)
	}
	return jam.Hour()*60 + jam.Minute(), nil
}

func validasiDurasi(menit int16) error {
	if menit == 0 {
		return httpx.BadRequest("Durasi wajib diisi", nil)
	}
	if menit < 0 {
		return httpx.BadRequest("Durasi minimal 1 menit", nil)
	}
	return nil
}

func validasiLokasi(raw string) (string, error) {
	lokasi := strings.TrimSpace(raw)
	if lokasi == "" {
		return "", httpx.BadRequest("Lokasi wajib diisi", nil)
	}
	if utf8.RuneCountInString(lokasi) > 255 {
		return "", httpx.BadRequest("Lokasi maksimal 255 karakter", nil)
	}
	return lokasi, nil
}

func tutorPertemuanBaru(a identity.Actor, input []TutorInput) ([]NewTutor, error) {
	if a.IsOwner {
		return validasiTutor(input)
	}
	if len(input) > 0 {
		return nil, httpx.Forbidden("Hanya owner yang bisa mengatur tutor dan honor")
	}
	return []NewTutor{{TutorID: a.UserID}}, nil
}

func validasiUbahStatus(body UbahStatusRequest) (string, error) {
	status := strings.TrimSpace(body.Status)
	switch status {
	case "":
		return "", httpx.BadRequest("Status wajib diisi", nil)
	case statusSelesai, statusBatal:
	default:
		return "", httpx.BadRequest("Status harus selesai atau batal", nil)
	}
	return status, nil
}

func buildFilter(p ListPertemuanParams) (PertemuanFilter, error) {
	f := PertemuanFilter{
		Search: opsional(p.Search),
		Paging: p.Paging,
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return PertemuanFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return PertemuanFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return PertemuanFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	status, err := statusQuery(p.Status)
	if err != nil {
		return PertemuanFilter{}, err
	}
	f.Status = status

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return PertemuanFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return PertemuanFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return PertemuanFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	switch strings.TrimSpace(p.Honor) {
	case "":
	case "kosong":
		f.HonorKosong = true
	default:
		return PertemuanFilter{}, httpx.BadRequest(`Query honor hanya boleh bernilai "kosong"`, nil)
	}

	return f, nil
}

func statusQuery(raw []string) ([]string, error) {
	var status []string
	seen := make(map[string]struct{}, 3)
	for _, r := range raw {
		for _, st := range strings.Split(r, ",") {
			st = strings.TrimSpace(st)
			if st == "" {
				continue
			}
			switch st {
			case "terjadwal", "selesai", "batal":
			default:
				return nil, httpx.BadRequest("Query status harus terjadwal, selesai, atau batal", nil)
			}
			if _, ok := seen[st]; ok {
				continue
			}
			seen[st] = struct{}{}
			status = append(status, st)
		}
	}
	return status, nil
}

func tanggalQuery(nama, raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil, httpx.BadRequest(fmt.Sprintf("Query %s harus berformat YYYY-MM-DD", nama), err)
	}
	return &t, nil
}

func hariIniWIB(now time.Time) time.Time {
	n := now.In(zonaWIB)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func opsional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
