package laporan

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

	"bimbelin/internal/platform/database/sqlc"
)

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

type pilihanLaporan struct {
	namaSiswa     string
	nicknameSiswa string
	mapelID       int64
	namaMapel     string
	rows          []sqlc.GetPertemuanSiswaUntukLaporanRow
}

func periksaPilihan(ctx context.Context, q *sqlc.Queries, n LaporanBaru) (pilihanLaporan, error) {
	siswa, err := q.GetSiswaUntukLaporan(ctx, n.SiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return pilihanLaporan{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return pilihanLaporan{}, fmt.Errorf("ambil siswa laporan: %w", err)
	}

	rows, err := q.GetPertemuanSiswaUntukLaporan(ctx, n.PertemuanSiswaIDs)
	if err != nil {
		return pilihanLaporan{}, fmt.Errorf("ambil pertemuan siswa laporan: %w", err)
	}

	mapelID, namaMapel, err := cekItemLaporan(n, siswa.NamaSiswa, rows)
	if err != nil {
		return pilihanLaporan{}, err
	}
	return pilihanLaporan{
		namaSiswa:     siswa.NamaSiswa,
		nicknameSiswa: siswa.Nickname,
		mapelID:       mapelID,
		namaMapel:     namaMapel,
		rows:          rows,
	}, nil
}

func (r *Repository) SiapkanLaporan(ctx context.Context, n LaporanBaru) (BahanLaporan, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return BahanLaporan{}, fmt.Errorf("mulai transaksi siapkan laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pilihan, err := periksaPilihan(ctx, q, n)
	if err != nil {
		return BahanLaporan{}, err
	}

	penilaian, err := q.ListHasilPenilaianSiswa(ctx, n.PertemuanSiswaIDs)
	if err != nil {
		return BahanLaporan{}, fmt.Errorf("ambil penilaian laporan: %w", err)
	}

	komponen, err := q.ListKomponenHasilPenilaianSiswa(ctx, n.PertemuanSiswaIDs)
	if err != nil {
		return BahanLaporan{}, fmt.Errorf("ambil komponen penilaian laporan: %w", err)
	}

	rata, err := bacaRataNilai(ctx, q, n.PertemuanSiswaIDs)
	if err != nil {
		return BahanLaporan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return BahanLaporan{}, fmt.Errorf("commit siapkan laporan: %w", err)
	}

	return BahanLaporan{
		NamaSiswa:     pilihan.namaSiswa,
		NicknameSiswa: pilihan.nicknameSiswa,
		NamaMapel:     pilihan.namaMapel,
		Pertemuan:     susunBahan(pilihan.rows, penilaian, komponen),
		Nilai:         susunNilai(pilihan.rows, rata),
	}, nil
}

func bacaRataNilai(ctx context.Context, q *sqlc.Queries, pertemuanSiswaIDs []uuid.UUID) (map[uuid.UUID]int32, error) {
	rows, err := q.ListRataNilaiPertemuanSiswa(ctx, pertemuanSiswaIDs)
	if err != nil {
		return nil, fmt.Errorf("ambil rata-rata nilai laporan: %w", err)
	}
	rata := make(map[uuid.UUID]int32, len(rows))
	for _, row := range rows {
		rata[row.PertemuanSiswaID] = row.RataNilai
	}
	return rata, nil
}

func rataNilaiDari(rata map[uuid.UUID]int32, id uuid.UUID) *int32 {
	if nilai, ok := rata[id]; ok {
		return &nilai
	}
	return nil
}

func susunNilai(rows []sqlc.GetPertemuanSiswaUntukLaporanRow, rata map[uuid.UUID]int32) []NilaiPertemuan {
	list := make([]NilaiPertemuan, 0, len(rows))
	for _, row := range rows {
		list = append(list, NilaiPertemuan{
			PertemuanSiswaID: row.ID,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			RataNilai:        rataNilaiDari(rata, row.ID),
		})
	}
	return list
}

func cekItemLaporan(n LaporanBaru, namaSiswa string, rows []sqlc.GetPertemuanSiswaUntukLaporanRow) (int64, string, error) {
	perID := make(map[uuid.UUID]sqlc.GetPertemuanSiswaUntukLaporanRow, len(rows))
	for _, row := range rows {
		perID[row.ID] = row
	}

	dipilih := make([]sqlc.GetPertemuanSiswaUntukLaporanRow, 0, len(n.PertemuanSiswaIDs))
	for _, id := range n.PertemuanSiswaIDs {
		row, ok := perID[id]
		if !ok {
			return 0, "", &PertemuanSiswaTidakDitemukan{ID: id}
		}
		tanggal := row.Tanggal.Time.Format("2006-01-02")
		switch {
		case row.SiswaID != n.SiswaID:
			return 0, "", &BukanMilikSiswa{ID: id, NamaSiswa: namaSiswa}
		case row.Status != sqlc.StatusPertemuanEnumSelesai:
			return 0, "", &PertemuanBelumSelesai{NamaMapel: row.NamaMapel, Tanggal: tanggal, Batal: row.Status == sqlc.StatusPertemuanEnumBatal}
		case !row.IsHadir:
			return 0, "", &SiswaTidakHadir{NamaSiswa: namaSiswa, NamaMapel: row.NamaMapel, Tanggal: tanggal}
		case row.Tanggal.Time.Before(n.PeriodeMulai) || row.Tanggal.Time.After(n.PeriodeSelesai):
			return 0, "", &PertemuanDiLuarPeriode{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		case !row.AdaPenilaian:
			return 0, "", &PertemuanBelumDinilai{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		case row.SudahDilaporkan:
			return 0, "", &PertemuanSudahDilaporkan{NamaMapel: row.NamaMapel, Tanggal: tanggal}
		}
		dipilih = append(dipilih, row)
	}

	pertama := dipilih[0]
	for _, row := range dipilih[1:] {
		if row.MapelID != pertama.MapelID {
			return 0, "", &MapelBerbeda{MapelA: pertama.NamaMapel, MapelB: row.NamaMapel}
		}
	}
	return pertama.MapelID, pertama.NamaMapel, nil
}

func susunBahan(pertemuanRows []sqlc.GetPertemuanSiswaUntukLaporanRow, penilaianRows []sqlc.ListHasilPenilaianSiswaRow, komponenRows []sqlc.ListKomponenHasilPenilaianSiswaRow) []BahanPertemuan {
	materi := make(map[uuid.UUID][]BahanMateri, len(penilaianRows))
	for _, k := range komponenRows {
		list := materi[k.PenilaianID]
		if n := len(list); n == 0 || list[n-1].MateriID != k.MateriID {
			list = append(list, BahanMateri{MateriID: k.MateriID, Topik: k.Topik})
		}
		akhir := &list[len(list)-1]
		akhir.Komponen = append(akhir.Komponen, BahanKomponen{
			Komponen: k.Komponen,
			Capaian:  k.CapaianSiswa,
			Nilai:    k.Nilai,
		})
		materi[k.PenilaianID] = list
	}

	penilaian := make(map[uuid.UUID][]BahanPenilaian, len(pertemuanRows))
	for _, p := range penilaianRows {
		penilaian[p.PertemuanSiswaID] = append(penilaian[p.PertemuanSiswaID], BahanPenilaian{
			NamaTutor:     p.Nama,
			NicknameTutor: p.Nickname,
			Catatan:       p.CatatanTutor,
			Materi:        materi[p.ID],
		})
	}

	list := make([]BahanPertemuan, 0, len(pertemuanRows))
	for _, row := range pertemuanRows {
		list = append(list, BahanPertemuan{
			Tanggal:   row.Tanggal.Time.Format("2006-01-02"),
			Penilaian: penilaian[row.ID],
		})
	}
	return list
}

func (r *Repository) SimpanLaporan(ctx context.Context, n LaporanBaru, narasi string) (DetailLaporan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailLaporan{}, fmt.Errorf("mulai transaksi simpan laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pilihan, err := periksaPilihan(ctx, q, n)
	if err != nil {
		return DetailLaporan{}, err
	}

	id := uuid.New()
	if err := q.CreateLaporanSiswa(ctx, sqlc.CreateLaporanSiswaParams{
		ID:             id,
		SiswaID:        n.SiswaID,
		MapelID:        pilihan.mapelID,
		PeriodeMulai:   pgtype.Date{Time: n.PeriodeMulai, Valid: true},
		PeriodeSelesai: pgtype.Date{Time: n.PeriodeSelesai, Valid: true},
		Narasi:         narasi,
		CreatedBy:      n.CreatedBy,
	}); err != nil {
		return DetailLaporan{}, fmt.Errorf("simpan laporan: %w", err)
	}

	err = q.CreateLaporanPertemuan(ctx, sqlc.CreateLaporanPertemuanParams{
		LaporanID:         id,
		PertemuanSiswaIds: n.PertemuanSiswaIDs,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "laporan_pertemuan_pertemuan_siswa_id_key" {
		return DetailLaporan{}, ErrSudahDilaporkanBersamaan
	}
	if err != nil {
		return DetailLaporan{}, fmt.Errorf("simpan pertemuan laporan: %w", err)
	}

	detail, err := bacaDetail(ctx, q, id)
	if err != nil {
		return DetailLaporan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailLaporan{}, fmt.Errorf("commit simpan laporan: %w", err)
	}
	return detail, nil
}

func bacaDetail(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (DetailLaporan, error) {
	l, err := q.GetLaporanSiswa(ctx, id)
	if err != nil {
		return DetailLaporan{}, fmt.Errorf("ambil laporan: %w", err)
	}

	rows, err := q.ListPertemuanLaporan(ctx, []uuid.UUID{id})
	if err != nil {
		return DetailLaporan{}, fmt.Errorf("ambil pertemuan laporan: %w", err)
	}

	rata, err := bacaRataNilai(ctx, q, pertemuanSiswaIDsDari(rows))
	if err != nil {
		return DetailLaporan{}, err
	}

	return susunDetail(l, rows, rata), nil
}

func pertemuanSiswaIDsDari(rows []sqlc.ListPertemuanLaporanRow) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.PertemuanSiswaID)
	}
	return ids
}

func susunDetail(l sqlc.GetLaporanSiswaRow, rows []sqlc.ListPertemuanLaporanRow, rata map[uuid.UUID]int32) DetailLaporan {
	pertemuan := make([]PertemuanLaporan, 0, len(rows))
	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		pertemuan = append(pertemuan, PertemuanLaporan{
			PertemuanSiswaID: row.PertemuanSiswaID,
			PertemuanID:      row.PertemuanID,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(row.DurasiMenit)),
			RataNilai:        rataNilaiDari(rata, row.PertemuanSiswaID),
		})
	}

	return DetailLaporan{
		LaporanID:      l.ID,
		Siswa:          SiswaLaporan{SiswaID: l.SiswaID, NamaSiswa: l.NamaSiswa},
		MapelID:        l.MapelID,
		NamaMapel:      l.NamaMapel,
		PeriodeMulai:   l.PeriodeMulai.Time.Format("2006-01-02"),
		PeriodeSelesai: l.PeriodeSelesai.Time.Format("2006-01-02"),
		Status:         string(l.Status),
		Narasi:         l.Narasi,
		DibuatOleh:     pembuatDari(l.CreatedBy, l.NamaPembuat),
		CreatedAt:      l.CreatedAt.Time,
		Pertemuan:      pertemuan,
	}
}

func (r *Repository) ListLaporanSiswa(ctx context.Context, siswaID uuid.UUID, f LaporanFilter) ([]DetailLaporan, int64, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, fmt.Errorf("mulai transaksi list laporan siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	if _, err := q.GetSiswaUntukLaporan(ctx, siswaID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, 0, ErrSiswaTidakDitemukan
		}
		return nil, 0, fmt.Errorf("cek siswa laporan: %w", err)
	}

	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	total, err := q.CountLaporanSiswa(ctx, sqlc.CountLaporanSiswaParams{
		SiswaID:       siswaID,
		MapelID:       f.MapelID,
		Status:        f.Status,
		TanggalDari:   dari,
		TanggalSampai: sampai,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung laporan siswa: %w", err)
	}

	rows, err := q.ListLaporanSiswa(ctx, sqlc.ListLaporanSiswaParams{
		SiswaID:       siswaID,
		MapelID:       f.MapelID,
		Status:        f.Status,
		TanggalDari:   dari,
		TanggalSampai: sampai,
		UrutanAsc:     f.UrutanAsc,
		Lim:           f.Paging.Limit(),
		Off:           f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil laporan siswa: %w", err)
	}

	list := make([]DetailLaporan, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	pertemuanRows, err := q.ListPertemuanLaporan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pertemuan laporan siswa: %w", err)
	}
	pertemuan := make(map[uuid.UUID][]sqlc.ListPertemuanLaporanRow, len(rows))
	for _, row := range pertemuanRows {
		pertemuan[row.LaporanID] = append(pertemuan[row.LaporanID], row)
	}

	rata, err := bacaRataNilai(ctx, q, pertemuanSiswaIDsDari(pertemuanRows))
	if err != nil {
		return nil, 0, err
	}

	for _, row := range rows {
		list = append(list, susunDetail(sqlc.GetLaporanSiswaRow(row), pertemuan[row.ID], rata))
	}
	return list, total, nil
}

func (r *Repository) UbahLaporan(ctx context.Context, u UbahLaporan) (DetailLaporan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailLaporan{}, fmt.Errorf("mulai transaksi ubah laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	l, err := kunciLaporan(ctx, q, u.ID)
	if err != nil {
		return DetailLaporan{}, err
	}
	if l.Status == sqlc.StatusDokumenEnumFinal {
		return DetailLaporan{}, ErrLaporanSudahFinal
	}

	var pertemuan []sqlc.ListPertemuanLaporanRow
	if u.PeriodeMulai != nil || u.PeriodeSelesai != nil {
		pertemuan, err = q.ListPertemuanLaporan(ctx, []uuid.UUID{u.ID})
		if err != nil {
			return DetailLaporan{}, fmt.Errorf("ambil pertemuan laporan: %w", err)
		}
	}

	mulai, selesai, err := periodeBaru(l, u, pertemuan)
	if err != nil {
		return DetailLaporan{}, err
	}

	if err := q.UbahLaporan(ctx, sqlc.UbahLaporanParams{
		SetNarasi:      u.SetNarasi,
		Narasi:         u.Narasi,
		PeriodeMulai:   pgtype.Date{Time: mulai, Valid: true},
		PeriodeSelesai: pgtype.Date{Time: selesai, Valid: true},
		ID:             u.ID,
	}); err != nil {
		return DetailLaporan{}, fmt.Errorf("ubah laporan: %w", err)
	}

	detail, err := bacaDetail(ctx, q, u.ID)
	if err != nil {
		return DetailLaporan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailLaporan{}, fmt.Errorf("commit ubah laporan: %w", err)
	}
	return detail, nil
}

func periodeBaru(l sqlc.LockLaporanUntukUbahRow, u UbahLaporan, pertemuan []sqlc.ListPertemuanLaporanRow) (time.Time, time.Time, error) {
	mulai, selesai := l.PeriodeMulai.Time, l.PeriodeSelesai.Time
	if u.PeriodeMulai != nil {
		mulai = *u.PeriodeMulai
	}
	if u.PeriodeSelesai != nil {
		selesai = *u.PeriodeSelesai
	}
	if mulai.After(selesai) {
		return time.Time{}, time.Time{}, ErrPeriodeTerbalik
	}
	for _, p := range pertemuan {
		if t := p.Tanggal.Time; t.Before(mulai) || t.After(selesai) {
			return time.Time{}, time.Time{}, &PertemuanDiLuarPeriode{NamaMapel: l.NamaMapel, Tanggal: t.Format("2006-01-02")}
		}
	}
	return mulai, selesai, nil
}

func (r *Repository) FinalkanLaporan(ctx context.Context, id uuid.UUID) (LaporanDifinalkan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return LaporanDifinalkan{}, fmt.Errorf("mulai transaksi finalkan laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	l, err := kunciLaporan(ctx, q, id)
	if err != nil {
		return LaporanDifinalkan{}, err
	}
	if l.Status == sqlc.StatusDokumenEnumFinal {
		return LaporanDifinalkan{}, ErrLaporanSudahFinal
	}

	if err := q.UbahStatusLaporan(ctx, sqlc.UbahStatusLaporanParams{Status: sqlc.StatusDokumenEnumFinal, ID: id}); err != nil {
		return LaporanDifinalkan{}, fmt.Errorf("finalkan laporan: %w", err)
	}

	detail, err := bacaDetail(ctx, q, id)
	if err != nil {
		return LaporanDifinalkan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return LaporanDifinalkan{}, fmt.Errorf("commit finalkan laporan: %w", err)
	}
	return LaporanDifinalkan{Detail: detail, Ringkasan: ringkasanDari(l)}, nil
}

func (r *Repository) HapusLaporan(ctx context.Context, id uuid.UUID) (RingkasanLaporan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return RingkasanLaporan{}, fmt.Errorf("mulai transaksi hapus laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	l, err := kunciLaporan(ctx, q, id)
	if err != nil {
		return RingkasanLaporan{}, err
	}
	if l.Status == sqlc.StatusDokumenEnumFinal {
		return RingkasanLaporan{}, ErrLaporanSudahFinal
	}

	if err := q.HapusLaporan(ctx, id); err != nil {
		return RingkasanLaporan{}, fmt.Errorf("hapus laporan: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return RingkasanLaporan{}, fmt.Errorf("commit hapus laporan: %w", err)
	}
	return ringkasanDari(l), nil
}

func kunciLaporan(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (sqlc.LockLaporanUntukUbahRow, error) {
	l, err := q.LockLaporanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return l, ErrLaporanTidakDitemukan
	}
	if err != nil {
		return l, fmt.Errorf("kunci laporan: %w", err)
	}
	return l, nil
}

func ringkasanDari(l sqlc.LockLaporanUntukUbahRow) RingkasanLaporan {
	return RingkasanLaporan{
		NamaSiswa:      l.NamaSiswa,
		NamaMapel:      l.NamaMapel,
		PeriodeMulai:   l.PeriodeMulai.Time,
		PeriodeSelesai: l.PeriodeSelesai.Time,
	}
}

func tanggalOpsional(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func pembuatDari(id *uuid.UUID, nama *string) *Pembuat {
	if id == nil || nama == nil {
		return nil
	}
	return &Pembuat{UserID: *id, Nama: *nama}
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}

func (r *Repository) GetDataPDF(ctx context.Context, id uuid.UUID) (DataPDF, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return DataPDF{}, fmt.Errorf("mulai transaksi data pdf laporan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	l, err := q.GetLaporanPDF(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DataPDF{}, ErrLaporanTidakDitemukan
	}
	if err != nil {
		return DataPDF{}, fmt.Errorf("ambil data pdf laporan: %w", err)
	}

	materi, err := q.ListMateriLaporan(ctx, id)
	if err != nil {
		return DataPDF{}, fmt.Errorf("ambil materi laporan: %w", err)
	}

	pertemuan, err := q.ListPertemuanLaporan(ctx, []uuid.UUID{id})
	if err != nil {
		return DataPDF{}, fmt.Errorf("ambil pertemuan laporan: %w", err)
	}

	rata, err := bacaRataNilai(ctx, q, pertemuanSiswaIDsDari(pertemuan))
	if err != nil {
		return DataPDF{}, err
	}

	return DataPDF{
		Final:           l.Status == sqlc.StatusDokumenEnumFinal,
		NamaSiswa:       l.NamaSiswa,
		Kelas:           l.Kelas,
		NamaJenjang:     l.NamaJenjang,
		Sekolah:         l.Sekolah,
		NamaMapel:       l.NamaMapel,
		PeriodeMulai:    l.PeriodeMulai.Time,
		PeriodeSelesai:  l.PeriodeSelesai.Time,
		JumlahPertemuan: l.JumlahPertemuan,
		Materi:          materi,
		Nilai:           susunTitikNilai(pertemuan, rata),
		Narasi:          l.Narasi,
	}, nil
}

func susunTitikNilai(rows []sqlc.ListPertemuanLaporanRow, rata map[uuid.UUID]int32) []TitikNilai {
	titik := make([]TitikNilai, 0, len(rows))
	for _, row := range rows {
		if nilai, ok := rata[row.PertemuanSiswaID]; ok {
			titik = append(titik, TitikNilai{Tanggal: row.Tanggal.Time, Nilai: nilai})
		}
	}
	return titik
}
