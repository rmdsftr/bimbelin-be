package tagihan

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/database/sqlc"
)

const jenisNomorTagihan = "INV"

type Repository struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func NewRepository(db *pgxpool.Pool, q *sqlc.Queries) *Repository {
	return &Repository{
		db: db,
		q:  q,
	}
}

func (r *Repository) ListCalonTagihan(ctx context.Context, f CalonFilter) ([]CalonTagihanSiswa, int64, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, fmt.Errorf("mulai transaksi calon tagihan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	siswa, err := q.ListSiswaCalonTagihan(ctx, sqlc.ListSiswaCalonTagihanParams{
		Search: f.Search,
		Lim:    f.Paging.Limit(),
		Off:    f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil siswa calon tagihan: %w", err)
	}

	total, err := q.CountSiswaCalonTagihan(ctx, f.Search)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung siswa calon tagihan: %w", err)
	}

	if len(siswa) == 0 {
		return []CalonTagihanSiswa{}, total, nil
	}

	ids := make([]uuid.UUID, len(siswa))
	for i, s := range siswa {
		ids[i] = s.ID
	}

	item, err := q.ListCalonTagihanBySiswa(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pertemuan calon tagihan: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit calon tagihan: %w", err)
	}
	return kelompokkanCalon(siswa, item), total, nil
}

func kelompokkanCalon(siswa []sqlc.ListSiswaCalonTagihanRow, item []sqlc.ListCalonTagihanBySiswaRow) []CalonTagihanSiswa {
	perSiswa := make(map[uuid.UUID][]CalonPertemuan, len(siswa))
	for _, it := range item {
		mulai := int(it.JamMulai.Microseconds / 60_000_000)
		perSiswa[it.SiswaID] = append(perSiswa[it.SiswaID], CalonPertemuan{
			PertemuanSiswaID: it.ID,
			PertemuanID:      it.PertemuanID,
			MapelID:          it.MapelID,
			NamaMapel:        it.NamaMapel,
			Tanggal:          it.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(it.DurasiMenit)),
			Tarif:            it.Tarif,
			BiayaTambahan:    it.BiayaTambahan,
			Jumlah:           it.Jumlah,
		})
	}

	list := make([]CalonTagihanSiswa, 0, len(siswa))
	for _, s := range siswa {
		pertemuan := perSiswa[s.ID]
		if pertemuan == nil {
			pertemuan = []CalonPertemuan{}
		}
		list = append(list, CalonTagihanSiswa{
			SiswaID:         s.ID,
			NamaSiswa:       s.NamaSiswa,
			JumlahPertemuan: s.JumlahPertemuan,
			Subtotal:        s.Subtotal,
			Pertemuan:       pertemuan,
		})
	}
	return list
}

func (r *Repository) CreateTagihan(ctx context.Context, n TagihanBaru) (DetailTagihan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("mulai transaksi buat tagihan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	namaSiswa, err := q.GetSiswaUntukTagihan(ctx, n.SiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailTagihan{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("ambil siswa tagihan: %w", err)
	}

	jumlah, subtotal, err := siapkanItem(ctx, q, n.SiswaID, namaSiswa, n.PertemuanSiswaIDs)
	if err != nil {
		return DetailTagihan{}, err
	}
	if n.Diskon.GreaterThan(subtotal) {
		return DetailTagihan{}, &DiskonMelebihiSubtotal{Diskon: n.Diskon, Subtotal: subtotal}
	}

	urut, err := q.AmbilNomorUrut(ctx, jenisNomorTagihan)
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("ambil nomor tagihan: %w", err)
	}

	id := uuid.New()
	if err := q.CreateTagihan(ctx, sqlc.CreateTagihanParams{
		ID:        id,
		Nomor:     nomorTagihan(urut.Tanggal.Time, urut.Terakhir),
		Tanggal:   urut.Tanggal,
		SiswaID:   n.SiswaID,
		Subtotal:  subtotal,
		Diskon:    n.Diskon,
		Catatan:   n.Catatan,
		CreatedBy: n.CreatedBy,
	}); err != nil {
		return DetailTagihan{}, fmt.Errorf("simpan tagihan: %w", err)
	}

	if err := simpanItem(ctx, q, id, n.PertemuanSiswaIDs, jumlah); err != nil {
		return DetailTagihan{}, err
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailTagihan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailTagihan{}, fmt.Errorf("commit buat tagihan: %w", err)
	}
	return detail, nil
}

