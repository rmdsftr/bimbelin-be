package users

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/nickname"
	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/helpers/password"
	"bimbelin/internal/helpers/photo"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
	"bimbelin/internal/sources/mailer"
)

const maksUkuranFoto = 10 << 20

type repository interface {
	GetSession(ctx context.Context, id uuid.UUID) (Session, error)
	GetProfile(ctx context.Context, id uuid.UUID) (Profile, error)
	GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error)
	UbahStatusUser(ctx context.Context, id uuid.UUID, aktif bool) (DetailUser, error)
	UbahRoleUser(ctx context.Context, id uuid.UUID, role string) (DetailUser, error)
	UbahDataUser(ctx context.Context, u UbahDataUser) (DetailUser, error)
	UbahFotoUser(ctx context.Context, id uuid.UUID, foto FotoBaru) (DetailUser, error)
	HapusFotoUser(ctx context.Context, id uuid.UUID) (DetailUser, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetListUsers(ctx context.Context, f UserFilter) ([]User, error)
	CountTotalUsers(ctx context.Context, f UserFilter) (int64, error)
	CreateUser(ctx context.Context, u NewUser) (User, error)
	CreateFirstOwner(ctx context.Context, u NewUser, passwordHash string) error
	GetRingkasan(ctx context.Context) (RingkasanUsers, error)
}

type pengirimEmail interface {
	Kirim(s mailer.Surat)
}

type pencatatAktivitas interface {
	Catat(ctx context.Context, userID uuid.UUID, aktivitas string)
}

var (
	polaNoHp       = regexp.MustCompile(`^\+?[0-9]+$`)
	polaNoRekening = regexp.MustCompile(`^[0-9]+$`)
)

type Service struct {
	repo      repository
	email     pengirimEmail
	aktivitas pencatatAktivitas
}

func NewService(r repository, email pengirimEmail, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      r,
		email:     email,
		aktivitas: aktivitas,
	}
}

func (s *Service) GetSession(ctx context.Context, id uuid.UUID) (auth.User, error) {
	sess, err := s.repo.GetSession(ctx, id)
	if errors.Is(err, ErrUserNotFound) {
		return auth.User{}, auth.ErrUserNotFound
	}
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{
		WebSessionID: sess.WebSessionID,
		Role:         sess.Role,
		IsActive:     sess.IsActive,
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, id uuid.UUID) (Profile, error) {
	return s.repo.GetProfile(ctx, id)
}

func (s *Service) GetDetailUser(ctx context.Context, id uuid.UUID) (DetailUser, error) {
	d, err := s.repo.GetDetailUser(ctx, id)
	if errors.Is(err, ErrUserNotFound) {
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return DetailUser{}, err
	}
	return d, nil
}

func (s *Service) UbahStatusUser(ctx context.Context, aktorID, id uuid.UUID, body UbahStatusUserRequest) (DetailUser, error) {
	aktif, err := statusAkun(body.Status)
	if err != nil {
		return DetailUser{}, err
	}
	if !aktif && aktorID == id {
		return DetailUser{}, httpx.BadRequest("Kamu tidak bisa menonaktifkan akunmu sendiri", nil)
	}

	lama, err := s.GetDetailUser(ctx, id)
	if err != nil {
		return DetailUser{}, err
	}

	d, err := s.repo.UbahStatusUser(ctx, id, aktif)
	if err != nil {
		var terjadwal *AkunMasihTerjadwal
		if errors.As(err, &terjadwal) {
			return DetailUser{}, httpx.BadRequest(fmt.Sprintf("Akun masih terdaftar sebagai tutor di pertemuan %s tanggal %s yang masih terjadwal", terjadwal.NamaMapel, terjadwal.Tanggal), err)
		}
		if errors.Is(err, ErrUserNotFound) {
			return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
		}
		return DetailUser{}, err
	}

	if lama.IsActive != d.IsActive {
		kegiatan := "Menonaktifkan"
		if d.IsActive {
			kegiatan = "Mengaktifkan"
		}
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("%s akun %s", kegiatan, d.Nama))
	}
	return d, nil
}

