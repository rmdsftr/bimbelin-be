package siswa

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/nickname"
	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/rupiah"
	"bimbelin/internal/platform/httpx"
)

type repository interface {
	CreateSiswa(ctx context.Context, s NewSiswa) (Siswa, error)
	ListSekolah(ctx context.Context, search *string) ([]string, error)
	GetListSiswa(ctx context.Context, f SiswaFilter) ([]SiswaListItem, int64, error)
	GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error)
	UpdateSiswa(ctx context.Context, u UpdateSiswa) (Siswa, error)
	UbahStatusSiswa(ctx context.Context, id uuid.UUID, aktif bool) (Siswa, error)
	DeleteSiswa(ctx context.Context, id uuid.UUID) error
	GetRingkasan(ctx context.Context) (RingkasanSiswa, error)
	CreateTarif(ctx context.Context, t NewTarif) (TarifSiswa, error)
	ListTarif(ctx context.Context, siswaID uuid.UUID) ([]TarifSiswaItem, error)
	GetTarif(ctx context.Context, id uuid.UUID) (DetailTarif, error)
	UpdateTarif(ctx context.Context, t UpdateTarif) (TarifSiswa, error)
	DeleteTarif(ctx context.Context, id uuid.UUID) error
}

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

type Service struct {
	repo      repository
	aktivitas pencatatAktivitas
}

func NewService(repo repository, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      repo,
		aktivitas: aktivitas,
	}
}

var (
	polaNISN = regexp.MustCompile(`^[0-9]{10}$`)
	polaNoHp = regexp.MustCompile(`^\+?[0-9]+$`)
	maxTarif = decimal.New(1, 16)
)

func (s *Service) CreateSiswa(ctx context.Context, aktorID uuid.UUID, body CreateSiswaRequest) (Siswa, error) {
	n, err := validasiSiswaBaru(body)
	if err != nil {
		return Siswa{}, err
	}

	created, err := s.repo.CreateSiswa(ctx, n)
	if err != nil {
		var luar *KelasDiLuarRentang
		if errors.As(err, &luar) {
			return Siswa{}, errKelasDiLuarRentang(luar, err)
		}
		switch {
		case errors.Is(err, ErrNISNSudahTerdaftar):
			return Siswa{}, httpx.Conflict("NISN sudah terdaftar", err)
		case errors.Is(err, ErrJenjangTidakDitemukan):
			return Siswa{}, httpx.BadRequest("Jenjang tidak ditemukan", err)
		}
		return Siswa{}, err
	}

	s.aktivitas.Catat(ctx, aktorID, "Menambah siswa "+created.NamaSiswa)
	return created, nil
}

func (s *Service) ListSekolah(ctx context.Context, search string) ([]string, error) {
	return s.repo.ListSekolah(ctx, opsional(search))
}

func (s *Service) GetListSiswa(ctx context.Context, p ListSiswaParams) ([]SiswaListItem, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListSiswa(ctx, f)
}

func (s *Service) GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error) {
	siswa, err := s.repo.GetSiswa(ctx, id)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return Siswa{}, httpx.NotFound("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return Siswa{}, err
	}
	return siswa, nil
}

func (s *Service) UpdateSiswa(ctx context.Context, aktorID, id uuid.UUID, body UpdateSiswaRequest) (Siswa, error) {
	u, err := validasiUbahSiswa(id, body)
	if err != nil {
		return Siswa{}, err
	}

	lama, err := s.GetSiswa(ctx, id)
	if err != nil {
		return Siswa{}, err
	}

	updated, err := s.repo.UpdateSiswa(ctx, u)
	if err != nil {
		var luar *KelasDiLuarRentang
		if errors.As(err, &luar) {
			return Siswa{}, errKelasDiLuarRentang(luar, err)
		}
		switch {
		case errors.Is(err, ErrSiswaTidakDitemukan):
			return Siswa{}, httpx.NotFound("Siswa tidak ditemukan", err)
		case errors.Is(err, ErrNISNSudahTerdaftar):
			return Siswa{}, httpx.Conflict("NISN sudah terdaftar", err)
		case errors.Is(err, ErrJenjangTidakDitemukan):
			return Siswa{}, httpx.BadRequest("Jenjang tidak ditemukan", err)
		}
		return Siswa{}, err
	}

	if berubah := dataBerubah(lama, updated); len(berubah) > 0 {
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Mengubah data siswa %s: %s", updated.NamaSiswa, strings.Join(berubah, ", ")))
	}
	return updated, nil
}

