package honor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/database/sqlc"
)

const (
	jenisNomorHonor = "HNR"
	ttlURLBukti     = time.Hour
	batasHapusBukti = 5 * time.Second
)

type Repository struct {
	db   *pgxpool.Pool
	q    *sqlc.Queries
	foto PenyimpananFoto
}

func NewRepository(db *pgxpool.Pool, q *sqlc.Queries, foto PenyimpananFoto) *Repository {
	return &Repository{
		db:   db,
		q:    q,
		foto: foto,
	}
}

func (r *Repository) ListCalonHonor(ctx context.Context, f CalonFilter) ([]CalonHonorTutor, int64, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, fmt.Errorf("mulai transaksi calon honor: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	tutor, err := q.ListTutorCalonHonor(ctx, sqlc.ListTutorCalonHonorParams{
		Search: f.Search,
		Lim:    f.Paging.Limit(),
		Off:    f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil tutor calon honor: %w", err)
	}

	total, err := q.CountTutorCalonHonor(ctx, f.Search)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung tutor calon honor: %w", err)
	}

	if len(tutor) == 0 {
		return []CalonHonorTutor{}, total, nil
	}

	ids := make([]uuid.UUID, len(tutor))
	for i, t := range tutor {
		ids[i] = t.ID
	}

	item, err := q.ListCalonHonorByTutor(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pertemuan calon honor: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit calon honor: %w", err)
	}
	return kelompokkanCalon(tutor, item), total, nil
}

func kelompokkanCalon(tutor []sqlc.ListTutorCalonHonorRow, item []sqlc.ListCalonHonorByTutorRow) []CalonHonorTutor {
	perTutor := make(map[uuid.UUID][]CalonPertemuan, len(tutor))
	for _, it := range item {
		mulai := int(it.JamMulai.Microseconds / 60_000_000)
		perTutor[it.TutorID] = append(perTutor[it.TutorID], CalonPertemuan{
			PertemuanTutorID: it.ID,
			PertemuanID:      it.PertemuanID,
			MapelID:          it.MapelID,
			NamaMapel:        it.NamaMapel,
			Tanggal:          it.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(it.DurasiMenit)),
			Honor:            it.Honor,
			HonorTambahan:    it.HonorTambahan,
			Jumlah:           it.Jumlah,
		})
	}

	list := make([]CalonHonorTutor, 0, len(tutor))
	for _, t := range tutor {
		pertemuan := perTutor[t.ID]
		if pertemuan == nil {
			pertemuan = []CalonPertemuan{}
		}
		list = append(list, CalonHonorTutor{
			TutorID:         t.ID,
			NamaTutor:       t.Nama,
			JumlahPertemuan: t.JumlahPertemuan,
			Subtotal:        t.Subtotal,
			Pertemuan:       pertemuan,
		})
	}
	return list
}

