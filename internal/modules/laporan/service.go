package laporan

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"bimbelin/internal/helpers/optional"
	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/sources/ai"
)

const (
	maksPertemuanLaporan = 30
	maksPanjangNarasi    = 50000
	batasWaktuNarasi     = 2 * time.Minute
)

//go:embed instruksi_narasi.txt
var instruksiNarasi string

type repository interface {
	SiapkanLaporan(ctx context.Context, n LaporanBaru) (BahanLaporan, error)
	SimpanLaporan(ctx context.Context, n LaporanBaru, narasi string) (DetailLaporan, error)
	ListLaporanSiswa(ctx context.Context, siswaID uuid.UUID, f LaporanFilter) ([]DetailLaporan, int64, error)
	UbahLaporan(ctx context.Context, u UbahLaporan) (DetailLaporan, error)
	HapusLaporan(ctx context.Context, id uuid.UUID) (RingkasanLaporan, error)
	FinalkanLaporan(ctx context.Context, id uuid.UUID) (LaporanDifinalkan, error)
	GetDataPDF(ctx context.Context, id uuid.UUID) (DataPDF, error)
}

type penulis interface {
	TulisStream(ctx context.Context, p ai.Permintaan, kirim func(teks string) error) (ai.Hasil, error)
}

type Service struct {
	repo      repository
	penulis   penulis
	aktivitas pencatatAktivitas
	instruksi string
}

func NewService(repo repository, p penulis, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      repo,
		penulis:   p,
		aktivitas: aktivitas,
		instruksi: strings.TrimSpace(instruksiNarasi),
	}
}

func (s *Service) SiapkanNarasi(ctx context.Context, body NarasiRequest) (NarasiSiap, error) {
	n, err := validasiPilihan(body)
	if err != nil {
		return NarasiSiap{}, err
	}

	bahan, err := s.repo.SiapkanLaporan(ctx, n)
	if err != nil {
		return NarasiSiap{}, petakanErrorItem(err)
	}

	if s.instruksi == "" {
		return NarasiSiap{}, httpx.ServiceUnavailable("Instruksi narasi AI belum diisi", nil)
	}

	samar, sm := buatSamaran(bahan)
	return NarasiSiap{
		permintaan: ai.Permintaan{
			Instruksi: s.instruksi,
			Isi:       susunIsiNarasi(samar, n),
		},
		samaran: sm,
		nilai:   bahan.Nilai,
	}, nil
}

func (s *Service) TulisNarasi(ctx context.Context, siap NarasiSiap, kirim func(teks string) error) (string, error) {
	aiCtx, cancel := context.WithTimeout(ctx, batasWaktuNarasi)
	defer cancel()

	sm := siap.samaran
	if sm == nil {
		sm = &samaran{}
	}
	pulih := sm.pemulih()

	hasil, err := s.penulis.TulisStream(aiCtx, siap.permintaan, func(potongan string) error {
		if teks := pulih.tambah(potongan); teks != "" {
			return kirim(teks)
		}
		return nil
	})
	if err != nil {
		return "", petakanErrorAI(err)
	}
	if teks := pulih.akhir(); teks != "" {
		if err := kirim(teks); err != nil {
			return "", fmt.Errorf("kirim sisa narasi: %w", err)
		}
	}
	return sm.pulihkan(hasil.Teks), nil
}

func (s *Service) CreateLaporan(ctx context.Context, createdBy uuid.UUID, body CreateLaporanRequest) (DetailLaporan, error) {
	n, err := validasiPilihan(body.NarasiRequest)
	if err != nil {
		return DetailLaporan{}, err
	}
	n.CreatedBy = createdBy

	narasi, err := validasiNarasi(body.Narasi)
	if err != nil {
		return DetailLaporan{}, err
	}

	detail, err := s.repo.SimpanLaporan(ctx, n, narasi)
	switch {
	case errors.Is(err, ErrSudahDilaporkanBersamaan):
		return DetailLaporan{}, httpx.Conflict("Sebagian pertemuan sudah masuk laporan lain, muat ulang data pertemuan", err)
	case err != nil:
		return DetailLaporan{}, petakanErrorItem(err)
	}
	return detail, nil
}