func dataBerubah(lama, baru Siswa) []string {
	data := []struct {
		label   string
		berubah bool
	}{
		{"Nama", lama.NamaSiswa != baru.NamaSiswa},
		{"Nama Panggilan", lama.Nickname != baru.Nickname},
		{"NISN", isi(lama.NISN) != isi(baru.NISN)},
		{"Jenjang", lama.JenjangID != baru.JenjangID},
		{"Kelas", lama.Kelas != baru.Kelas},
		{"Sekolah", lama.Sekolah != baru.Sekolah},
		{"Nama Wali", isi(lama.NamaWali) != isi(baru.NamaWali)},
		{"No. HP Wali", isi(lama.NoHpWali) != isi(baru.NoHpWali)},
		{"Email Wali", isi(lama.EmailWali) != isi(baru.EmailWali)},
		{"Alamat", isi(lama.Alamat) != isi(baru.Alamat)},
		{"Catatan", isi(lama.Catatan) != isi(baru.Catatan)},
	}

	var berubah []string
	for _, d := range data {
		if d.berubah {
			berubah = append(berubah, d.label)
		}
	}
	return berubah
}

func isi(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *Service) UbahStatusSiswa(ctx context.Context, aktorID, id uuid.UUID, body UbahStatusSiswaRequest) (Siswa, error) {
	aktif, err := statusSiswa(body.Status)
	if err != nil {
		return Siswa{}, err
	}

	lama, err := s.GetSiswa(ctx, id)
	if err != nil {
		return Siswa{}, err
	}

	siswa, err := s.repo.UbahStatusSiswa(ctx, id, aktif)
	if err != nil {
		var terjadwal *SiswaMasihTerjadwal
		if errors.As(err, &terjadwal) {
			return Siswa{}, httpx.BadRequest(fmt.Sprintf("Siswa masih terdaftar di pertemuan %s tanggal %s yang masih terjadwal", terjadwal.NamaMapel, terjadwal.Tanggal), err)
		}
		if errors.Is(err, ErrSiswaTidakDitemukan) {
			return Siswa{}, httpx.NotFound("Siswa tidak ditemukan", err)
		}
		return Siswa{}, err
	}

	if lama.IsActive != siswa.IsActive {
		kegiatan := "Menonaktifkan"
		if siswa.IsActive {
			kegiatan = "Mengaktifkan"
		}
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("%s siswa %s", kegiatan, siswa.NamaSiswa))
	}
	return siswa, nil
}

func (s *Service) DeleteSiswa(ctx context.Context, aktorID, id uuid.UUID) error {
	siswa, err := s.GetSiswa(ctx, id)
	if err != nil {
		return err
	}

	err = s.repo.DeleteSiswa(ctx, id)
	switch {
	case errors.Is(err, ErrSiswaTidakDitemukan):
		return httpx.NotFound("Siswa tidak ditemukan", err)
	case errors.Is(err, ErrSiswaDipakai):
		return httpx.Conflict("Siswa sudah punya riwayat pertemuan atau tagihan, nonaktifkan saja", err)
	case err != nil:
		return err
	}

	s.aktivitas.Catat(ctx, aktorID, "Menghapus siswa "+siswa.NamaSiswa)
	return nil
}

func statusSiswa(status string) (bool, error) {
	switch strings.TrimSpace(status) {
	case "":
		return false, httpx.BadRequest("Status wajib diisi", nil)
	case "aktif":
		return true, nil
	case "nonaktif":
		return false, nil
	}
	return false, httpx.BadRequest("Status harus aktif atau nonaktif", nil)
}

func errKelasDiLuarRentang(luar *KelasDiLuarRentang, err error) error {
	return httpx.BadRequest(fmt.Sprintf("Kelas untuk jenjang %s harus antara %d dan %d", luar.NamaJenjang, luar.Min, luar.Max), err)
}

func (s *Service) GetRingkasan(ctx context.Context) (RingkasanSiswa, error) {
	return s.repo.GetRingkasan(ctx)
}

