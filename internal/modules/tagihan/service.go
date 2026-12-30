package tagihan

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/httpx"
)

const (
	maksItemTagihan = 500
	statusFinal     = "final"
)

var batasNominal = decimal.New(1, 16)

var (
	statusTagihanBoleh    = map[string]struct{}{"draft": {}, "final": {}}
	statusPembayaranBoleh = map[string]struct{}{"belum": {}, "sebagian": {}, "lunas": {}}
)

type repository interface {
	ListCalonTagihan(ctx context.Context, f CalonFilter) ([]CalonTagihanSiswa, int64, error)
	CreateTagihan(ctx context.Context, n TagihanBaru) (DetailTagihan, error)
	GetListTagihan(ctx context.Context, f TagihanFilter) ([]TagihanListItem, int64, error)
	GetDetailTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error)
	UbahStatusTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error)
	UbahTagihan(ctx context.Context, u UbahTagihan) (DetailTagihan, error)
	TambahItemTagihan(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (DetailTagihan, error)
	HapusItemTagihan(ctx context.Context, id, itemID uuid.UUID) (DetailTagihan, error)
	HapusTagihan(ctx context.Context, id uuid.UUID) error
	CatatPembayaran(ctx context.Context, p PembayaranBaru) (DetailTagihan, error)
	CekSiswa(ctx context.Context, id uuid.UUID) error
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

func (s *Service) ListCalonTagihan(ctx context.Context, p ListCalonParams) ([]CalonTagihanSiswa, int64, error) {
	f := CalonFilter{Paging: p.Paging}
	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}
	return s.repo.ListCalonTagihan(ctx, f)
}

func (s *Service) CreateTagihan(ctx context.Context, createdBy uuid.UUID, body CreateTagihanRequest) (DetailTagihan, error) {
	n, err := validasiTagihanBaru(createdBy, body)
	if err != nil {
		return DetailTagihan{}, err
	}

	detail, err := s.repo.CreateTagihan(ctx, n)
	if err != nil {
		if e, ok := petakanErrorItem(err); ok {
			return DetailTagihan{}, e
		}
		var diskon *DiskonMelebihiSubtotal
		switch {
		case errors.Is(err, ErrSiswaTidakDitemukan):
			return DetailTagihan{}, httpx.BadRequest("Siswa tidak ditemukan", err)
		case errors.As(err, &diskon):
			return DetailTagihan{}, httpx.BadRequest(fmt.Sprintf("Diskon (%s) melebihi subtotal (%s)", diskon.Diskon.StringFixed(2), diskon.Subtotal.StringFixed(2)), err)
		}
		return DetailTagihan{}, err
	}
	return detail, nil
}

func petakanErrorItem(err error) (error, bool) {
	var tidakAda *PertemuanSiswaTidakDitemukan
	var bukanMilik *BukanMilikSiswa
	var belumSelesai *PertemuanBelumSelesai
	var tidakHadir *SiswaTidakHadir
	var sudahDitagih *PertemuanSudahDitagih
	switch {
	case errors.As(err, &tidakAda):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan siswa dengan id %s tidak ditemukan", tidakAda.ID), err), true
	case errors.As(err, &bukanMilik):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan siswa dengan id %s bukan milik siswa %s", bukanMilik.ID, bukanMilik.NamaSiswa), err), true
	case errors.As(err, &belumSelesai):
		if belumSelesai.Batal {
			return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s sudah dibatalkan", belumSelesai.NamaMapel, belumSelesai.Tanggal), err), true
		}
		return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s belum selesai", belumSelesai.NamaMapel, belumSelesai.Tanggal), err), true
	case errors.As(err, &tidakHadir):
		return httpx.BadRequest(fmt.Sprintf("Siswa %s tidak hadir di pertemuan %s tanggal %s", tidakHadir.NamaSiswa, tidakHadir.NamaMapel, tidakHadir.Tanggal), err), true
	case errors.As(err, &sudahDitagih):
		return httpx.Conflict(fmt.Sprintf("Pertemuan %s tanggal %s sudah ditagih", sudahDitagih.NamaMapel, sudahDitagih.Tanggal), err), true
	case errors.Is(err, ErrSudahDitagihBersamaan):
		return httpx.Conflict("Sebagian pertemuan sudah ditagih, muat ulang calon tagihan", err), true
	}
	return nil, false
}