func (r *Repository) UbahStatusTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error) {
	return r.dalamKunciTagihan(ctx, id, "ubah status tagihan", func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error {
		if t.Status == sqlc.StatusDokumenEnumFinal {
			return ErrTagihanSudahFinal
		}
		if err := q.UbahStatusTagihan(ctx, sqlc.UbahStatusTagihanParams{Status: sqlc.StatusDokumenEnumFinal, ID: id}); err != nil {
			return fmt.Errorf("ubah status tagihan: %w", err)
		}
		return nil
	})
}

func (r *Repository) UbahTagihan(ctx context.Context, u UbahTagihan) (DetailTagihan, error) {
	return r.dalamKunciTagihan(ctx, u.ID, "ubah tagihan", func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error {
		if u.SetDiskon {
			if t.Status == sqlc.StatusDokumenEnumFinal {
				return ErrTagihanSudahFinal
			}
			if u.Diskon.GreaterThan(t.Subtotal) {
				return &DiskonMelebihiSubtotal{Diskon: u.Diskon, Subtotal: t.Subtotal}
			}
		}
		if err := q.UbahTagihan(ctx, sqlc.UbahTagihanParams{
			SetDiskon:  u.SetDiskon,
			Diskon:     u.Diskon,
			SetCatatan: u.SetCatatan,
			Catatan:    u.Catatan,
			ID:         u.ID,
		}); err != nil {
			return fmt.Errorf("ubah tagihan: %w", err)
		}
		return nil
	})
}

func (r *Repository) TambahItemTagihan(ctx context.Context, id uuid.UUID, ids []uuid.UUID) (DetailTagihan, error) {
	return r.dalamKunciTagihan(ctx, id, "tambah item tagihan", func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error {
		if t.Status == sqlc.StatusDokumenEnumFinal {
			return ErrTagihanSudahFinal
		}
		jumlah, _, err := siapkanItem(ctx, q, t.SiswaID, t.NamaSiswa, ids)
		if err != nil {
			return err
		}
		if err := simpanItem(ctx, q, id, ids, jumlah); err != nil {
			return err
		}
		return perbaruiSubtotal(ctx, q, id, t.Diskon)
	})
}

func (r *Repository) HapusItemTagihan(ctx context.Context, id, itemID uuid.UUID) (DetailTagihan, error) {
	return r.dalamKunciTagihan(ctx, id, "hapus item tagihan", func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error {
		if t.Status == sqlc.StatusDokumenEnumFinal {
			return ErrTagihanSudahFinal
		}
		n, err := q.HapusItemTagihan(ctx, sqlc.HapusItemTagihanParams{ID: itemID, TagihanID: id})
		if err != nil {
			return fmt.Errorf("hapus item tagihan: %w", err)
		}
		if n == 0 {
			return ErrItemTagihanTidakDitemukan
		}
		return perbaruiSubtotal(ctx, q, id, t.Diskon)
	})
}

func (r *Repository) HapusTagihan(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus tagihan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	t, err := kunciTagihan(ctx, q, id)
	if err != nil {
		return err
	}
	if t.Status == sqlc.StatusDokumenEnumFinal {
		return ErrTagihanSudahFinal
	}

	if err := q.HapusTagihan(ctx, id); err != nil {
		return fmt.Errorf("hapus tagihan: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit hapus tagihan: %w", err)
	}
	return nil
}