func (s *Service) CreateTarif(ctx context.Context, aktorID uuid.UUID, body CreateTarifRequest) (TarifSiswa, error) {
	t, err := validasiTarifBaru(body)
	if err != nil {
		return TarifSiswa{}, err
	}

	siswa, err := s.repo.GetSiswa(ctx, t.SiswaID)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return TarifSiswa{}, httpx.BadRequest("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return TarifSiswa{}, err
	}

	created, err := s.repo.CreateTarif(ctx, t)
	if err != nil {
		switch {
		case errors.Is(err, ErrSiswaTidakDitemukan):
			return TarifSiswa{}, httpx.BadRequest("Siswa tidak ditemukan", err)
		case errors.Is(err, ErrSiswaNonaktif):
			return TarifSiswa{}, httpx.BadRequest("Siswa sudah nonaktif", err)
		case errors.Is(err, ErrMapelTidakDitemukan):
			return TarifSiswa{}, httpx.BadRequest("Mapel tidak ditemukan", err)
		case errors.Is(err, ErrMapelNonaktif):
			return TarifSiswa{}, httpx.BadRequest("Mapel sudah nonaktif", err)
		case errors.Is(err, ErrJenjangTidakSesuai):
			return TarifSiswa{}, httpx.BadRequest("Jenjang tidak sesuai dengan jenjang siswa", err)
		case errors.Is(err, ErrJenjangTidakDitemukan):
			return TarifSiswa{}, httpx.BadRequest("Jenjang tidak ditemukan", err)
		case errors.Is(err, ErrTarifSudahAda):
			return TarifSiswa{}, httpx.Conflict("Tarif siswa untuk mapel ini sudah ada", err)
		}
		return TarifSiswa{}, err
	}

	s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menambah tarif %s %s untuk %s: %s", created.NamaMapel, created.NamaJenjang, siswa.NamaSiswa, rupiah.Format(created.Tarif)))
	return created, nil
}