func validasiTagihanBaru(createdBy uuid.UUID, body CreateTagihanRequest) (TagihanBaru, error) {
	raw := strings.TrimSpace(body.SiswaID)
	if raw == "" {
		return TagihanBaru{}, httpx.BadRequest("Siswa wajib dipilih", nil)
	}
	siswaID, err := uuid.Parse(raw)
	if err != nil {
		return TagihanBaru{}, httpx.BadRequest("Id siswa tidak valid", err)
	}

	ids, err := validasiPertemuanSiswaIDs(body.PertemuanSiswaIDs)
	if err != nil {
		return TagihanBaru{}, err
	}

	diskon := decimal.Zero
	if body.Diskon != nil {
		if err := validasiDiskon(*body.Diskon); err != nil {
			return TagihanBaru{}, err
		}
		diskon = *body.Diskon
	}

	var catatan *string
	if c := strings.TrimSpace(body.Catatan); c != "" {
		catatan = &c
	}

	return TagihanBaru{
		SiswaID:           siswaID,
		PertemuanSiswaIDs: ids,
		Diskon:            diskon,
		Catatan:           catatan,
		CreatedBy:         createdBy,
	}, nil
}

func (s *Service) GetListTagihan(ctx context.Context, p ListTagihanParams) ([]TagihanListItem, int64, error) {
	f, err := buildTagihanFilter(p)
	if err != nil {
		return nil, 0, err
	}
	return s.repo.GetListTagihan(ctx, f)
}

func validasiPertemuanSiswaIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return nil, httpx.BadRequest("Pertemuan wajib dipilih", nil)
	}
	if len(raw) > maksItemTagihan {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d pertemuan per tagihan", maksItemTagihan), nil)
	}
	ids := make([]uuid.UUID, 0, len(raw))
	seen := make(map[uuid.UUID]struct{}, len(raw))
	for i, s := range raw {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			return nil, httpx.BadRequest(fmt.Sprintf("Id pertemuan siswa ke-%d tidak valid", i+1), err)
		}
		if _, ok := seen[id]; ok {
			return nil, httpx.BadRequest(fmt.Sprintf("Pertemuan siswa dengan id %s dikirim lebih dari sekali", id), nil)
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

func validasiDiskon(diskon decimal.Decimal) error {
	if diskon.IsNegative() {
		return httpx.BadRequest("Diskon tidak boleh negatif", nil)
	}
	if !diskon.Equal(diskon.Round(2)) {
		return httpx.BadRequest("Diskon maksimal 2 angka di belakang koma", nil)
	}
	if diskon.GreaterThanOrEqual(batasNominal) {
		return httpx.BadRequest("Diskon melebihi batas maksimal", nil)
	}
	return nil
}

func (s *Service) UbahStatusTagihan(ctx context.Context, userID, id uuid.UUID, body UbahStatusTagihanRequest) (DetailTagihan, error) {
	if err := validasiUbahStatus(body); err != nil {
		return DetailTagihan{}, err
	}

	detail, err := s.repo.UbahStatusTagihan(ctx, id)
	switch {
	case errors.Is(err, ErrTagihanTidakDitemukan):
		return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
	case errors.Is(err, ErrTagihanSudahFinal):
		return DetailTagihan{}, httpx.BadRequest("Tagihan sudah final", err)
	case err != nil:
		return DetailTagihan{}, err
	}

	s.aktivitas.Catat(ctx, userID, aktivitasFinal(detail))
	return detail, nil
}

func validasiUbahStatus(body UbahStatusTagihanRequest) error {
	switch strings.TrimSpace(body.Status) {
	case "":
		return httpx.BadRequest("Status wajib diisi", nil)
	case statusFinal:
		return nil
	}
	return httpx.BadRequest("Status harus final", nil)
}

func (s *Service) UbahTagihan(ctx context.Context, id uuid.UUID, body UbahTagihanRequest) (DetailTagihan, error) {
	u, err := validasiUbahTagihan(id, body)
	if err != nil {
		return DetailTagihan{}, err
	}

	detail, err := s.repo.UbahTagihan(ctx, u)
	var diskon *DiskonMelebihiSubtotal
	switch {
	case errors.Is(err, ErrTagihanTidakDitemukan):
		return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
	case errors.Is(err, ErrTagihanSudahFinal):
		return DetailTagihan{}, httpx.BadRequest("Diskon tagihan yang sudah final tidak bisa diubah", err)
	case errors.As(err, &diskon):
		return DetailTagihan{}, httpx.BadRequest(fmt.Sprintf("Diskon (%s) melebihi subtotal (%s)", diskon.Diskon.StringFixed(2), diskon.Subtotal.StringFixed(2)), err)
	case err != nil:
		return DetailTagihan{}, err
	}
	return detail, nil
}

func validasiUbahTagihan(id uuid.UUID, body UbahTagihanRequest) (UbahTagihan, error) {
	if !body.Diskon.Set && !body.Catatan.Set {
		return UbahTagihan{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahTagihan{ID: id}

	if body.Diskon.Set {
		if body.Diskon.Null {
			return UbahTagihan{}, httpx.BadRequest("Diskon tidak boleh kosong", nil)
		}
		if err := validasiDiskon(body.Diskon.V); err != nil {
			return UbahTagihan{}, err
		}
		u.SetDiskon = true
		u.Diskon = body.Diskon.V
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

func (s *Service) TambahItemTagihan(ctx context.Context, id uuid.UUID, body TambahItemRequest) (DetailTagihan, error) {
	ids, err := validasiPertemuanSiswaIDs(body.PertemuanSiswaIDs)
	if err != nil {
		return DetailTagihan{}, err
	}

	detail, err := s.repo.TambahItemTagihan(ctx, id, ids)
	if err != nil {
		if e, ok := petakanErrorItem(err); ok {
			return DetailTagihan{}, e
		}
		switch {
		case errors.Is(err, ErrTagihanTidakDitemukan):
			return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
		case errors.Is(err, ErrTagihanSudahFinal):
			return DetailTagihan{}, httpx.BadRequest("Tagihan yang sudah final tidak bisa ditambah pertemuan", err)
		}
		return DetailTagihan{}, err
	}
	return detail, nil
}

func (s *Service) HapusItemTagihan(ctx context.Context, id, itemID uuid.UUID) (DetailTagihan, error) {
	detail, err := s.repo.HapusItemTagihan(ctx, id, itemID)
	var diskon *DiskonMelebihiSubtotal
	switch {
	case errors.Is(err, ErrTagihanTidakDitemukan):
		return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
	case errors.Is(err, ErrItemTagihanTidakDitemukan):
		return DetailTagihan{}, httpx.NotFound("Item tagihan tidak ditemukan", err)
	case errors.Is(err, ErrTagihanSudahFinal):
		return DetailTagihan{}, httpx.BadRequest("Pertemuan di tagihan yang sudah final tidak bisa dikeluarkan", err)
	case errors.Is(err, ErrItemTagihanTerakhir):
		return DetailTagihan{}, httpx.BadRequest("Tagihan minimal harus punya satu pertemuan", err)
	case errors.As(err, &diskon):
		return DetailTagihan{}, httpx.BadRequest(fmt.Sprintf("Diskon (%s) melebihi subtotal setelah pertemuan dikeluarkan (%s), kurangi diskon dulu", diskon.Diskon.StringFixed(2), diskon.Subtotal.StringFixed(2)), err)
	case err != nil:
		return DetailTagihan{}, err
	}
	return detail, nil
}

func (s *Service) HapusTagihan(ctx context.Context, id uuid.UUID) error {
	err := s.repo.HapusTagihan(ctx, id)
	switch {
	case errors.Is(err, ErrTagihanTidakDitemukan):
		return httpx.NotFound("Tagihan tidak ditemukan", err)
	case errors.Is(err, ErrTagihanSudahFinal):
		return httpx.BadRequest("Tagihan yang sudah final tidak bisa dihapus", err)
	}
	return err
}

func (s *Service) CatatPembayaran(ctx context.Context, createdBy uuid.UUID, body CatatPembayaranRequest) (DetailTagihan, error) {
	p, err := validasiPembayaran(createdBy, body)
	if err != nil {
		return DetailTagihan{}, err
	}

	detail, err := s.repo.CatatPembayaran(ctx, p)
	var melebihi *PembayaranMelebihiSisa
	var sebelum *TanggalBayarSebelumTagihan
	switch {
	case errors.Is(err, ErrTagihanTidakDitemukan):
		return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
	case errors.Is(err, ErrTagihanMasihDraft):
		return DetailTagihan{}, httpx.BadRequest("Tagihan masih draft, finalkan dulu", err)
	case errors.Is(err, ErrTagihanSudahLunas):
		return DetailTagihan{}, httpx.BadRequest("Tagihan sudah lunas", err)
	case errors.As(err, &melebihi):
		return DetailTagihan{}, httpx.BadRequest(fmt.Sprintf("Jumlah pembayaran (%s) melebihi sisa tagihan (%s)", melebihi.Jumlah.StringFixed(2), melebihi.Sisa.StringFixed(2)), err)
	case errors.Is(err, ErrTanggalBayarMasaDepan):
		return DetailTagihan{}, httpx.BadRequest("Tanggal bayar tidak boleh melebihi hari ini", err)
	case errors.As(err, &sebelum):
		return DetailTagihan{}, httpx.BadRequest(fmt.Sprintf("Tanggal bayar tidak boleh sebelum tanggal tagihan (%s)", sebelum.Tanggal), err)
	case err != nil:
		return DetailTagihan{}, err
	}

	s.aktivitas.Catat(ctx, createdBy, aktivitasPembayaran(detail, p))
	return detail, nil
}

func validasiPembayaran(createdBy uuid.UUID, body CatatPembayaranRequest) (PembayaranBaru, error) {
	raw := strings.TrimSpace(body.TagihanID)
	if raw == "" {
		return PembayaranBaru{}, httpx.BadRequest("Tagihan wajib dipilih", nil)
	}
	tagihanID, err := uuid.Parse(raw)
	if err != nil {
		return PembayaranBaru{}, httpx.BadRequest("Id tagihan tidak valid", err)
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
		TagihanID:    tagihanID,
		Jumlah:       jumlah,
		TanggalBayar: tanggal,
		Catatan:      catatan,
		CreatedBy:    createdBy,
	}, nil
}

func (s *Service) GetDetailTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error) {
	detail, err := s.repo.GetDetailTagihan(ctx, id)
	if errors.Is(err, ErrTagihanTidakDitemukan) {
		return DetailTagihan{}, httpx.NotFound("Tagihan tidak ditemukan", err)
	}
	if err != nil {
		return DetailTagihan{}, err
	}
	return detail, nil
}

func (s *Service) GetListTagihanSiswa(ctx context.Context, siswaID uuid.UUID, p ListTagihanParams) ([]TagihanListItem, int64, error) {
	f, err := buildTagihanFilter(p)
	if err != nil {
		return nil, 0, err
	}

	if err := s.repo.CekSiswa(ctx, siswaID); err != nil {
		if errors.Is(err, ErrSiswaTidakDitemukan) {
			return nil, 0, httpx.NotFound("Siswa tidak ditemukan", err)
		}
		return nil, 0, err
	}

	f.SiswaID = &siswaID
	return s.repo.GetListTagihan(ctx, f)
}

func buildTagihanFilter(p ListTagihanParams) (TagihanFilter, error) {
	f := TagihanFilter{Paging: p.Paging}

	if search := strings.TrimSpace(p.Search); search != "" {
		f.Search = &search
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return TagihanFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return TagihanFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return TagihanFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	status, err := pilihanQuery(p.Status, statusTagihanBoleh, "Query status harus draft atau final")
	if err != nil {
		return TagihanFilter{}, err
	}
	f.Status = status

	statusPembayaran, err := pilihanQuery(p.StatusPembayaran, statusPembayaranBoleh, "Query status_pembayaran harus belum, sebagian, atau lunas")
	if err != nil {
		return TagihanFilter{}, err
	}
	f.StatusPembayaran = statusPembayaran

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return TagihanFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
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