func (r *Repository) CatatPembayaran(ctx context.Context, p PembayaranBaru) (DetailTagihan, error) {
	return r.dalamKunciTagihan(ctx, p.TagihanID, "catat pembayaran", func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error {
		h, err := q.HitungTerbayarTagihan(ctx, p.TagihanID)
		if err != nil {
			return fmt.Errorf("hitung pembayaran tagihan: %w", err)
		}

		tanggal, err := cekPembayaran(t, h.Terbayar, h.HariIni.Time, p.TanggalBayar, p.Jumlah)
		if err != nil {
			return err
		}

		if err := q.CreatePembayaranTagihan(ctx, sqlc.CreatePembayaranTagihanParams{
			ID:           uuid.New(),
			TagihanID:    p.TagihanID,
			TanggalBayar: pgtype.Date{Time: tanggal, Valid: true},
			Jumlah:       p.Jumlah,
			Catatan:      p.Catatan,
			CreatedBy:    p.CreatedBy,
		}); err != nil {
			return fmt.Errorf("simpan pembayaran tagihan: %w", err)
		}
		return nil
	})
}

func cekPembayaran(t sqlc.LockTagihanUntukUbahRow, terbayar decimal.Decimal, hariIni time.Time, tanggal *time.Time, jumlah decimal.Decimal) (time.Time, error) {
	if t.Status != sqlc.StatusDokumenEnumFinal {
		return time.Time{}, ErrTagihanMasihDraft
	}

	sisa := t.Subtotal.Sub(t.Diskon).Sub(terbayar)
	if !sisa.IsPositive() {
		return time.Time{}, ErrTagihanSudahLunas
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
	if bayar.Before(t.Tanggal.Time) {
		return time.Time{}, &TanggalBayarSebelumTagihan{Tanggal: t.Tanggal.Time.Format("2006-01-02")}
	}
	return bayar, nil
}

func (r *Repository) dalamKunciTagihan(ctx context.Context, id uuid.UUID, nama string, ubah func(q *sqlc.Queries, t sqlc.LockTagihanUntukUbahRow) error) (DetailTagihan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("mulai transaksi %s: %w", nama, err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	t, err := kunciTagihan(ctx, q, id)
	if err != nil {
		return DetailTagihan{}, err
	}

	if err := ubah(q, t); err != nil {
		return DetailTagihan{}, err
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailTagihan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailTagihan{}, fmt.Errorf("commit %s: %w", nama, err)
	}
	return detail, nil
}

func kunciTagihan(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.LockTagihanUntukUbahRow, error) {
	t, err := q.LockTagihanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrTagihanTidakDitemukan
	}
	if err != nil {
		return t, fmt.Errorf("kunci tagihan: %w", err)
	}
	return t, nil
}

func siapkanItem(ctx context.Context, q *sqlc.Queries, siswaID uuid.UUID, namaSiswa string, ids []uuid.UUID) ([]decimal.Decimal, decimal.Decimal, error) {
	if err := q.LockPertemuanUntukTagihan(ctx, ids); err != nil {
		return nil, decimal.Zero, fmt.Errorf("kunci pertemuan tagihan: %w", err)
	}

	rows, err := q.GetPertemuanSiswaUntukTagihan(ctx, ids)
	if err != nil {
		return nil, decimal.Zero, fmt.Errorf("ambil pertemuan siswa tagihan: %w", err)
	}

	return cekItemTagihan(siswaID, namaSiswa, ids, rows)
}

func simpanItem(ctx context.Context, q *sqlc.Queries, tagihanID uuid.UUID, ids []uuid.UUID, jumlah []decimal.Decimal) error {
	itemIDs := make([]uuid.UUID, len(ids))
	for i := range itemIDs {
		itemIDs[i] = uuid.New()
	}
	err := q.CreateTagihanItem(ctx, sqlc.CreateTagihanItemParams{
		Ids:               itemIDs,
		TagihanID:         tagihanID,
		PertemuanSiswaIds: ids,
		Jumlah:            jumlah,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "tagihan_item_pertemuan_siswa_id_key" {
		return ErrSudahDitagihBersamaan
	}
	if err != nil {
		return fmt.Errorf("simpan item tagihan: %w", err)
	}
	return nil
}

func perbaruiSubtotal(ctx context.Context, q *sqlc.Queries, id uuid.UUID, diskon decimal.Decimal) error {
	h, err := q.HitungItemTagihan(ctx, id)
	if err != nil {
		return fmt.Errorf("hitung item tagihan: %w", err)
	}
	if h.JumlahItem == 0 {
		return ErrItemTagihanTerakhir
	}
	if diskon.GreaterThan(h.Subtotal) {
		return &DiskonMelebihiSubtotal{Diskon: diskon, Subtotal: h.Subtotal}
	}
	if err := q.UbahSubtotalTagihan(ctx, sqlc.UbahSubtotalTagihanParams{Subtotal: h.Subtotal, ID: id}); err != nil {
		return fmt.Errorf("ubah subtotal tagihan: %w", err)
	}
	return nil
}

func cekItemTagihan(siswaID uuid.UUID, namaSiswa string, ids []uuid.UUID, rows []sqlc.GetPertemuanSiswaUntukTagihanRow) ([]decimal.Decimal, decimal.Decimal, error) {
	perID := make(map[uuid.UUID]sqlc.GetPertemuanSiswaUntukTagihanRow, len(rows))
	for _, row := range rows {
		perID[row.ID] = row
	}

	jumlah := make([]decimal.Decimal, 0, len(ids))
	subtotal := decimal.Zero
	for _, id := range ids {
		row, ok := perID[id]
		if !ok {
			return nil, decimal.Zero, &PertemuanSiswaTidakDitemukan{ID: id}
		}
		tanggal := row.Tanggal.Time.Format("2006-01-02")
		switch {
		case row.SiswaID != siswaID:
			return nil, decimal.Zero, &BukanMilikSiswa{ID: id, NamaSiswa: namaSiswa}
		case row.Status != sqlc.StatusPertemuanEnumSelesai:
			return nil, decimal.Zero, &PertemuanBelumSelesai{NamaMapel: row.NamaMapel, Tanggal: tanggal, Batal: row.Status == sqlc.StatusPertemuanEnumBatal}
		case !row.IsHadir:
			return nil, decimal.Zero, &SiswaTidakHadir{NamaSiswa: namaSiswa, NamaMapel: row.NamaMapel, Tanggal: tanggal}
		case row.SudahDitagih:
			return nil, decimal.Zero, &PertemuanSudahDitagih{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		}
		jumlah = append(jumlah, row.Jumlah)
		subtotal = subtotal.Add(row.Jumlah)
	}
	return jumlah, subtotal, nil
}

func nomorTagihan(tanggal time.Time, urut int32) string {
	return fmt.Sprintf("%s/%s/%03d", jenisNomorTagihan, tanggal.Format("20060102"), urut)
}

func (r *Repository) GetDetailTagihan(ctx context.Context, id uuid.UUID) (DetailTagihan, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("mulai transaksi detail tagihan: %w", err)
	}
	defer tx.Rollback(ctx)

	detail, err := r.bacaDetail(ctx, r.q.WithTx(tx), id)
	if err != nil {
		return DetailTagihan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailTagihan{}, fmt.Errorf("commit detail tagihan: %w", err)
	}
	return detail, nil
}

func (r *Repository) bacaDetail(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (DetailTagihan, error) {
	t, err := q.GetTagihan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailTagihan{}, ErrTagihanTidakDitemukan
	}
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("ambil tagihan: %w", err)
	}

	rows, err := q.ListTagihanItem(ctx, id)
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("ambil item tagihan: %w", err)
	}

	item := make([]ItemTagihan, 0, len(rows))
	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		item = append(item, ItemTagihan{
			TagihanItemID:    row.ID,
			PertemuanSiswaID: row.PertemuanSiswaID,
			PertemuanID:      row.PertemuanID,
			MapelID:          row.MapelID,
			NamaMapel:        row.NamaMapel,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(row.DurasiMenit)),
			Tarif:            row.Tarif,
			BiayaTambahan:    row.BiayaTambahan,
			Jumlah:           row.Jumlah,
		})
	}

	bayarRows, err := q.ListPembayaranTagihan(ctx, id)
	if err != nil {
		return DetailTagihan{}, fmt.Errorf("ambil pembayaran tagihan: %w", err)
	}

	pembayaran := make([]PembayaranTagihan, 0, len(bayarRows))
	for _, row := range bayarRows {
		pembayaran = append(pembayaran, PembayaranTagihan{
			PembayaranID: row.ID,
			TanggalBayar: row.TanggalBayar.Time.Format("2006-01-02"),
			Jumlah:       row.Jumlah,
			Catatan:      row.Catatan,
			DicatatOleh:  pembuatDari(row.CreatedBy, row.NamaPencatat),
			CreatedAt:    row.CreatedAt.Time,
		})
	}

	return DetailTagihan{
		TagihanID: t.ID,
		Nomor:     t.Nomor,
		Tanggal:   t.Tanggal.Time.Format("2006-01-02"),
		Status:    string(t.Status),
		Siswa: SiswaDetailTagihan{
			SiswaID:   t.SiswaID,
			NamaSiswa: t.NamaSiswa,
			NamaWali:  t.NamaWali,
			NoHPWali:  t.NoHpWali,
			EmailWali: t.EmailWali,
		},
		Subtotal:         t.Subtotal,
		Diskon:           t.Diskon,
		Total:            t.Total,
		Terbayar:         t.Terbayar,
		Sisa:             t.Sisa,
		StatusPembayaran: t.StatusPembayaran,
		Catatan:          t.Catatan,
		DibuatOleh:       pembuatDari(t.CreatedBy, t.NamaPembuat),
		CreatedAt:        t.CreatedAt.Time,
		UpdatedAt:        t.UpdatedAt.Time,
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

func (r *Repository) CekSiswa(ctx context.Context, id uuid.UUID) error {
	_, err := r.q.GetSiswaUntukTagihan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSiswaTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek siswa tagihan: %w", err)
	}
	return nil
}

