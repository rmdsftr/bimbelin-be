package honor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/helpers/photo"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/middleware/auth"
)

const (
	maksItemHonor   = 500
	maksUkuranBukti = 10 << 20
	statusFinal     = "final"
)

var batasNominal = decimal.New(1, 16)

var (
	statusHonorBoleh      = map[string]struct{}{"draft": {}, "final": {}}
	statusPembayaranBoleh = map[string]struct{}{"belum": {}, "sebagian": {}, "lunas": {}}
)

type repository interface {
	ListCalonHonor(ctx context.Context, f CalonFilter) ([]CalonHonorTutor, int64, error)
	GetListHonor(ctx context.Context, f HonorFilter) ([]HonorListItem, int64, error)
	CreateHonor(ctx context.Context, n HonorBaru) (DetailHonor, error)
	GetDetailHonor(ctx context.Context, id uuid.UUID) (DetailHonor, error)
	UbahStatusHonor(ctx context.Context, id uuid.UUID) (DetailHonor, error)
	UbahHonor(ctx context.Context, u UbahHonor) (DetailHonor, error)
	TambahItemHonor(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (DetailHonor, error)
	HapusItemHonor(ctx context.Context, id, itemID uuid.UUID) (DetailHonor, error)
	HapusHonor(ctx context.Context, id uuid.UUID) error
	CatatPembayaran(ctx context.Context, p PembayaranBaru) (PembayaranTercatat, error)
	CekTutor(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	repo      repository
	email     pengirimEmail
	aktivitas pencatatAktivitas
}

func NewService(repo repository, email pengirimEmail, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      repo,
		email:     email,
		aktivitas: aktivitas,
	}
}

func (s *Service) ListCalonHonor(ctx context.Context, p ListCalonParams) ([]CalonHonorTutor, int64, error) {
	f := CalonFilter{Paging: p.Paging}
	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}
	return s.repo.ListCalonHonor(ctx, f)
}

func (s *Service) CreateHonor(ctx context.Context, createdBy uuid.UUID, body CreateHonorRequest) (DetailHonor, error) {
	n, err := validasiHonorBaru(createdBy, body)
	if err != nil {
		return DetailHonor{}, err
	}

	detail, err := s.repo.CreateHonor(ctx, n)
	if err != nil {
		if e, ok := petakanErrorItem(err); ok {
			return DetailHonor{}, e
		}
		var minus *TotalHonorMinus
		switch {
		case errors.Is(err, ErrTutorTidakDitemukan):
			return DetailHonor{}, httpx.BadRequest("Tutor tidak ditemukan", err)
		case errors.As(err, &minus):
			return DetailHonor{}, pesanTotalMinus(minus, err)
		}
		return DetailHonor{}, err
	}
	return detail, nil
}

func petakanErrorItem(err error) (error, bool) {
	var tidakAda *PertemuanTutorTidakDitemukan
	var bukanMilik *BukanMilikTutor
	var belumSelesai *PertemuanBelumSelesai
	var sudahDiproses *PertemuanSudahDiproses
	var belumDiisi *HonorBelumDiisi
	switch {
	case errors.As(err, &tidakAda):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan tutor dengan id %s tidak ditemukan", tidakAda.ID), err), true
	case errors.As(err, &bukanMilik):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan tutor dengan id %s bukan milik tutor %s", bukanMilik.ID, bukanMilik.NamaTutor), err), true
	case errors.As(err, &belumSelesai):
		if belumSelesai.Batal {
			return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s sudah dibatalkan", belumSelesai.NamaMapel, belumSelesai.Tanggal), err), true
		}
		return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s belum selesai", belumSelesai.NamaMapel, belumSelesai.Tanggal), err), true
	case errors.As(err, &sudahDiproses):
		return httpx.Conflict(fmt.Sprintf("Honor pertemuan %s tanggal %s sudah diproses", sudahDiproses.NamaMapel, sudahDiproses.Tanggal), err), true
	case errors.As(err, &belumDiisi):
		return httpx.BadRequest(fmt.Sprintf("Honor pertemuan %s tanggal %s belum diisi", belumDiisi.NamaMapel, belumDiisi.Tanggal), err), true
	case errors.Is(err, ErrSudahDiprosesBersamaan):
		return httpx.Conflict("Sebagian pertemuan sudah diproses di honor lain, muat ulang calon honor", err), true
	}
	return nil, false
}

