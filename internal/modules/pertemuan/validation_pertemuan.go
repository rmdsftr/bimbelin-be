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
)

const menitSehari = 24 * 60

var (
	zonaWIB      = time.FixedZone("WIB", 7*60*60)
	batasNominal = decimal.New(1, 16)
)

func validasiPertemuanBaru(createdBy uuid.UUID, body CreatePertemuanRequest) (NewPertemuan, error) {
	if body.MapelID < 1 {
		return NewPertemuan{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}

	siswaIDs, err := validasiSiswa(body.Siswa)
	if err != nil {
		return NewPertemuan{}, err
	}

	tutor, err := validasiTutor(body.Tutor)
	if err != nil {
		return NewPertemuan{}, err
	}

	tanggalStr := strings.TrimSpace(body.Tanggal)
	if tanggalStr == "" {
		return NewPertemuan{}, httpx.BadRequest("Tanggal wajib diisi", nil)
	}
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		return NewPertemuan{}, httpx.BadRequest("Format tanggal harus YYYY-MM-DD", err)
	}
	if tanggal.Before(hariIniWIB(time.Now())) {
		return NewPertemuan{}, httpx.BadRequest("Tanggal pertemuan tidak boleh sebelum hari ini", nil)
	}

	jamStr := strings.TrimSpace(body.JamMulai)
	if jamStr == "" {
		return NewPertemuan{}, httpx.BadRequest("Jam mulai wajib diisi", nil)
	}
	jam, err := time.Parse("15:04", jamStr)
	if err != nil {
		return NewPertemuan{}, httpx.BadRequest("Format jam mulai harus HH:MM", err)
	}
	mulai := jam.Hour()*60 + jam.Minute()

	if body.DurasiMenit == 0 {
		return NewPertemuan{}, httpx.BadRequest("Durasi wajib diisi", nil)
	}
	if body.DurasiMenit < 0 {
		return NewPertemuan{}, httpx.BadRequest("Durasi minimal 1 menit", nil)
	}
	if mulai+int(body.DurasiMenit) > menitSehari {
		return NewPertemuan{}, httpx.BadRequest("Pertemuan tidak boleh melewati tengah malam", nil)
	}

	lokasi := strings.TrimSpace(body.Lokasi)
	if lokasi == "" {
		return NewPertemuan{}, httpx.BadRequest("Lokasi wajib diisi", nil)
	}
	if utf8.RuneCountInString(lokasi) > 255 {
		return NewPertemuan{}, httpx.BadRequest("Lokasi maksimal 255 karakter", nil)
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
		CreatedBy:   createdBy,
	}, nil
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