func (r *Repository) GetListTagihan(ctx context.Context, f TagihanFilter) ([]TagihanListItem, int64, error) {
	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	rows, err := r.q.ListTagihan(ctx, sqlc.ListTagihanParams{
		TanggalDari:      dari,
		TanggalSampai:    sampai,
		Status:           f.Status,
		StatusPembayaran: f.StatusPembayaran,
		SiswaID:          f.SiswaID,
		Search:           f.Search,
		UrutanAsc:        f.UrutanAsc,
		Lim:              f.Paging.Limit(),
		Off:              f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar tagihan: %w", err)
	}

	total, err := r.q.CountTagihan(ctx, sqlc.CountTagihanParams{
		TanggalDari:      dari,
		TanggalSampai:    sampai,
		Status:           f.Status,
		StatusPembayaran: f.StatusPembayaran,
		SiswaID:          f.SiswaID,
		Search:           f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung tagihan: %w", err)
	}

	list := make([]TagihanListItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, TagihanListItem{
			TagihanID:        row.ID,
			Nomor:            row.Nomor,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			Status:           string(row.Status),
			Siswa:            SiswaTagihan{SiswaID: row.SiswaID, NamaSiswa: row.NamaSiswa},
			Subtotal:         row.Subtotal,
			Diskon:           row.Diskon,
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