func (r *Repository) CreateHonor(ctx context.Context, n HonorBaru) (DetailHonor, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailHonor{}, fmt.Errorf("mulai transaksi buat honor: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	namaTutor, err := q.GetTutorUntukHonor(ctx, n.TutorID)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailHonor{}, ErrTutorTidakDitemukan
	}
	if err != nil {
		return DetailHonor{}, fmt.Errorf("ambil tutor honor: %w", err)
	}

	jumlah, subtotal, err := siapkanItem(ctx, q, n.TutorID, namaTutor, n.PertemuanTutorIDs)
	if err != nil {
		return DetailHonor{}, err
	}
	if subtotal.Add(n.Penyesuaian).IsNegative() {
		return DetailHonor{}, &TotalHonorMinus{Subtotal: subtotal, Penyesuaian: n.Penyesuaian}
	}

	urut, err := q.AmbilNomorUrut(ctx, jenisNomorHonor)
	if err != nil {
		return DetailHonor{}, fmt.Errorf("ambil nomor honor: %w", err)
	}

	id := uuid.New()
	if err := q.CreateHonor(ctx, sqlc.CreateHonorParams{
		ID:          id,
		Nomor:       nomorHonor(urut.Tanggal.Time, urut.Terakhir),
		Tanggal:     urut.Tanggal,
		TutorID:     n.TutorID,
		Subtotal:    subtotal,
		Penyesuaian: n.Penyesuaian,
		Catatan:     n.Catatan,
		CreatedBy:   n.CreatedBy,
	}); err != nil {
		return DetailHonor{}, fmt.Errorf("simpan honor: %w", err)
	}

	if err := simpanItem(ctx, q, id, n.PertemuanTutorIDs, jumlah); err != nil {
		return DetailHonor{}, err
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailHonor{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailHonor{}, fmt.Errorf("commit buat honor: %w", err)
	}
	return detail, nil
}

func (r *Repository) UbahStatusHonor(ctx context.Context, id uuid.UUID) (DetailHonor, error) {
	return r.dalamKunciHonor(ctx, id, "ubah status honor", func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error {
		if h.Status == sqlc.StatusDokumenEnumFinal {
			return ErrHonorSudahFinal
		}
		if err := q.UbahStatusHonor(ctx, sqlc.UbahStatusHonorParams{Status: sqlc.StatusDokumenEnumFinal, ID: id}); err != nil {
			return fmt.Errorf("ubah status honor: %w", err)
		}
		return nil
	})
}

func (r *Repository) UbahHonor(ctx context.Context, u UbahHonor) (DetailHonor, error) {
	return r.dalamKunciHonor(ctx, u.ID, "ubah honor", func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error {
		if u.SetPenyesuaian {
			if h.Status == sqlc.StatusDokumenEnumFinal {
				return ErrHonorSudahFinal
			}
			if h.Subtotal.Add(u.Penyesuaian).IsNegative() {
				return &TotalHonorMinus{Subtotal: h.Subtotal, Penyesuaian: u.Penyesuaian}
			}
		}
		if err := q.UbahHonor(ctx, sqlc.UbahHonorParams{
			SetPenyesuaian: u.SetPenyesuaian,
			Penyesuaian:    u.Penyesuaian,
			SetCatatan:     u.SetCatatan,
			Catatan:        u.Catatan,
			ID:             u.ID,
		}); err != nil {
			return fmt.Errorf("ubah honor: %w", err)
		}
		return nil
	})
}

func (r *Repository) TambahItemHonor(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (DetailHonor, error) {
	return r.dalamKunciHonor(ctx, id, "tambah item honor", func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error {
		if h.Status == sqlc.StatusDokumenEnumFinal {
			return ErrHonorSudahFinal
		}
		jumlah, _, err := siapkanItem(ctx, q, h.TutorID, h.NamaTutor, ids)
		if err != nil {
			return err
		}
		if err := simpanItem(ctx, q, id, ids, jumlah); err != nil {
			return err
		}
		return perbaruiSubtotal(ctx, q, id, h.Penyesuaian)
	})
}

func (r *Repository) HapusItemHonor(ctx context.Context, id, itemID uuid.UUID) (DetailHonor, error) {
	return r.dalamKunciHonor(ctx, id, "hapus item honor", func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error {
		if h.Status == sqlc.StatusDokumenEnumFinal {
			return ErrHonorSudahFinal
		}
		n, err := q.HapusItemHonor(ctx, sqlc.HapusItemHonorParams{ID: itemID, HonorID: id})
		if err != nil {
			return fmt.Errorf("hapus item honor: %w", err)
		}
		if n == 0 {
			return ErrItemHonorTidakDitemukan
		}
		return perbaruiSubtotal(ctx, q, id, h.Penyesuaian)
	})
}

func (r *Repository) HapusHonor(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus honor: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	h, err := kunciHonor(ctx, q, id)
	if err != nil {
		return err
	}
	if h.Status == sqlc.StatusDokumenEnumFinal {
		return ErrHonorSudahFinal
	}

	if err := q.HapusHonor(ctx, id); err != nil {
		return fmt.Errorf("hapus honor: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit hapus honor: %w", err)
	}
	return nil
}

func (r *Repository) CatatPembayaran(ctx context.Context, p PembayaranBaru) (PembayaranTercatat, error) {
	if p.Bukti == nil {
		return r.simpanPembayaran(ctx, p, nil)
	}

	if err := r.foto.Upload(ctx, p.Bukti.Key, p.Bukti.Isi, p.Bukti.Ukuran, p.Bukti.ContentType); err != nil {
		r.hapusBukti(ctx, p.Bukti.Key)
		return PembayaranTercatat{}, fmt.Errorf("upload bukti pembayaran honor: %w", err)
	}

	tercatat, err := r.simpanPembayaran(ctx, p, &p.Bukti.Key)
	if err != nil {
		r.hapusBukti(ctx, p.Bukti.Key)
		return PembayaranTercatat{}, err
	}
	return tercatat, nil
}

func (r *Repository) hapusBukti(ctx context.Context, key string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batasHapusBukti)
	defer cancel()

	if err := r.foto.Hapus(ctx, key); err != nil {
		slog.ErrorContext(ctx, "hapus bukti pembayaran honor gagal", slog.String("key", key), slog.Any("error", err))
	}
}

func (r *Repository) urlBukti(ctx context.Context, key *string) (*string, error) {
	if key == nil {
		return nil, nil
	}
	url, err := r.foto.URLSementara(ctx, *key, ttlURLBukti)
	if err != nil {
		return nil, fmt.Errorf("buat url bukti pembayaran honor: %w", err)
	}
	return &url, nil
}

func (r *Repository) simpanPembayaran(ctx context.Context, p PembayaranBaru, buktiPath *string) (PembayaranTercatat, error) {
	tercatat := PembayaranTercatat{Jumlah: p.Jumlah}
	detail, err := r.dalamKunciHonor(ctx, p.HonorID, "catat pembayaran honor", func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error {
		hitung, err := q.HitungTerbayarHonor(ctx, p.HonorID)
		if err != nil {
			return fmt.Errorf("hitung pembayaran honor: %w", err)
		}

		tanggal, err := cekPembayaran(h, hitung.Terbayar, hitung.HariIni.Time, p.TanggalBayar, p.Jumlah)
		if err != nil {
			return err
		}

		if err := q.CreatePembayaranHonor(ctx, sqlc.CreatePembayaranHonorParams{
			ID:           uuid.New(),
			HonorID:      p.HonorID,
			TanggalBayar: pgtype.Date{Time: tanggal, Valid: true},
			Jumlah:       p.Jumlah,
			Catatan:      p.Catatan,
			BuktiPath:    buktiPath,
			CreatedBy:    p.CreatedBy,
		}); err != nil {
			return fmt.Errorf("simpan pembayaran honor: %w", err)
		}

		tercatat.TanggalBayar = tanggal
		tercatat.Tutor = PenerimaEmail{
			ID:       h.TutorID,
			Nickname: h.Nickname,
			Email:    h.Email,
			Role:     string(h.Role),
			Aktif:    h.IsActive,
		}
		return nil
	})
	if err != nil {
		return PembayaranTercatat{}, err
	}

	tercatat.Detail = detail
	return tercatat, nil
}

func cekPembayaran(h sqlc.LockHonorUntukUbahRow, terbayar decimal.Decimal, hariIni time.Time, tanggal *time.Time, jumlah decimal.Decimal) (time.Time, error) {
	if h.Status != sqlc.StatusDokumenEnumFinal {
		return time.Time{}, ErrHonorMasihDraft
	}

	sisa := h.Subtotal.Add(h.Penyesuaian).Sub(terbayar)
	if !sisa.IsPositive() {
		return time.Time{}, ErrHonorSudahLunas
	}
	if jumlah.GreaterThan(sisa) {
		return time.Time{}, &PembayaranMelebihiSisa{Jumlah: jumlah, Sisa: sisa}
	}

	bayar := hariIni
	if tanggal != nil {
		bayar = *tanggal
	}
	if bayar.After(hariIni) {
		return time.Time{}, ErrTanggalBayarMasaDepan
	}
	if bayar.Before(h.Tanggal.Time) {
		return time.Time{}, &TanggalBayarSebelumHonor{Tanggal: h.Tanggal.Time.Format("2006-01-02")}
	}
	return bayar, nil
}

func (r *Repository) dalamKunciHonor(ctx context.Context, id uuid.UUID, nama string, ubah func(q *sqlc.Queries, h sqlc.LockHonorUntukUbahRow) error) (DetailHonor, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailHonor{}, fmt.Errorf("mulai transaksi %s: %w", nama, err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	h, err := kunciHonor(ctx, q, id)
	if err != nil {
		return DetailHonor{}, err
	}

	if err := ubah(q, h); err != nil {
		return DetailHonor{}, err
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailHonor{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailHonor{}, fmt.Errorf("commit %s: %w", nama, err)
	}
	return detail, nil
}

func kunciHonor(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.LockHonorUntukUbahRow, error) {
	h, err := q.LockHonorUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return h, ErrHonorTidakDitemukan
	}
	if err != nil {
		return h, fmt.Errorf("kunci honor: %w", err)
	}
	return h, nil
}

func perbaruiSubtotal(ctx context.Context, q *sqlc.Queries, id uuid.UUID, penyesuaian decimal.Decimal) error {
	h, err := q.HitungItemHonor(ctx, id)
	if err != nil {
		return fmt.Errorf("hitung item honor: %w", err)
	}
	if h.JumlahItem == 0 {
		return ErrItemHonorTerakhir
	}
	if h.Subtotal.Add(penyesuaian).IsNegative() {
		return &TotalHonorMinus{Subtotal: h.Subtotal, Penyesuaian: penyesuaian}
	}
	if err := q.UbahSubtotalHonor(ctx, sqlc.UbahSubtotalHonorParams{Subtotal: h.Subtotal, ID: id}); err != nil {
		return fmt.Errorf("ubah subtotal honor: %w", err)
	}
	return nil
}

func siapkanItem(ctx context.Context, q *sqlc.Queries, tutorID uuid.UUID, namaTutor string, ids []uuid.UUID) ([]decimal.Decimal, decimal.Decimal, error) {
	if err := q.LockPertemuanUntukHonor(ctx, ids); err != nil {
		return nil, decimal.Zero, fmt.Errorf("kunci pertemuan honor: %w", err)
	}

	rows, err := q.GetPertemuanTutorUntukHonor(ctx, ids)
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("ambil pertemuan tutor honor: %w", err)
	}

	return cekItemHonor(tutorID, namaTutor, ids, rows)
}

func cekItemHonor(tutorID uuid.UUID, namaTutor string, ids []uuid.UUID, rows []sqlc.GetPertemuanTutorUntukHonorRow) ([]decimal.Decimal, decimal.Decimal, error) {
	perID := make(map[uuid.UUID]sqlc.GetPertemuanTutorUntukHonorRow, len(rows))
	for _, row := range rows {
		perID[row.ID] = row
	}

	jumlah := make([]decimal.Decimal, 0, len(ids))
	subtotal := decimal.Zero
	for _, id := range ids {
		row, ok := perID[id]
		if !ok {
			return nil, decimal.Zero, &PertemuanTutorTidakDitemukan{ID: id}
		}
		tanggal := row.Tanggal.Time.Format("2006-01-02")
		switch {
		case row.TutorID != tutorID:
			return nil, decimal.Zero, &BukanMilikTutor{ID: id, NamaTutor: namaTutor}
		case row.Status != sqlc.StatusPertemuanEnumSelesai:
			return nil, decimal.Zero, &PertemuanBelumSelesai{NamaMapel: row.NamaMapel, Tanggal: tanggal, Batal: row.Status == sqlc.StatusPertemuanEnumBatal}
		case row.SudahDiproses:
			return nil, decimal.Zero, &PertemuanSudahDiproses{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		case row.HonorKosong:
			return nil, decimal.Zero, &HonorBelumDiisi{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		}
		jumlah = append(jumlah, row.Jumlah)
		subtotal = subtotal.Add(row.Jumlah)
	}
	return jumlah, subtotal, nil
}

func simpanItem(ctx context.Context, q *sqlc.Queries, honorID uuid.UUID, ids []uuid.UUID, jumlah []decimal.Decimal) error {
	itemIDs := make([]uuid.UUID, len(ids))
	for i := range itemIDs {
		itemIDs[i] = uuid.New()
	}
	err := q.CreateHonorItem(ctx, sqlc.CreateHonorItemParams{
		Ids:               itemIDs,
		HonorID:           honorID,
		PertemuanTutorIds: ids,
		Jumlah:            jumlah,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "honor_item_pertemuan_tutor_id_key" {
		return ErrSudahDiprosesBersamaan
	}
	if err != nil {
		return fmt.Errorf("simpan item honor: %w", err)
	}
	return nil
}

func nomorHonor(tanggal time.Time, urut int32) string {
	return fmt.Sprintf("%s/%s/%03d", jenisNomorHonor, tanggal.Format("20060102"), urut)
}

func (r *Repository) GetDetailHonor(ctx context.Context, id uuid.UUID) (DetailHonor, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return DetailHonor{}, fmt.Errorf("mulai transaksi detail honor: %w", err)
	}
	defer tx.Rollback(ctx)

	detail, err := r.bacaDetail(ctx, r.q.WithTx(tx), id)
	if err != nil {
		return DetailHonor{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailHonor{}, fmt.Errorf("commit detail honor: %w", err)
	}
	return detail, nil
}

func (r *Repository) bacaDetail(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (DetailHonor, error) {
	h, err := q.GetHonor(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailHonor{}, ErrHonorTidakDitemukan
	}
	if err != nil {
		return DetailHonor{}, fmt.Errorf("ambil honor: %w", err)
	}

	rows, err := q.ListHonorItem(ctx, id)
	if err != nil {
		return DetailHonor{}, fmt.Errorf("ambil item honor: %w", err)
	}

	item := make([]ItemHonor, 0, len(rows))
	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		item = append(item, ItemHonor{
			HonorItemID:      row.ID,
			PertemuanTutorID: row.PertemuanTutorID,
			PertemuanID:      row.PertemuanID,
			MapelID:          row.MapelID,
			NamaMapel:        row.NamaMapel,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(row.DurasiMenit)),
			Honor:            row.Honor,
			HonorTambahan:    row.HonorTambahan,
			Jumlah:           row.Jumlah,
		})
	}

	bayarRows, err := q.ListPembayaranHonor(ctx, id)
	if err != nil {
		return DetailHonor{}, fmt.Errorf("ambil pembayaran honor: %w", err)
	}

	pembayaran := make([]PembayaranHonor, 0, len(bayarRows))
	for _, row := range bayarRows {
		bukti, err := r.urlBukti(ctx, row.BuktiPath)
		if err != nil {
			return DetailHonor{}, err
		}
		pembayaran = append(pembayaran, PembayaranHonor{
			PembayaranID: row.ID,
			TanggalBayar: row.TanggalBayar.Time.Format("2006-01-02"),
			Jumlah:       row.Jumlah,
			Catatan:      row.Catatan,
			BuktiURL:     bukti,
			DicatatOleh:  pembuatDari(row.CreatedBy, row.NamaPencatat),
			CreatedAt:    row.CreatedAt.Time,
		})
	}

	return DetailHonor{
		HonorID: h.ID,
		Nomor:   h.Nomor,
		Tanggal: h.Tanggal.Time.Format("2006-01-02"),
		Status:  string(h.Status),
		Tutor: TutorDetailHonor{
			TutorID:    h.TutorID,
			NamaTutor:  h.NamaTutor,
			NoHP:       h.NoHp,
			NamaBank:   h.NamaBank,
			NoRekening: h.NoRekening,
		},
		Subtotal:         h.Subtotal,
		Penyesuaian:      h.Penyesuaian,
		Total:            h.Total,
		Terbayar:         h.Terbayar,
		Sisa:             h.Sisa,
		StatusPembayaran: h.StatusPembayaran,
		Catatan:          h.Catatan,
		DibuatOleh:       pembuatDari(h.CreatedBy, h.NamaPembuat),
		CreatedAt:        h.CreatedAt.Time,
		UpdatedAt:        h.UpdatedAt.Time,
		Item:             item,
		Pembayaran:       pembayaran,
	}, nil
}

func pembuatDari(id *uuid.UUID, nama *string) *Pembuat {
	if id == nil || nama == nil {
		return nil
	}
	return &Pembuat{UserID: *id, Nama: *nama}
}

func (r *Repository) CekTutor(ctx context.Context, id uuid.UUID) error {
	_, err := r.q.GetTutorUntukHonor(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTutorTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek tutor honor: %w", err)
	}
	return nil
}

func (r *Repository) GetListHonor(ctx context.Context, f HonorFilter) ([]HonorListItem, int64, error) {
	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	rows, err := r.q.ListHonor(ctx, sqlc.ListHonorParams{
		TanggalDari:      dari,
		TanggalSampai:    sampai,
		Status:           f.Status,
		StatusPembayaran: f.StatusPembayaran,
		TutorID:          f.TutorID,
		Search:           f.Search,
		UrutanAsc:        f.UrutanAsc,
		Lim:              f.Paging.Limit(),
		Off:              f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar honor: %w", err)
	}

	total, err := r.q.CountHonor(ctx, sqlc.CountHonorParams{
		TanggalDari:      dari,
		TanggalSampai:    sampai,
		Status:           f.Status,
		StatusPembayaran: f.StatusPembayaran,
		TutorID:          f.TutorID,
		Search:           f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung honor: %w", err)
	}

	list := make([]HonorListItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, HonorListItem{
			HonorID:          row.ID,
			Nomor:            row.Nomor,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			Status:           string(row.Status),
			Tutor:            TutorHonor{TutorID: row.TutorID, NamaTutor: row.Nama},
			Subtotal:         row.Subtotal,
			Penyesuaian:      row.Penyesuaian,
			Total:            row.Total,
			Terbayar:         row.Terbayar,
			Sisa:             row.Sisa,
			StatusPembayaran: row.StatusPembayaran,
			JumlahItem:       row.JumlahItem,
			CreatedAt:        row.CreatedAt.Time,
		})
	}
	return list, total, nil
}

func tanggalOpsional(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}