func (s *Service) UbahRoleUser(ctx context.Context, aktorID, id uuid.UUID, body UbahRoleUserRequest) (DetailUser, error) {
	role, err := cekRole(body.Role)
	if err != nil {
		return DetailUser{}, err
	}
	if aktorID == id {
		return DetailUser{}, httpx.BadRequest("Kamu tidak bisa mengubah role akunmu sendiri", nil)
	}

	lama, err := s.GetDetailUser(ctx, id)
	if err != nil {
		return DetailUser{}, err
	}

	d, err := s.repo.UbahRoleUser(ctx, id, role)
	if errors.Is(err, ErrUserNotFound) {
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return DetailUser{}, err
	}

	if lama.Role != d.Role {
		s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Mengubah role %s dari %s jadi %s", d.Nama, lama.Role, d.Role))
	}
	return d, nil
}

func (s *Service) UbahDataUser(ctx context.Context, id uuid.UUID, body UbahDataUserRequest) (DetailUser, error) {
	u, err := validasiUbahData(id, body)
	if err != nil {
		return DetailUser{}, err
	}

	lama, err := s.repo.GetDetailUser(ctx, id)
	if errors.Is(err, ErrUserNotFound) {
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return DetailUser{}, err
	}

	d, err := s.repo.UbahDataUser(ctx, u)
	if errors.Is(err, ErrUserNotFound) {
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return DetailUser{}, err
	}

	if berubah := dataBerubah(lama, d); len(berubah) > 0 {
		s.aktivitas.Catat(ctx, id, "Mengubah data profil: "+strings.Join(berubah, ", "))
	}
	if rekeningBerubah(lama, d) {
		s.email.Kirim(emailRekeningDiubah(lama, d))
	}
	return d, nil
}

func dataBerubah(lama, baru DetailUser) []string {
	var berubah []string
	if lama.Nama != baru.Nama {
		berubah = append(berubah, "Nama")
	}
	if lama.Nickname != baru.Nickname {
		berubah = append(berubah, "Nama Panggilan")
	}
	if isi(lama.NoHp) != isi(baru.NoHp) {
		berubah = append(berubah, "No. HP")
	}
	if isi(lama.NamaBank) != isi(baru.NamaBank) {
		berubah = append(berubah, "Bank / E-Wallet")
	}
	if isi(lama.NoRekening) != isi(baru.NoRekening) {
		berubah = append(berubah, "No. Rekening")
	}
	return berubah
}

func rekeningBerubah(lama, baru DetailUser) bool {
	if lama.NoRekening == nil {
		return false
	}
	return isi(lama.NoRekening) != isi(baru.NoRekening) || isi(lama.NamaBank) != isi(baru.NamaBank)
}