func pesanTotalMinus(minus *TotalHonorMinus, err error) error {
	return httpx.BadRequest(fmt.Sprintf("Total honor tidak boleh minus (subtotal %s, penyesuaian %s)", minus.Subtotal.StringFixed(2), minus.Penyesuaian.StringFixed(2)), err)
}

func validasiHonorBaru(createdBy uuid.UUID, body CreateHonorRequest) (HonorBaru, error) {
	raw := strings.TrimSpace(body.TutorID)
	if raw == "" {
		return HonorBaru{}, httpx.BadRequest("Tutor wajib dipilih", nil)
	}
	tutorID, err := uuid.Parse(raw)
	if err != nil {
		return HonorBaru{}, httpx.BadRequest("Id tutor tidak valid", err)
	}

	ids, err := validasiPertemuanTutorIDs(body.PertemuanTutorIDs)
	if err != nil {
		return HonorBaru{}, err
	}

	penyesuaian := decimal.Zero
	if body.Penyesuaian != nil {
		if err := validasiPenyesuaian(*body.Penyesuaian); err != nil {
			return HonorBaru{}, err
		}
		penyesuaian = *body.Penyesuaian
	}

	var catatan *string
	if c := strings.TrimSpace(body.Catatan); c != "" {
		catatan = &c
	}

	return HonorBaru{
		TutorID:           tutorID,
		PertemuanTutorIDs: ids,
		Penyesuaian:       penyesuaian,
		Catatan:           catatan,
		CreatedBy:         createdBy,
	}, nil
}

func validasiPertemuanTutorIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return nil, httpx.BadRequest("Pertemuan wajib dipilih", nil)
	}
	if len(raw) > maksItemHonor {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d pertemuan per honor", maksItemHonor), nil)
	}
	ids := make([]uuid.UUID, 0, len(raw))
	seen := make(map[uuid.UUID]struct{}, len(raw))
	for i, s := range raw {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id pertemuan tutor ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Pertemuan tutor dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func validasiPenyesuaian(penyesuaian decimal.Decimal) error {
	if !penyesuaian.Equal(penyesuaian.Round(2)) {
		return httpx.BadRequest("Penyesuaian maksimal 2 angka di belakang koma", nil)
	}
	if penyesuaian.Abs().GreaterThanOrEqual(batasNominal) {
		return httpx.BadRequest("Penyesuaian melebihi batas maksimal", nil)
	}
	return nil
}

func (s *Service) GetDetailHonor(ctx context.Context, a auth.Actor, id uuid.UUID) (DetailHonor, error) {
	detail, err := s.repo.GetDetailHonor(ctx, id)
	if errors.Is(err, ErrHonorTidakDitemukan) {
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
	}
	if err != nil {
		return DetailHonor{}, err
	}
	if !a.BolehAkses(detail.Tutor.TutorID) {
		return DetailHonor{}, httpx.Forbidden("Kamu hanya bisa melihat honor milikmu sendiri")
	}
	if !a.IsOwner && detail.Status != statusFinal {
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", nil)
	}
	return detail, nil
}

func (s *Service) UbahStatusHonor(ctx context.Context, userID, id uuid.UUID, body UbahStatusHonorRequest) (DetailHonor, error) {
	if err := validasiUbahStatus(body); err != nil {
		return DetailHonor{}, err
	}

	detail, err := s.repo.UbahStatusHonor(ctx, id)
	switch {
	case errors.Is(err, ErrHonorTidakDitemukan):
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
	case errors.Is(err, ErrHonorSudahFinal):
		return DetailHonor{}, httpx.BadRequest("Honor sudah final", err)
	case err != nil:
		return DetailHonor{}, err
	}

	s.aktivitas.Catat(ctx, userID, aktivitasFinal(detail))
	return detail, nil
}

func validasiUbahStatus(body UbahStatusHonorRequest) error {
	switch strings.TrimSpace(body.Status) {
	case "":
		return httpx.BadRequest("Status wajib diisi", nil)
	case statusFinal:
		return nil
	}
	return httpx.BadRequest("Status harus final", nil)
}

func (s *Service) UbahHonor(ctx context.Context, id uuid.UUID, body UbahHonorRequest) (DetailHonor, error) {
	u, err := validasiUbahHonor(id, body)
	if err != nil {
		return DetailHonor{}, err
	}

	detail, err := s.repo.UbahHonor(ctx, u)
	var minus *TotalHonorMinus
	switch {
	case errors.Is(err, ErrHonorTidakDitemukan):
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
	case errors.Is(err, ErrHonorSudahFinal):
		return DetailHonor{}, httpx.BadRequest("Penyesuaian honor yang sudah final tidak bisa diubah", err)
	case errors.As(err, &minus):
		return DetailHonor{}, pesanTotalMinus(minus, err)
	case err != nil:
		return DetailHonor{}, err
	}
	return detail, nil
}

func validasiUbahHonor(id uuid.UUID, body UbahHonorRequest) (UbahHonor, error) {
	if !body.Penyesuaian.Set && !body.Catatan.Set {
		return UbahHonor{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahHonor{ID: id}

	if body.Penyesuaian.Set {
		if body.Penyesuaian.Null {
			return UbahHonor{}, httpx.BadRequest("Penyesuaian tidak boleh kosong", nil)
		}
		if err := validasiPenyesuaian(body.Penyesuaian.V); err != nil {
			return UbahHonor{}, err
		}
		u.SetPenyesuaian = true
		u.Penyesuaian = body.Penyesuaian.V
	}

	if body.Catatan.Set {
		u.SetCatatan = true
		if !body.Catatan.Null {
			if c := strings.TrimSpace(body.Catatan.V); c != "" {
				u.Catatan = &c
			}
		}
	}

	return u, nil
}

func (s *Service) TambahItemHonor(ctx context.Context, id uuid.UUID, body TambahItemRequest) (DetailHonor, error) {
	ids, err := validasiPertemuanTutorIDs(body.PertemuanTutorIDs)
	if err != nil {
		return DetailHonor{}, err
	}

	detail, err := s.repo.TambahItemHonor(ctx, id, ids)
	if err != nil {
		if e, ok := petakanErrorItem(err); ok {
			return DetailHonor{}, e
		}
		var minus *TotalHonorMinus
		switch {
		case errors.Is(err, ErrHonorTidakDitemukan):
			return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
		case errors.Is(err, ErrHonorSudahFinal):
			return DetailHonor{}, httpx.BadRequest("Honor yang sudah final tidak bisa ditambah pertemuan", err)
		case errors.As(err, &minus):
			return DetailHonor{}, pesanTotalMinus(minus, err)
		}
		return DetailHonor{}, err
	}
	return detail, nil
}

func (s *Service) HapusItemHonor(ctx context.Context, id, itemID uuid.UUID) (DetailHonor, error) {
	detail, err := s.repo.HapusItemHonor(ctx, id, itemID)
	var minus *TotalHonorMinus
	switch {
	case errors.Is(err, ErrHonorTidakDitemukan):
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
	case errors.Is(err, ErrItemHonorTidakDitemukan):
		return DetailHonor{}, httpx.NotFound("Item honor tidak ditemukan", err)
	case errors.Is(err, ErrHonorSudahFinal):
		return DetailHonor{}, httpx.BadRequest("Pertemuan di honor yang sudah final tidak bisa dikeluarkan", err)
	case errors.Is(err, ErrItemHonorTerakhir):
		return DetailHonor{}, httpx.BadRequest("Honor minimal harus punya satu pertemuan", err)
	case errors.As(err, &minus):
		return DetailHonor{}, httpx.BadRequest(fmt.Sprintf("Total honor jadi minus setelah pertemuan dikeluarkan (subtotal %s, penyesuaian %s), ubah penyesuaian dulu", minus.Subtotal.StringFixed(2), minus.Penyesuaian.StringFixed(2)), err)
	case err != nil:
		return DetailHonor{}, err
	}
	return detail, nil
}

func (s *Service) HapusHonor(ctx context.Context, id uuid.UUID) error {
	err := s.repo.HapusHonor(ctx, id)
	switch {
	case errors.Is(err, ErrHonorTidakDitemukan):
		return httpx.NotFound("Honor tidak ditemukan", err)
	case errors.Is(err, ErrHonorSudahFinal):
		return httpx.BadRequest("Honor yang sudah final tidak bisa dihapus", err)
	}
	return err
}

func (s *Service) CatatPembayaran(ctx context.Context, createdBy uuid.UUID, body CatatPembayaranRequest) (DetailHonor, error) {
	p, err := validasiPembayaran(createdBy, body)
	if err != nil {
		return DetailHonor{}, err
	}

	bukti, tutup, err := siapkanBukti(ctx, p.HonorID, body.Bukti)
	if err != nil {
		return DetailHonor{}, err
	}
	defer tutup()
	p.Bukti = bukti

	tercatat, err := s.repo.CatatPembayaran(ctx, p)
	var melebihi *PembayaranMelebihiSisa
	var sebelum *TanggalBayarSebelumHonor
	switch {
	case errors.Is(err, ErrHonorTidakDitemukan):
		return DetailHonor{}, httpx.NotFound("Honor tidak ditemukan", err)
	case errors.Is(err, ErrHonorMasihDraft):
		return DetailHonor{}, httpx.BadRequest("Honor masih draft, finalkan dulu", err)
	case errors.Is(err, ErrHonorSudahLunas):
		return DetailHonor{}, httpx.BadRequest("Honor sudah lunas", err)
	case errors.As(err, &melebihi):
		return DetailHonor{}, httpx.BadRequest(fmt.Sprintf("Jumlah pembayaran (%s) melebihi sisa honor (%s)", melebihi.Jumlah.StringFixed(2), melebihi.Sisa.StringFixed(2)), err)
	case errors.Is(err, ErrTanggalBayarMasaDepan):
		return DetailHonor{}, httpx.BadRequest("Tanggal bayar tidak boleh melebihi hari ini", err)
	case errors.As(err, &sebelum):
		return DetailHonor{}, httpx.BadRequest(fmt.Sprintf("Tanggal bayar tidak boleh sebelum tanggal honor (%s)", sebelum.Tanggal), err)
	case err != nil:
		return DetailHonor{}, err
	}

	s.aktivitas.Catat(ctx, createdBy, aktivitasPembayaran(tercatat))
	s.emailDibayar(tercatat, createdBy)
	return tercatat.Detail, nil
}

func validasiPembayaran(createdBy uuid.UUID, body CatatPembayaranRequest) (PembayaranBaru, error) {
	raw := strings.TrimSpace(body.HonorID)
	if raw == "" {
		return PembayaranBaru{}, httpx.BadRequest("Honor wajib dipilih", nil)
	}
	honorID, err := uuid.Parse(raw)
	if err != nil {
		return PembayaranBaru{}, httpx.BadRequest("Id honor tidak valid", err)
	}

	if body.Jumlah == nil {
		return PembayaranBaru{}, httpx.BadRequest("Jumlah pembayaran wajib diisi", nil)
	}
	jumlah := *body.Jumlah
	if !jumlah.IsPositive() {
		return PembayaranBaru{}, httpx.BadRequest("Jumlah pembayaran harus lebih dari 0", nil)
	}
	if !jumlah.Equal(jumlah.Round(2)) {
		return PembayaranBaru{}, httpx.BadRequest("Jumlah pembayaran maksimal 2 angka di belakang koma", nil)
	}
	if jumlah.GreaterThanOrEqual(batasNominal) {
		return PembayaranBaru{}, httpx.BadRequest("Jumlah pembayaran melebihi batas maksimal", nil)
	}

	var tanggal *time.Time
	if t := strings.TrimSpace(body.TanggalBayar); t != "" {
		parsed, err := time.Parse("2006-01-02", t)
		if err != nil {
			return PembayaranBaru{}, httpx.BadRequest("Tanggal bayar harus berformat YYYY-MM-DD", err)
		}
		tanggal = &parsed
	}

	var catatan *string
	if c := strings.TrimSpace(body.Catatan); c != "" {
		catatan = &c
	}

	return PembayaranBaru{
		HonorID:      honorID,
		Jumlah:       jumlah,
		TanggalBayar: tanggal,
		Catatan:      catatan,
		CreatedBy:    createdBy,
	}, nil
}

func siapkanBukti(ctx context.Context, honorID uuid.UUID, headers []*multipart.FileHeader) (*BuktiBaru, func(), error) {
	if len(headers) == 0 {
		return nil, func() {}, nil
	}
	if len(headers) > 1 {
		return nil, nil, httpx.BadRequest("Bukti pembayaran hanya boleh satu foto", nil)
	}

	fh := headers[0]
	if fh.Size > maksUkuranBukti {
		return nil, nil, buktiTerlaluBesar(nil)
	}

	f, err := fh.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("buka bukti pembayaran honor: %w", err)
	}
	tutup := func() { f.Close() }

	format, ok, err := photo.Detect(f)
	if err != nil {
		tutup()
		return nil, nil, fmt.Errorf("baca bukti pembayaran honor: %w", err)
	}
	if !ok {
		tutup()
		return nil, nil, httpx.BadRequest("Bukti pembayaran harus berformat JPG, PNG, WEBP, atau HEIC", nil)
	}

	bukti := &BuktiBaru{Isi: f, Ukuran: fh.Size}
	if format == photo.HEIC {
		jpeg, err := photo.HEICToJPEG(ctx, f)
		if err != nil {
			tutup()
			return nil, nil, heicError(err)
		}
		format, bukti.Isi, bukti.Ukuran = photo.JPEG, bytes.NewReader(jpeg), int64(len(jpeg))
	}
	bukti.Key = fmt.Sprintf("honor/%s/%s.%s", honorID, uuid.New(), format.Extension)
	bukti.ContentType = format.ContentType
	return bukti, tutup, nil
}

func buktiTerlaluBesar(cause error) error {
	return httpx.BadRequest(fmt.Sprintf("Bukti pembayaran maksimal %d MB", maksUkuranBukti>>20), cause)
}

func heicError(err error) error {
	switch {
	case errors.Is(err, photo.ErrHEICTooLarge):
		return httpx.BadRequest(fmt.Sprintf("Resolusi foto HEIC maksimal %d megapiksel, coba pakai JPG atau PNG", photo.MaxHEICMegapixels), err)
	case errors.Is(err, photo.ErrHEICUnreadable):
		return httpx.BadRequest("Foto HEIC ini tidak bisa dibaca, coba pakai JPG atau PNG", err)
	}
	return fmt.Errorf("ubah bukti pembayaran heic: %w", err)
}

func (s *Service) GetListHonor(ctx context.Context, p ListHonorParams) ([]HonorListItem, int64, error) {
	f, err := buildHonorFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListHonor(ctx, f)
}

func (s *Service) GetListHonorTutor(ctx context.Context, a auth.Actor, tutorID uuid.UUID, p ListHonorParams) ([]HonorListItem, int64, error) {
	if !a.BolehAkses(tutorID) {
		return nil, 0, httpx.Forbidden("Kamu hanya bisa melihat honor milikmu sendiri")
	}

	f, err := buildHonorFilter(p)
	if err != nil {
		return nil, 0, err
	}

	if !a.IsOwner {
		f.Status = statusUntukTutor(f.Status)
		if f.Status == nil {
			return []HonorListItem{}, 0, nil
		}
	}

	if err := s.repo.CekTutor(ctx, tutorID); err != nil {
		if errors.Is(err, ErrTutorTidakDitemukan) {
			return nil, 0, httpx.NotFound("Tutor tidak ditemukan", err)
		}
		return nil, 0, err
	}

	f.TutorID = &tutorID
	return s.repo.GetListHonor(ctx, f)
}

func statusUntukTutor(status []string) []string {
	if len(status) == 0 || slices.Contains(status, statusFinal) {
		return []string{statusFinal}
	}
	return nil
}

func buildHonorFilter(p ListHonorParams) (HonorFilter, error) {
	f := HonorFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return HonorFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return HonorFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return HonorFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	status, err := pilihanQuery(p.Status, statusHonorBoleh, "Query status harus draft atau final")
	if err != nil {
		return HonorFilter{}, err
	}
	f.Status = status

	statusPembayaran, err := pilihanQuery(p.StatusPembayaran, statusPembayaranBoleh, "Query status_pembayaran harus belum, sebagian, atau lunas")
	if err != nil {
		return HonorFilter{}, err
	}
	f.StatusPembayaran = statusPembayaran

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return HonorFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	return f, nil
}

func pilihanQuery(raw []string, boleh map[string]struct{}, pesan string) ([]string, error) {
	var hasil []string
	seen := make(map[string]struct{}, len(boleh))
	for _, r := range raw {
		for _, v := range strings.Split(r, ",") {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			if _, ok := boleh[v]; !ok {
				return nil, httpx.BadRequest(pesan, nil)
			}
			if _, ok := seen[v]; ok {
				continue
			}
			seen[v] = struct{}{}
			hasil = append(hasil, v)
		}
	}
	return hasil, nil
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