func (s *Service) GetListLaporanSiswa(ctx context.Context, siswaID uuid.UUID, p ListLaporanParams) ([]DetailLaporan, int64, error) {
	f, err := buatFilterLaporan(p)
	if err != nil {
		return nil, 0, err
	}

	items, total, err := s.repo.ListLaporanSiswa(ctx, siswaID, f)
	if errors.Is(err, ErrSiswaTidakDitemukan) {
		return nil, 0, httpx.NotFound("Siswa tidak ditemukan", err)
	}
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Service) UbahLaporan(ctx context.Context, id uuid.UUID, body UbahLaporanRequest) (DetailLaporan, error) {
	u, err := validasiUbahLaporan(id, body)
	if err != nil {
		return DetailLaporan{}, err
	}

	detail, err := s.repo.UbahLaporan(ctx, u)
	var luarPeriode *PertemuanDiLuarPeriode
	switch {
	case errors.Is(err, ErrLaporanTidakDitemukan):
		return DetailLaporan{}, httpx.NotFound("Laporan tidak ditemukan", err)
	case errors.Is(err, ErrLaporanSudahFinal):
		return DetailLaporan{}, httpx.BadRequest("Laporan yang sudah final tidak bisa diubah", err)
	case errors.Is(err, ErrPeriodeTerbalik):
		return DetailLaporan{}, httpx.BadRequest("Periode mulai tidak boleh setelah periode selesai", err)
	case errors.As(err, &luarPeriode):
		return DetailLaporan{}, httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s di luar periode laporan", luarPeriode.NamaMapel, luarPeriode.Tanggal), err)
	case err != nil:
		return DetailLaporan{}, err
	}
	return detail, nil
}

func validasiUbahLaporan(id uuid.UUID, body UbahLaporanRequest) (UbahLaporan, error) {
	if !body.Narasi.Set && !body.PeriodeMulai.Set && !body.PeriodeSelesai.Set {
		return UbahLaporan{}, httpx.BadRequest("Tidak ada data yang diubah", nil)
	}

	u := UbahLaporan{ID: id}

	if body.Narasi.Set {
		if body.Narasi.Null {
			return UbahLaporan{}, httpx.BadRequest("Narasi wajib diisi", nil)
		}
		narasi, err := validasiNarasi(body.Narasi.V)
		if err != nil {
			return UbahLaporan{}, err
		}
		u.SetNarasi = true
		u.Narasi = narasi
	}

	mulai, err := periodeOpsional("Periode mulai", body.PeriodeMulai)
	if err != nil {
		return UbahLaporan{}, err
	}
	selesai, err := periodeOpsional("Periode selesai", body.PeriodeSelesai)
	if err != nil {
		return UbahLaporan{}, err
	}
	if mulai != nil && selesai != nil && mulai.After(*selesai) {
		return UbahLaporan{}, httpx.BadRequest("Periode mulai tidak boleh setelah periode selesai", nil)
	}
	u.PeriodeMulai = mulai
	u.PeriodeSelesai = selesai

	return u, nil
}

func periodeOpsional(nama string, v optional.Value[string]) (*time.Time, error) {
	if !v.Set {
		return nil, nil
	}
	if v.Null {
		return nil, httpx.BadRequest(nama+" wajib diisi", nil)
	}
	t, err := tanggalWajib(nama, v.V)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *Service) UbahStatusLaporan(ctx context.Context, userID, id uuid.UUID, body UbahStatusLaporanRequest) (DetailLaporan, error) {
	switch strings.TrimSpace(body.Status) {
	case "":
		return DetailLaporan{}, httpx.BadRequest("Status wajib diisi", nil)
	case "final":
	default:
		return DetailLaporan{}, httpx.BadRequest("Status harus final", nil)
	}

	laporan, err := s.repo.FinalkanLaporan(ctx, id)
	switch {
	case errors.Is(err, ErrLaporanTidakDitemukan):
		return DetailLaporan{}, httpx.NotFound("Laporan tidak ditemukan", err)
	case errors.Is(err, ErrLaporanSudahFinal):
		return DetailLaporan{}, httpx.BadRequest("Laporan sudah final", err)
	case err != nil:
		return DetailLaporan{}, err
	}

	s.aktivitas.Catat(ctx, userID, "Memfinalkan "+sebutLaporan(laporan.Ringkasan))
	return laporan.Detail, nil
}

func (s *Service) HapusLaporan(ctx context.Context, userID, id uuid.UUID) error {
	ringkasan, err := s.repo.HapusLaporan(ctx, id)
	switch {
	case errors.Is(err, ErrLaporanTidakDitemukan):
		return httpx.NotFound("Laporan tidak ditemukan", err)
	case errors.Is(err, ErrLaporanSudahFinal):
		return httpx.BadRequest("Laporan yang sudah final tidak bisa dihapus", err)
	case err != nil:
		return err
	}

	s.aktivitas.Catat(ctx, userID, "Menghapus "+sebutLaporan(ringkasan))
	return nil
}