func isi(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func validasiUbahData(id uuid.UUID, body UbahDataUserRequest) (UbahDataUser, error) {
	if !body.Nama.Set && !body.Nickname.Set && !body.NoHp.Set && !body.NamaBank.Set && !body.NoRekening.Set {
		return UbahDataUser{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahDataUser{
		ID:            id,
		SetNama:       body.Nama.Set,
		SetNickname:   body.Nickname.Set,
		SetNoHp:       body.NoHp.Set,
		SetNamaBank:   body.NamaBank.Set,
		SetNoRekening: body.NoRekening.Set,
	}
	var err error

	if u.SetNama {
		if u.Nama, err = cekNama(teks(body.Nama)); err != nil {
			return UbahDataUser{}, err
		}
	}
	if u.SetNickname {
		if u.Nickname, err = nickname.Validate(teks(body.Nickname)); err != nil {
			return UbahDataUser{}, err
		}
	}
	if u.NoHp, err = cekNoHp(teks(body.NoHp)); err != nil {
		return UbahDataUser{}, err
	}
	if u.NamaBank, err = cekNamaBank(teks(body.NamaBank)); err != nil {
		return UbahDataUser{}, err
	}
	if u.NoRekening, err = cekNoRekening(teks(body.NoRekening)); err != nil {
		return UbahDataUser{}, err
	}
	return u, nil
}

func teks(v optional.Value[string]) string {
	if v.Null {
		return ""
	}
	return v.V
}

func (s *Service) UbahFotoUser(ctx context.Context, id uuid.UUID, in UbahFotoUserInput) (DetailUser, error) {
	if len(in.Foto) == 0 {
		return DetailUser{}, httpx.BadRequest("Foto wajib diisi", nil)
	}
	if len(in.Foto) > 1 {
		return DetailUser{}, httpx.BadRequest("Foto profil hanya boleh satu", nil)
	}

	fh := in.Foto[0]
	if fh.Size > maksUkuranFoto {
		return DetailUser{}, fotoTerlaluBesar(nil)
	}

	f, err := fh.Open()
	if err != nil {
		return DetailUser{}, fmt.Errorf("buka foto profil: %w", err)
	}
	defer f.Close()

	format, ok, err := photo.Detect(f)
	if err != nil {
		return DetailUser{}, fmt.Errorf("baca foto profil: %w", err)
	}
	if !ok {
		return DetailUser{}, httpx.BadRequest("Foto harus berformat JPG, PNG, WEBP, atau HEIC", nil)
	}

	var content io.Reader = f
	size := fh.Size
	if format == photo.HEIC {
		converted, err := photo.HEICToJPEG(ctx, f)
		if err != nil {
			return DetailUser{}, heicError(err)
		}
		format, content, size = photo.JPEG, bytes.NewReader(converted), int64(len(converted))
	}

	d, err := s.repo.UbahFotoUser(ctx, id, FotoBaru{
		Key:         fmt.Sprintf("profil/%s/%s.%s", id, uuid.New(), format.Extension),
		Isi:         content,
		Ukuran:      size,
		ContentType: format.ContentType,
	})
	if errors.Is(err, ErrUserNotFound) {
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	}
	if err != nil {
		return DetailUser{}, err
	}
	return d, nil
}

func (s *Service) HapusFotoUser(ctx context.Context, id uuid.UUID) (DetailUser, error) {
	d, err := s.repo.HapusFotoUser(ctx, id)
	switch {
	case errors.Is(err, ErrUserNotFound):
		return DetailUser{}, httpx.NotFound("Akun tidak ditemukan", err)
	case errors.Is(err, ErrFotoBelumAda):
		return DetailUser{}, httpx.NotFound("Foto profil belum ada", err)
	case err != nil:
		return DetailUser{}, err
	}
	return d, nil
}

func fotoTerlaluBesar(cause error) error {
	return httpx.BadRequest(fmt.Sprintf("Foto maksimal %d MB", maksUkuranFoto>>20), cause)
}

func heicError(err error) error {
	switch {
	case errors.Is(err, photo.ErrHEICTooLarge):
		return httpx.BadRequest(fmt.Sprintf("Resolusi foto HEIC maksimal %d megapiksel, coba pakai JPG atau PNG", photo.MaxHEICMegapixels), err)
	case errors.Is(err, photo.ErrHEICUnreadable):
		return httpx.BadRequest("Foto HEIC ini tidak bisa dibaca, coba pakai JPG atau PNG", err)
	}
	return fmt.Errorf("ubah foto profil heic: %w", err)
}

func cekRole(role string) (string, error) {
	role = strings.TrimSpace(role)
	switch role {
	case "":
		return "", httpx.BadRequest("Role wajib diisi", nil)
	case auth.RoleOwner, auth.RoleTutor:
		return role, nil
	}
	return "", httpx.BadRequest("Role harus owner atau tutor", nil)
}

func (s *Service) DeleteUser(ctx context.Context, aktorID, id uuid.UUID) error {
	if aktorID == id {
		return httpx.BadRequest("Kamu tidak bisa menghapus akunmu sendiri", nil)
	}

	akun, err := s.GetDetailUser(ctx, id)
	if err != nil {
		return err
	}

	err = s.repo.DeleteUser(ctx, id)
	switch {
	case errors.Is(err, ErrUserNotFound):
		return httpx.NotFound("Akun tidak ditemukan", err)
	case errors.Is(err, ErrAkunDipakai):
		return httpx.Conflict("Akun sudah punya riwayat pertemuan, tagihan, honor, atau laporan, nonaktifkan saja", err)
	case err != nil:
		return err
	}

	s.aktivitas.Catat(ctx, aktorID, "Menghapus akun "+akun.Nama)
	return nil
}

func statusAkun(status string) (bool, error) {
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

func (s *Service) GetListUsers(ctx context.Context, p ListParams) ([]User, int64, error) {
	f, err := buildFilter(p)
	if err != nil {
		return nil, 0, err
	}

	users, err := s.repo.GetListUsers(ctx, f)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountTotalUsers(ctx, f)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func buildFilter(p ListParams) (UserFilter, error) {
	f := UserFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	switch p.Role {
	case "":
	case auth.RoleOwner, auth.RoleTutor:
		role := p.Role
		f.Role = &role
	default:
		return UserFilter{}, httpx.BadRequest("Query role harus owner atau tutor", nil)
	}

	switch p.Status {
	case "":
	case "aktif", "nonaktif":
		active := p.Status == "aktif"
		f.IsActive = &active
	default:
		return UserFilter{}, httpx.BadRequest("Query status harus aktif atau nonaktif", nil)
	}

	return f, nil
}

func (s *Service) CreateUser(ctx context.Context, aktorID uuid.UUID, body CreateUserRequest) (User, error) {
	u, err := validasiAkunBaru(body)
	if err != nil {
		return User{}, err
	}

	created, err := s.repo.CreateUser(ctx, u)
	if errors.Is(err, ErrEmailSudahTerdaftar) {
		return User{}, httpx.Conflict("Email sudah terdaftar", err)
	}
	if err != nil {
		return User{}, err
	}

	s.aktivitas.Catat(ctx, aktorID, fmt.Sprintf("Mendaftarkan akun %s sebagai %s", created.Nama, created.Role))
	s.email.Kirim(emailAkunBaru(u))
	return created, nil
}

func (s *Service) CreateFirstOwner(ctx context.Context, in NewOwner) (string, error) {
	u, err := validasiAkunBaru(CreateUserRequest{Nama: in.Nama, Nickname: in.Nama, Email: in.Email, Role: auth.RoleOwner})
	if err != nil {
		return "", err
	}
	if err := password.Validate("Password", in.Password); err != nil {
		return "", err
	}

	hash, err := password.Hash(in.Password)
	if err != nil {
		return "", err
	}
	if err := s.repo.CreateFirstOwner(ctx, u, hash); err != nil {
		return "", err
	}
	return u.Email, nil
}

func validasiAkunBaru(body CreateUserRequest) (NewUser, error) {
	nama, err := cekNama(body.Nama)
	if err != nil {
		return NewUser{}, err
	}

	panggilan, err := nickname.Validate(body.Nickname)
	if err != nil {
		return NewUser{}, err
	}

	email := strings.TrimSpace(body.Email)
	if email == "" {
		return NewUser{}, httpx.BadRequest("Email wajib diisi", nil)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return NewUser{}, httpx.BadRequest("Format email tidak valid", err)
	}
	email = strings.ToLower(email)
	if utf8.RuneCountInString(email) > 150 {
		return NewUser{}, httpx.BadRequest("Email maksimal 150 karakter", nil)
	}
	if !strings.HasSuffix(email, "@gmail.com") {
		return NewUser{}, httpx.BadRequest("Hanya email Gmail (@gmail.com) yang bisa didaftarkan", nil)
	}

	role, err := cekRole(body.Role)
	if err != nil {
		return NewUser{}, err
	}

	u := NewUser{Nama: nama, Nickname: panggilan, Email: email, Role: role}

	if u.NoHp, err = cekNoHp(body.NoHp); err != nil {
		return NewUser{}, err
	}
	if u.NamaBank, err = cekNamaBank(body.NamaBank); err != nil {
		return NewUser{}, err
	}
	if u.NoRekening, err = cekNoRekening(body.NoRekening); err != nil {
		return NewUser{}, err
	}

	return u, nil
}

func cekNama(s string) (string, error) {
	nama := strings.TrimSpace(s)
	if nama == "" {
		return "", httpx.BadRequest("Nama wajib diisi", nil)
	}
	if utf8.RuneCountInString(nama) > 100 {
		return "", httpx.BadRequest("Nama maksimal 100 karakter", nil)
	}
	return nama, nil
}

func cekNoHp(s string) (*string, error) {
	noHp := strings.TrimSpace(s)
	if noHp == "" {
		return nil, nil
	}
	if !polaNoHp.MatchString(noHp) {
		return nil, httpx.BadRequest("No. HP hanya boleh berisi angka, boleh diawali +", nil)
	}
	if len(noHp) > 20 {
		return nil, httpx.BadRequest("No. HP maksimal 20 karakter", nil)
	}
	return &noHp, nil
}

func cekNamaBank(s string) (*string, error) {
	namaBank := strings.TrimSpace(s)
	if namaBank == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(namaBank) > 50 {
		return nil, httpx.BadRequest("Nama bank maksimal 50 karakter", nil)
	}
	return &namaBank, nil
}

func cekNoRekening(s string) (*string, error) {
	noRek := strings.TrimSpace(s)
	if noRek == "" {
		return nil, nil
	}
	if !polaNoRekening.MatchString(noRek) {
		return nil, httpx.BadRequest("No. rekening hanya boleh berisi angka", nil)
	}
	if len(noRek) > 30 {
		return nil, httpx.BadRequest("No. rekening maksimal 30 karakter", nil)
	}
	return &noRek, nil
}

func (s *Service) GetRingkasan(ctx context.Context) (RingkasanUsers, error) {
	return s.repo.GetRingkasan(ctx)
}