func (s *Service) ListTarif(ctx context.Context, siswaID uuid.UUID) ([]TarifSiswaItem, error) {
	list, err := s.repo.ListTarif(ctx, siswaID)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return nil, httpx.NotFound("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) UpdateTarif(ctx context.Context, aktorID, id uuid.UUID, body UpdateTarifRequest) (TarifSiswa, error) {
	t, err := validasiUpdateTarif(id, body)
	if err != nil {
		return TarifSiswa{}, err
	}

	lama, err := s.getTarif(ctx, id)
	if err != nil {
		return TarifSiswa{}, err
	}

	updated, err := s.repo.UpdateTarif(ctx, t)
	if errors.Is(err, ErrTarifTidakDitemukan) {
		return TarifSiswa{}, httpx.NotFound("Tarif siswa tidak ditemukan", err)
	}
	if err != nil {
		return TarifSiswa{}, err
	}

	tarif := fmt.Sprintf("%s %s %s", lama.NamaMapel, lama.NamaJenjang, lama.NamaSiswa)
	if !lama.Tarif.Equal(updated.Tarif) {
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Mengubah tarif %s dari %s jadi %s", tarif, rupiah.Format(lama.Tarif), rupiah.Format(updated.Tarif)))
	} else if isi(lama.Catatan) != isi(updated.Catatan) {
		s.aktivitas.Catat(ctx, aktorID, "Mengubah catatan tarif "+tarif)
	}
	return updated, nil
}

func (s *Service) getTarif(ctx context.Context, id uuid.UUID) (DetailTarif, error) {
	tarif, err := s.repo.GetTarif(ctx, id)
	if errors.Is(err, ErrTarifTidakDitemukan) {
		return DetailTarif{}, httpx.NotFound("Tarif siswa tidak ditemukan", err)
	}
	if err != nil {
		return DetailTarif{}, err
	}
	return tarif, nil
}

func (s *Service) DeleteTarif(ctx context.Context, aktorID, id uuid.UUID) error {
	tarif, err := s.getTarif(ctx, id)
	if err != nil {
		return err
	}

	err = s.repo.DeleteTarif(ctx, id)
	if errors.Is(err, ErrTarifTidakDitemukan) {
		return httpx.NotFound("Tarif siswa tidak ditemukan", err)
	}
	if err != nil {
		return err
	}

	s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Menghapus tarif %s %s %s: %s", tarif.NamaMapel, tarif.NamaJenjang, tarif.NamaSiswa, rupiah.Format(tarif.Tarif)))
	return nil
}

func validasiUpdateTarif(id uuid.UUID, body UpdateTarifRequest) (UpdateTarif, error) {
	if !body.Tarif.Set && !body.Catatan.Set {
		return UpdateTarif{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	t := UpdateTarif{ID: id}

	if body.Tarif.Set {
		if body.Tarif.Null {
			return UpdateTarif{}, httpx.BadRequest("Tarif tidak boleh kosong", nil)
		}
		if err := validasiTarif(body.Tarif.V); err != nil {
			return UpdateTarif{}, err
		}
		t.SetTarif = true
		t.Tarif = body.Tarif.V
	}

	if body.Catatan.Set {
		t.SetCatatan = true
		if !body.Catatan.Null {
			t.Catatan = opsional(body.Catatan.V)
		}
		if t.Catatan != nil && utf8.RuneCountInString(*t.Catatan) > 255 {
			return UpdateTarif{}, httpx.BadRequest("Catatan maksimal 255 karakter", nil)
		}
	}

	return t, nil
}

func validasiTarifBaru(body CreateTarifRequest) (NewTarif, error) {
	idStr := strings.TrimSpace(body.SiswaID)
	if idStr == "" {
		return NewTarif{}, httpx.BadRequest("Siswa wajib dipilih", nil)
	}
	siswaID, err := uuid.Parse(idStr)
	if err != nil {
		return NewTarif{}, httpx.BadRequest("siswa_id tidak valid", err)
	}

	if body.JenjangID < 1 {
		return NewTarif{}, httpx.BadRequest("Jenjang wajib dipilih", nil)
	}
	if body.MapelID < 1 {
		return NewTarif{}, httpx.BadRequest("Mapel wajib dipilih", nil)
	}

	if body.Tarif == nil {
		return NewTarif{}, httpx.BadRequest("Tarif wajib diisi", nil)
	}
	if err := validasiTarif(*body.Tarif); err != nil {
		return NewTarif{}, err
	}

	catatan := opsional(body.Catatan)
	if catatan != nil && utf8.RuneCountInString(*catatan) > 255 {
		return NewTarif{}, httpx.BadRequest("Catatan maksimal 255 karakter", nil)
	}

	return NewTarif{
		SiswaID:   siswaID,
		JenjangID: body.JenjangID,
		MapelID:   body.MapelID,
		Tarif:     *body.Tarif,
		Catatan:   catatan,
	}, nil
}

func validasiTarif(tarif decimal.Decimal) error {
	if tarif.IsNegative() {
		return httpx.BadRequest("Tarif tidak boleh negatif", nil)
	}
	if !tarif.Equal(tarif.Round(2)) {
		return httpx.BadRequest("Tarif maksimal 2 angka di belakang koma", nil)
	}
	if tarif.GreaterThanOrEqual(maxTarif) {
		return httpx.BadRequest("Tarif melebihi batas maksimal", nil)
	}
	return nil
}

func buildFilter(p ListSiswaParams) (SiswaFilter, error) {
	f := SiswaFilter{
		Search:  opsional(p.Search),
		Jenjang: opsional(p.Jenjang),
		Paging:  p.Paging,
	}

	switch strings.TrimSpace(p.Status) {
	case "":
	case "aktif", "nonaktif":
		active := strings.TrimSpace(p.Status) == "aktif"
		f.IsActive = &active
	default:
		return SiswaFilter{}, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return f, nil
}

func validasiSiswaBaru(body CreateSiswaRequest) (NewSiswa, error) {
	nama, err := cekNamaSiswa(body.NamaSiswa)
	if err != nil {
		return NewSiswa{}, err
	}

	panggilan, err := nickname.Validate(body.Nickname)
	if err != nil {
		return NewSiswa{}, err
	}

	if body.JenjangID < 1 {
		return NewSiswa{}, httpx.BadRequest("Jenjang wajib dipilih", nil)
	}

	if err := cekKelas(body.Kelas); err != nil {
		return NewSiswa{}, err
	}

	sekolah, err := cekSekolah(body.Sekolah)
	if err != nil {
		return NewSiswa{}, err
	}

	nisn, err := cekNISN(body.NISN)
	if err != nil {
		return NewSiswa{}, err
	}

	namaWali, err := cekNamaWali(body.NamaWali)
	if err != nil {
		return NewSiswa{}, err
	}

	noHp, err := cekNoHpWali(body.NoHpWali)
	if err != nil {
		return NewSiswa{}, err
	}

	email, err := cekEmailWali(body.EmailWali)
	if err != nil {
		return NewSiswa{}, err
	}

	return NewSiswa{
		NISN:      nisn,
		NamaSiswa: nama,
		Nickname:  panggilan,
		JenjangID: body.JenjangID,
		Kelas:     body.Kelas,
		Sekolah:   sekolah,
		NamaWali:  namaWali,
		NoHpWali:  noHp,
		EmailWali: email,
		Alamat:    opsional(body.Alamat),
		Catatan:   opsional(body.Catatan),
	}, nil
}

func validasiUbahSiswa(id uuid.UUID, body UpdateSiswaRequest) (UpdateSiswa, error) {
	if !body.NISN.Set && !body.NamaSiswa.Set && !body.Nickname.Set && !body.JenjangID.Set && !body.Kelas.Set && !body.Sekolah.Set &&
		!body.NamaWali.Set && !body.NoHpWali.Set && !body.EmailWali.Set && !body.Alamat.Set && !body.Catatan.Set {
		return UpdateSiswa{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UpdateSiswa{ID: id}
	var err error

	if body.NamaSiswa.Set {
		u.SetNamaSiswa = true
		if u.NamaSiswa, err = cekNamaSiswa(teks(body.NamaSiswa)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.Nickname.Set {
		u.SetNickname = true
		if u.Nickname, err = nickname.Validate(teks(body.Nickname)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.JenjangID.Set {
		if body.JenjangID.Null || body.JenjangID.V < 1 {
			return UpdateSiswa{}, httpx.BadRequest("Jenjang wajib dipilih", nil)
		}
		u.SetJenjang = true
		u.JenjangID = body.JenjangID.V
	}

	if body.Kelas.Set {
		if body.Kelas.Null {
			return UpdateSiswa{}, httpx.BadRequest("Kelas wajib diisi", nil)
		}
		if err := cekKelas(body.Kelas.V); err != nil {
			return UpdateSiswa{}, err
		}
		u.SetKelas = true
		u.Kelas = body.Kelas.V
	}

	if body.Sekolah.Set {
		u.SetSekolah = true
		if u.Sekolah, err = cekSekolah(teks(body.Sekolah)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.NISN.Set {
		u.SetNISN = true
		if u.NISN, err = cekNISN(teks(body.NISN)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.NamaWali.Set {
		u.SetNamaWali = true
		if u.NamaWali, err = cekNamaWali(teks(body.NamaWali)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.NoHpWali.Set {
		u.SetNoHpWali = true
		if u.NoHpWali, err = cekNoHpWali(teks(body.NoHpWali)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.EmailWali.Set {
		u.SetEmailWali = true
		if u.EmailWali, err = cekEmailWali(teks(body.EmailWali)); err != nil {
			return UpdateSiswa{}, err
		}
	}

	if body.Alamat.Set {
		u.SetAlamat = true
		u.Alamat = opsional(teks(body.Alamat))
	}

	if body.Catatan.Set {
		u.SetCatatan = true
		u.Catatan = opsional(teks(body.Catatan))
	}

	return u, nil
}

func teks(v optional.Value[string]) string {
	if v.Null {
		return ""
	}
	return v.V
}

func cekNamaSiswa(s string) (string, error) {
	nama := strings.TrimSpace(s)
	if nama == "" {
		return "", httpx.BadRequest("Nama siswa wajib diisi", nil)
	}
	if utf8.RuneCountInString(nama) > 100 {
		return "", httpx.BadRequest("Nama siswa maksimal 100 karakter", nil)
	}
	return nama, nil
}

func cekKelas(kelas int16) error {
	if kelas < 1 || kelas > 12 {
		return httpx.BadRequest("Kelas harus antara 1 dan 12", nil)
	}
	return nil
}

func cekSekolah(s string) (string, error) {
	sekolah := strings.TrimSpace(s)
	if sekolah == "" {
		return "", httpx.BadRequest("Sekolah wajib diisi", nil)
	}
	if utf8.RuneCountInString(sekolah) > 100 {
		return "", httpx.BadRequest("Sekolah maksimal 100 karakter", nil)
	}
	return sekolah, nil
}

func cekNISN(s string) (*string, error) {
	nisn := opsional(s)
	if nisn != nil && !polaNISN.MatchString(*nisn) {
		return nil, httpx.BadRequest("NISN harus 10 digit angka", nil)
	}
	return nisn, nil
}

func cekNamaWali(s string) (*string, error) {
	namaWali := opsional(s)
	if namaWali != nil && utf8.RuneCountInString(*namaWali) > 100 {
		return nil, httpx.BadRequest("Nama wali maksimal 100 karakter", nil)
	}
	return namaWali, nil
}

func cekNoHpWali(s string) (*string, error) {
	noHp := opsional(s)
	if noHp == nil {
		return nil, nil
	}
	if !polaNoHp.MatchString(*noHp) {
		return nil, httpx.BadRequest("No. HP wali hanya boleh berisi angka, boleh diawali +", nil)
	}
	if len(*noHp) > 20 {
		return nil, httpx.BadRequest("No. HP wali maksimal 20 karakter", nil)
	}
	return noHp, nil
}

func cekEmailWali(s string) (*string, error) {
	email := opsional(s)
	if email == nil {
		return nil, nil
	}
	addr, err := mail.ParseAddress(*email)
	if err != nil || addr.Address != *email {
		return nil, httpx.BadRequest("Format email wali tidak valid", err)
	}
	lower := strings.ToLower(*email)
	if utf8.RuneCountInString(lower) > 150 {
		return nil, httpx.BadRequest("Email wali maksimal 150 karakter", nil)
	}
	return &lower, nil
}

func opsional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}