func (s *Service) DownloadPDF(ctx context.Context, id uuid.UUID) (FilePDF, error) {
	d, err := s.repo.GetDataPDF(ctx, id)
	if errors.Is(err, ErrLaporanTidakDitemukan) {
		return FilePDF{}, httpx.NotFound("Laporan tidak ditemukan", err)
	}
	if err != nil {
		return FilePDF{}, err
	}
	if !d.Final {
		return FilePDF{}, httpx.BadRequest("Laporan harus difinalkan dulu sebelum di-download", ErrLaporanBelumFinal)
	}

	isi, err := buatPDF(d)
	if err != nil {
		return FilePDF{}, err
	}
	return FilePDF{Nama: namaFilePDF(d.NamaSiswa, d.PeriodeSelesai), Isi: isi}, nil
}

func buatFilterLaporan(p ListLaporanParams) (LaporanFilter, error) {
	f := LaporanFilter{Paging: p.Paging}

	if raw := strings.TrimSpace(p.MapelID); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return LaporanFilter{}, httpx.BadRequest("Query mapel_id harus berupa angka", err)
		}
		if id < 1 {
			return LaporanFilter{}, httpx.BadRequest("Query mapel_id tidak valid", nil)
		}
		f.MapelID = &id
	}

	switch status := strings.TrimSpace(p.Status); status {
	case "":
	case "draft", "final":
		f.Status = &status
	default:
		return LaporanFilter{}, httpx.BadRequest("Query status harus draft atau final", nil)
	}

	dari, err := tanggalQuery("tanggal_dari", p.TanggalDari)
	if err != nil {
		return LaporanFilter{}, err
	}
	sampai, err := tanggalQuery("tanggal_sampai", p.TanggalSampai)
	if err != nil {
		return LaporanFilter{}, err
	}
	if dari != nil && sampai != nil && dari.After(*sampai) {
		return LaporanFilter{}, httpx.BadRequest("Query tanggal_dari tidak boleh setelah tanggal_sampai", nil)
	}
	f.TanggalDari = dari
	f.TanggalSampai = sampai

	switch strings.TrimSpace(p.Urutan) {
	case "", "desc":
	case "asc":
		f.UrutanAsc = true
	default:
		return LaporanFilter{}, httpx.BadRequest("Query urutan harus asc atau desc", nil)
	}

	return f, nil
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

func validasiNarasi(raw string) (string, error) {
	narasi := strings.TrimSpace(raw)
	if narasi == "" {
		return "", httpx.BadRequest("Narasi wajib diisi", nil)
	}
	if utf8.RuneCountInString(narasi) > maksPanjangNarasi {
		return "", httpx.BadRequest(fmt.Sprintf("Narasi maksimal %d karakter", maksPanjangNarasi), nil)
	}
	return narasi, nil
}

func validasiPilihan(body NarasiRequest) (LaporanBaru, error) {
	raw := strings.TrimSpace(body.SiswaID)
	if raw == "" {
		return LaporanBaru{}, httpx.BadRequest("Siswa wajib dipilih", nil)
	}
	siswaID, err := uuid.Parse(raw)
	if err != nil {
		return LaporanBaru{}, httpx.BadRequest("Id siswa tidak valid", err)
	}

	mulai, err := tanggalWajib("Periode mulai", body.PeriodeMulai)
	if err != nil {
		return LaporanBaru{}, err
	}
	selesai, err := tanggalWajib("Periode selesai", body.PeriodeSelesai)
	if err != nil {
		return LaporanBaru{}, err
	}
	if mulai.After(selesai) {
		return LaporanBaru{}, httpx.BadRequest("Periode mulai tidak boleh setelah periode selesai", nil)
	}

	ids, err := validasiPertemuanSiswaIDs(body.PertemuanSiswaIDs)
	if err != nil {
		return LaporanBaru{}, err
	}

	return LaporanBaru{
		SiswaID:           siswaID,
		PeriodeMulai:      mulai,
		PeriodeSelesai:    selesai,
		PertemuanSiswaIDs: ids,
	}, nil
}

func tanggalWajib(nama, raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, httpx.BadRequest(nama+" wajib diisi", nil)
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, httpx.BadRequest(nama+" harus berformat YYYY-MM-DD", err)
	}
	return t, nil
}

func validasiPertemuanSiswaIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return nil, httpx.BadRequest("Pertemuan wajib dipilih", nil)
	}
	if len(raw) > maksPertemuanLaporan {
		return nil, httpx.BadRequest(fmt.Sprintf("Maksimal %d pertemuan per laporan", maksPertemuanLaporan), nil)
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

func petakanErrorItem(err error) error {
	var tidakAda *PertemuanSiswaTidakDitemukan
	var bukanMilik *BukanMilikSiswa
	var belumSelesai *PertemuanBelumSelesai
	var tidakHadir *SiswaTidakHadir
	var luarPeriode *PertemuanDiLuarPeriode
	var belumDinilai *PertemuanBelumDinilai
	var sudahDilaporkan *PertemuanSudahDilaporkan
	var mapelBerbeda *MapelBerbeda
	switch {
	case errors.Is(err, ErrSiswaTidakDitemukan):
		return httpx.BadRequest("Siswa tidak ditemukan", err)
	case errors.As(err, &tidakAda):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan siswa dengan id %s tidak ditemukan", tidakAda.ID), err)
	case errors.As(err, &bukanMilik):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan siswa dengan id %s bukan milik siswa %s", bukanMilik.ID, bukanMilik.NamaSiswa), err)
	case errors.As(err, &belumSelesai):
		if belumSelesai.Batal {
			return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s sudah dibatalkan", belumSelesai.NamaMapel, belumSelesai.Tanggal), err)
		}
		return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s belum selesai", belumSelesai.NamaMapel, belumSelesai.Tanggal), err)
	case errors.As(err, &tidakHadir):
		return httpx.BadRequest(fmt.Sprintf("Siswa %s tidak hadir di pertemuan %s tanggal %s", tidakHadir.NamaSiswa, tidakHadir.NamaMapel, tidakHadir.Tanggal), err)
	case errors.As(err, &luarPeriode):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s di luar periode laporan", luarPeriode.NamaMapel, luarPeriode.Tanggal), err)
	case errors.As(err, &belumDinilai):
		return httpx.BadRequest(fmt.Sprintf("Pertemuan %s tanggal %s belum punya penilaian", belumDinilai.NamaMapel, belumDinilai.Tanggal), err)
	case errors.As(err, &sudahDilaporkan):
		return httpx.Conflict(fmt.Sprintf("Pertemuan %s tanggal %s sudah masuk laporan lain", sudahDilaporkan.NamaMapel, sudahDilaporkan.Tanggal), err)
	case errors.As(err, &mapelBerbeda):
		return httpx.BadRequest(fmt.Sprintf("Semua pertemuan dalam satu laporan harus mapel yang sama (%s dan %s)", mapelBerbeda.MapelA, mapelBerbeda.MapelB), err)
	}
	return err
}

func petakanErrorAI(err error) error {
	switch {
	case errors.Is(err, ai.ErrSibuk), errors.Is(err, context.DeadlineExceeded):
		return httpx.ServiceUnavailable("Layanan AI sedang sibuk, coba lagi beberapa saat lagi", err)
	case errors.Is(err, ai.ErrDitolak):
		return httpx.ServiceUnavailable("AI tidak bisa membuat narasi untuk data ini", err)
	case errors.Is(err, ai.ErrJawabanKosong):
		return httpx.ServiceUnavailable("AI tidak mengembalikan narasi, coba lagi", err)
	case errors.Is(err, ai.ErrTerpotong):
		return httpx.BadRequest("Narasi terlalu panjang, kurangi jumlah pertemuan yang dipilih", err)
	}
	return httpx.ServiceUnavailable("Layanan AI tidak bisa dipakai saat ini", err)
}

func susunIsiNarasi(b BahanLaporan, n LaporanBaru) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s\n\n", keteranganPenanda)
	fmt.Fprintf(&sb, "Siswa: %s\n", b.NamaSiswa)
	fmt.Fprintf(&sb, "Mapel: %s\n", b.NamaMapel)
	fmt.Fprintf(&sb, "Periode: %s sampai %s\n", n.PeriodeMulai.Format("2006-01-02"), n.PeriodeSelesai.Format("2006-01-02"))
	fmt.Fprintf(&sb, "Jumlah pertemuan: %d\n", len(b.Pertemuan))

	for i, p := range b.Pertemuan {
		fmt.Fprintf(&sb, "\nPertemuan %d (%s)\n", i+1, p.Tanggal)
		for _, pn := range p.Penilaian {
			fmt.Fprintf(&sb, "Tutor: %s\n", pn.NamaTutor)
			if pn.Catatan != nil {
				if c := strings.TrimSpace(*pn.Catatan); c != "" {
					fmt.Fprintf(&sb, "Catatan tutor: %s\n", c)
				}
			}
			for _, m := range pn.Materi {
				fmt.Fprintf(&sb, "Materi: %s\n", m.Topik)
				for _, k := range m.Komponen {
					fmt.Fprintf(&sb, "- Komponen: %s | Capaian: %s | Nilai: %s\n", k.Komponen, teksAtauStrip(k.Capaian), nilaiAtauStrip(k.Nilai))
				}
			}
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

func teksAtauStrip(s *string) string {
	if s == nil {
		return "-"
	}
	if t := strings.TrimSpace(*s); t != "" {
		return t
	}
	return "-"
}

func nilaiAtauStrip(n *int16) string {
	if n == nil {
		return "-"
	}
	return strconv.Itoa(int(*n))
}
