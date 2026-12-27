package pertemuan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"golang.org/x/sync/errgroup"

	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/middleware/auth"
)

const (
	ttlURLFoto        = time.Hour
	maksUploadParalel = 4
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

func (r *Repository) CreatePertemuan(ctx context.Context, n NewPertemuan) (Pertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Pertemuan{}, fmt.Errorf("mulai transaksi simpan pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	mapel, err := q.GetMapelUntukPertemuan(ctx, n.MapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Pertemuan{}, ErrMapelTidakDitemukan
	}
	if err != nil {
		return Pertemuan{}, fmt.Errorf("ambil mapel: %w", err)
	}
	if !mapel.IsActive {
		return Pertemuan{}, ErrMapelNonaktif
	}

	tutorIDs := make([]uuid.UUID, 0, len(n.Tutor))
	for _, t := range n.Tutor {
		tutorIDs = append(tutorIDs, t.TutorID)
	}
	tutorRows, err := q.LockTutorPertemuan(ctx, sqlc.LockTutorPertemuanParams{
		MapelID: n.MapelID,
		Ids:     tutorIDs,
	})
	if err != nil {
		return Pertemuan{}, fmt.Errorf("ambil tutor: %w", err)
	}
	namaTutor := make(map[uuid.UUID]string, len(tutorRows))
	for _, row := range tutorRows {
		namaTutor[row.ID] = row.Nama
	}
	for _, id := range tutorIDs {
		if _, ok := namaTutor[id]; !ok {
			return Pertemuan{}, &TutorTidakValid{ID: id}
		}
	}

	siswaRows, err := q.LockSiswaPertemuan(ctx, sqlc.LockSiswaPertemuanParams{
		MapelID: n.MapelID,
		Ids:     n.SiswaIDs,
	})
	if err != nil {
		return Pertemuan{}, fmt.Errorf("ambil siswa: %w", err)
	}
	dataSiswa := make(map[uuid.UUID]sqlc.LockSiswaPertemuanRow, len(siswaRows))
	for _, row := range siswaRows {
		dataSiswa[row.ID] = row
	}
	totalTarif := decimal.Zero
	siswa := make([]PertemuanSiswa, 0, len(n.SiswaIDs))
	for _, id := range n.SiswaIDs {
		row, ok := dataSiswa[id]
		if !ok {
			return Pertemuan{}, &SiswaTidakDitemukan{ID: id}
		}
		if !row.IsActive {
			return Pertemuan{}, &SiswaNonaktif{Nama: row.NamaSiswa}
		}
		if row.Tarif == nil {
			return Pertemuan{}, &SiswaTanpaTarif{Nama: row.NamaSiswa}
		}
		siswa = append(siswa, PertemuanSiswa{
			ID:        uuid.New(),
			SiswaID:   id,
			NamaSiswa: row.NamaSiswa,
			Tarif:     *row.Tarif,
		})
		totalTarif = totalTarif.Add(*row.Tarif)
	}

	totalHonor := decimal.Zero
	tutor := make([]PertemuanTutor, 0, len(n.Tutor))
	for _, t := range n.Tutor {
		tutor = append(tutor, PertemuanTutor{
			ID:        uuid.New(),
			TutorID:   t.TutorID,
			NamaTutor: namaTutor[t.TutorID],
			Honor:     t.Honor,
		})
		totalHonor = totalHonor.Add(t.Honor)
	}
	if totalHonor.GreaterThan(totalTarif) {
		return Pertemuan{}, &HonorMelebihiTotal{TotalHonor: totalHonor, TotalPertemuan: totalTarif}
	}

	tanggal := pgtype.Date{Time: n.Tanggal, Valid: true}
	selesaiMenit := n.MulaiMenit + int(n.DurasiMenit)

	bentrokTutor, err := q.CariBentrokTutor(ctx, sqlc.CariBentrokTutorParams{
		Ids:          tutorIDs,
		Tanggal:      tanggal,
		SelesaiMenit: int32(selesaiMenit),
		MulaiMenit:   int32(n.MulaiMenit),
	})
	if err == nil {
		return Pertemuan{}, jadwalBentrok("tutor", bentrokTutor.Nama, bentrokTutor.JamMulai, bentrokTutor.DurasiMenit)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Pertemuan{}, fmt.Errorf("cek bentrok jadwal tutor: %w", err)
	}

	bentrokSiswa, err := q.CariBentrokSiswa(ctx, sqlc.CariBentrokSiswaParams{
		Ids:          n.SiswaIDs,
		Tanggal:      tanggal,
		SelesaiMenit: int32(selesaiMenit),
		MulaiMenit:   int32(n.MulaiMenit),
	})
	if err == nil {
		return Pertemuan{}, jadwalBentrok("siswa", bentrokSiswa.Nama, bentrokSiswa.JamMulai, bentrokSiswa.DurasiMenit)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Pertemuan{}, fmt.Errorf("cek bentrok jadwal siswa: %w", err)
	}

	id := uuid.New()
	created, err := q.CreatePertemuan(ctx, sqlc.CreatePertemuanParams{
		ID:             id,
		MapelID:        n.MapelID,
		Tanggal:        tanggal,
		JamMulai:       pgtype.Time{Microseconds: int64(n.MulaiMenit) * 60_000_000, Valid: true},
		DurasiMenit:    n.DurasiMenit,
		Lokasi:         n.Lokasi,
		Catatan:        n.Catatan,
		CreatedBy:      n.CreatedBy,
		TotalPertemuan: totalTarif,
		BagiHasilTutor: totalHonor,
	})
	if err != nil {
		return Pertemuan{}, fmt.Errorf("simpan pertemuan: %w", err)
	}

	siswaParams := sqlc.CreatePertemuanSiswaParams{
		Ids:         make([]uuid.UUID, 0, len(siswa)),
		PertemuanID: id,
		SiswaIds:    make([]uuid.UUID, 0, len(siswa)),
		Tarif:       make([]decimal.Decimal, 0, len(siswa)),
	}
	for _, s := range siswa {
		siswaParams.Ids = append(siswaParams.Ids, s.ID)
		siswaParams.SiswaIds = append(siswaParams.SiswaIds, s.SiswaID)
		siswaParams.Tarif = append(siswaParams.Tarif, s.Tarif)
	}
	if err := q.CreatePertemuanSiswa(ctx, siswaParams); err != nil {
		return Pertemuan{}, fmt.Errorf("simpan siswa pertemuan: %w", err)
	}

	tutorParams := sqlc.CreatePertemuanTutorParams{
		Ids:         make([]uuid.UUID, 0, len(tutor)),
		PertemuanID: id,
		TutorIds:    make([]uuid.UUID, 0, len(tutor)),
		Honor:       make([]decimal.Decimal, 0, len(tutor)),
	}
	for _, t := range tutor {
		tutorParams.Ids = append(tutorParams.Ids, t.ID)
		tutorParams.TutorIds = append(tutorParams.TutorIds, t.TutorID)
		tutorParams.Honor = append(tutorParams.Honor, t.Honor)
	}
	if err := q.CreatePertemuanTutor(ctx, tutorParams); err != nil {
		return Pertemuan{}, fmt.Errorf("simpan tutor pertemuan: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Pertemuan{}, fmt.Errorf("commit simpan pertemuan: %w", err)
	}

	return Pertemuan{
		ID:             id,
		MapelID:        n.MapelID,
		NamaMapel:      mapel.NamaMapel,
		Tanggal:        n.Tanggal.Format("2006-01-02"),
		JamMulai:       formatJam(n.MulaiMenit),
		JamSelesai:     formatJam(selesaiMenit),
		DurasiMenit:    n.DurasiMenit,
		Status:         string(created.Status),
		Lokasi:         n.Lokasi,
		Catatan:        n.Catatan,
		TotalPertemuan: totalTarif,
		BagiHasilTutor: totalHonor,
		BagiHasilOwner: bagiHasilOwner(created.BagiHasilOwner, totalTarif, totalHonor),
		Siswa:          siswa,
		Tutor:          tutor,
		CreatedAt:      created.CreatedAt.Time,
	}, nil
}

func (r *Repository) GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]PertemuanListItem, int64, error) {
	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	rows, err := r.q.ListPertemuan(ctx, sqlc.ListPertemuanParams{
		TanggalDari:   dari,
		TanggalSampai: sampai,
		Status:        f.Status,
		MapelID:       f.MapelID,
		Search:        f.Search,
		UrutanAsc:     f.UrutanAsc,
		Lim:           f.Paging.Limit(),
		Off:           f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar pertemuan: %w", err)
	}

	total, err := r.q.CountPertemuan(ctx, sqlc.CountPertemuanParams{
		TanggalDari:   dari,
		TanggalSampai: sampai,
		Status:        f.Status,
		MapelID:       f.MapelID,
		Search:        f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung pertemuan: %w", err)
	}

	list := make([]PertemuanListItem, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	tutorRows, err := r.q.ListTutorByPertemuan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	tutor := make(map[uuid.UUID][]TutorRingkas, len(rows))
	for _, row := range tutorRows {
		tutor[row.PertemuanID] = append(tutor[row.PertemuanID], TutorRingkas{TutorID: row.ID, NamaTutor: row.Nama})
	}

	siswaRows, err := r.q.ListSiswaByPertemuan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	siswa := make(map[uuid.UUID][]SiswaRingkas, len(rows))
	for _, row := range siswaRows {
		siswa[row.PertemuanID] = append(siswa[row.PertemuanID], SiswaRingkas{SiswaID: row.ID, NamaSiswa: row.NamaSiswa})
	}

	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		lokasi := ""
		if row.Lokasi != nil {
			lokasi = *row.Lokasi
		}
		t := tutor[row.ID]
		if t == nil {
			t = []TutorRingkas{}
		}
		s := siswa[row.ID]
		if s == nil {
			s = []SiswaRingkas{}
		}
		list = append(list, PertemuanListItem{
			PertemuanID: row.ID,
			Status:      string(row.Status),
			Catatan:     row.Catatan,
			MapelID:     row.MapelID,
			NamaMapel:   row.NamaMapel,
			Lokasi:      lokasi,
			Tanggal:     row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:    formatJam(mulai),
			JamSelesai:  formatJam(mulai + int(row.DurasiMenit)),
			DurasiMenit: row.DurasiMenit,
			Tutor:       t,
			Siswa:       s,
		})
	}
	return list, total, nil
}

func (r *Repository) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DetailPertemuan, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi detail pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	detail, err := r.bacaDetail(ctx, r.q.WithTx(tx), id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit detail pertemuan: %w", err)
	}
	return detail, nil
}

func (r *Repository) bacaDetail(ctx context.Context, q *sqlc.Queries, id uuid.UUID) (DetailPertemuan, error) {
	row, err := q.GetPertemuan(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil pertemuan: %w", err)
	}

	siswaRows, err := q.ListSiswaDetailPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}

	tutorRows, err := q.ListTutorDetailPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}

	materiRows, err := q.ListMateriDetailPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil materi pertemuan: %w", err)
	}

	progresRow, err := q.GetProgresPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil progres pertemuan: %w", err)
	}

	dokumentasi, err := r.bacaDokumentasi(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	mulai := int(row.JamMulai.Microseconds / 60_000_000)
	lokasi := ""
	if row.Lokasi != nil {
		lokasi = *row.Lokasi
	}
	var pembuat *Pembuat
	if row.CreatedBy != nil {
		nama := ""
		if row.NamaPembuat != nil {
			nama = *row.NamaPembuat
		}
		pembuat = &Pembuat{UserID: *row.CreatedBy, Nama: nama}
	}

	detail := DetailPertemuan{
		Pertemuan: InfoPertemuan{
			PertemuanID:    row.ID,
			MapelID:        row.MapelID,
			NamaMapel:      row.NamaMapel,
			Tanggal:        row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:       formatJam(mulai),
			JamSelesai:     formatJam(mulai + int(row.DurasiMenit)),
			DurasiMenit:    row.DurasiMenit,
			Status:         string(row.Status),
			Lokasi:         lokasi,
			Catatan:        row.Catatan,
			TotalPertemuan: row.TotalPertemuan,
			BagiHasilTutor: row.BagiHasilTutor,
			BagiHasilOwner: bagiHasilOwner(row.BagiHasilOwner, row.TotalPertemuan, row.BagiHasilTutor),
			DibuatOleh:     pembuat,
			DiperbaruiPada: row.UpdatedAt.Time,
		},
		Progres:     susunProgres(progresRow),
		Siswa:       make([]DetailSiswa, 0, len(siswaRows)),
		Tutor:       make([]DetailTutor, 0, len(tutorRows)),
		Materi:      susunMateri(materiRows),
		Dokumentasi: dokumentasi,
	}

	for _, s := range siswaRows {
		detail.Siswa = append(detail.Siswa, DetailSiswa{
			PertemuanSiswaID: s.ID,
			SiswaID:          s.SiswaID,
			NamaSiswa:        s.NamaSiswa,
			Kehadiran:        s.IsHadir,
			Tarif:            s.Tarif,
			BiayaTambahan:    s.BiayaTambahan,
			Catatan:          s.Catatan,
		})
	}

	for _, t := range tutorRows {
		total := t.Honor.Add(t.HonorTambahan)
		if t.TotalHonor != nil {
			total = *t.TotalHonor
		}
		detail.Tutor = append(detail.Tutor, DetailTutor{
			PertemuanTutorID: t.ID,
			TutorID:          t.TutorID,
			NamaTutor:        t.Nama,
			Honor:            t.Honor,
			HonorTambahan:    t.HonorTambahan,
			TotalHonor:       total,
		})
	}

	return detail, nil
}

func (r *Repository) TambahSiswaPertemuan(ctx context.Context, id uuid.UUID, siswaIDs []uuid.UUID) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi tambah siswa pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return DetailPertemuan{}, ErrPertemuanSelesai
	}

	terdaftar, err := q.ListSiswaIDPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	sudahAda := make(map[uuid.UUID]struct{}, len(terdaftar))
	for _, sid := range terdaftar {
		sudahAda[sid] = struct{}{}
	}

	siswaRows, err := q.LockSiswaPertemuan(ctx, sqlc.LockSiswaPertemuanParams{
		MapelID: pertemuan.MapelID,
		Ids:     siswaIDs,
	})
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil siswa: %w", err)
	}
	dataSiswa := make(map[uuid.UUID]sqlc.LockSiswaPertemuanRow, len(siswaRows))
	for _, row := range siswaRows {
		dataSiswa[row.ID] = row
	}

	params := sqlc.CreatePertemuanSiswaParams{
		Ids:         make([]uuid.UUID, 0, len(siswaIDs)),
		PertemuanID: id,
		SiswaIds:    make([]uuid.UUID, 0, len(siswaIDs)),
		Tarif:       make([]decimal.Decimal, 0, len(siswaIDs)),
	}
	for _, sid := range siswaIDs {
		row, ok := dataSiswa[sid]
		if !ok {
			return DetailPertemuan{}, &SiswaTidakDitemukan{ID: sid}
		}
		if _, ok := sudahAda[sid]; ok {
			return DetailPertemuan{}, &SiswaSudahAda{Nama: row.NamaSiswa}
		}
		if !row.IsActive {
			return DetailPertemuan{}, &SiswaNonaktif{Nama: row.NamaSiswa}
		}
		if row.Tarif == nil {
			return DetailPertemuan{}, &SiswaTanpaTarif{Nama: row.NamaSiswa}
		}
		params.Ids = append(params.Ids, uuid.New())
		params.SiswaIds = append(params.SiswaIds, sid)
		params.Tarif = append(params.Tarif, *row.Tarif)
	}

	if len(terdaftar)+len(siswaIDs) > maksSiswa {
		return DetailPertemuan{}, ErrSiswaMelebihiBatas
	}

	mulai := int(pertemuan.JamMulai.Microseconds / 60_000_000)
	bentrok, err := q.CariBentrokSiswa(ctx, sqlc.CariBentrokSiswaParams{
		Ids:          siswaIDs,
		Tanggal:      pertemuan.Tanggal,
		SelesaiMenit: int32(mulai + int(pertemuan.DurasiMenit)),
		MulaiMenit:   int32(mulai),
	})
	if err == nil {
		return DetailPertemuan{}, jadwalBentrok("siswa", bentrok.Nama, bentrok.JamMulai, bentrok.DurasiMenit)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, fmt.Errorf("cek bentrok jadwal siswa: %w", err)
	}

	if err := q.CreatePertemuanSiswa(ctx, params); err != nil {
		return DetailPertemuan{}, fmt.Errorf("simpan siswa pertemuan: %w", err)
	}

	if err := q.ResetAbsensiPertemuan(ctx, id); err != nil {
		return DetailPertemuan{}, fmt.Errorf("reset absensi pertemuan: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, id); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit tambah siswa pertemuan: %w", err)
	}
	return detail, nil
}

func (r *Repository) HapusSiswaPertemuan(ctx context.Context, id, siswaID uuid.UUID) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi hapus siswa pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return DetailPertemuan{}, ErrPertemuanSelesai
	}

	ps, err := q.GetPertemuanSiswaUntukHapus(ctx, sqlc.GetPertemuanSiswaUntukHapusParams{
		PertemuanID: id,
		SiswaID:     siswaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrSiswaTidakTerdaftar
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	if ps.SudahDitagih {
		return DetailPertemuan{}, &SiswaSudahDitagih{Nama: ps.NamaSiswa}
	}
	if ps.SudahDinilai {
		return DetailPertemuan{}, &SiswaSudahDinilai{Nama: ps.NamaSiswa}
	}
	if ps.JumlahSiswa <= 1 {
		return DetailPertemuan{}, ErrSiswaTerakhir
	}

	err = q.HapusPertemuanSiswa(ctx, ps.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "tagihan_item_pertemuan_siswa_id_fkey" {
		return DetailPertemuan{}, &SiswaSudahDitagih{Nama: ps.NamaSiswa}
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("hapus siswa pertemuan: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, id); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit hapus siswa pertemuan: %w", err)
	}
	return detail, nil
}

func (r *Repository) UbahSiswaPertemuan(ctx context.Context, u UbahSiswa) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi ubah siswa pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, u.PertemuanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}

	ps, err := q.GetPertemuanSiswaUntukUbah(ctx, sqlc.GetPertemuanSiswaUntukUbahParams{
		PertemuanID: u.PertemuanID,
		SiswaID:     u.SiswaID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrSiswaTidakTerdaftar
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	if ps.SudahDitagih {
		return DetailPertemuan{}, &SiswaSudahDitagih{Nama: ps.NamaSiswa}
	}
	u, err = biayaSesuaiKehadiran(u, ps)
	if err != nil {
		return DetailPertemuan{}, err
	}

	err = q.UbahPertemuanSiswa(ctx, sqlc.UbahPertemuanSiswaParams{
		SetBiayaTambahan: u.SetBiayaTambahan,
		BiayaTambahan:    u.BiayaTambahan,
		SetCatatan:       u.SetCatatan,
		Catatan:          u.Catatan,
		ID:               ps.ID,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "pertemuan_siswa_tarif_biaya_check" {
		return DetailPertemuan{}, &BiayaMelebihiTarif{Nama: ps.NamaSiswa, Tarif: ps.Tarif}
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ubah siswa pertemuan: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, u.PertemuanID); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, u.PertemuanID)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit ubah siswa pertemuan: %w", err)
	}
	return detail, nil
}

func biayaSesuaiKehadiran(u UbahSiswa, ps sqlc.GetPertemuanSiswaUntukUbahRow) (UbahSiswa, error) {
	if !ps.IsHadir {
		if u.SetBiayaTambahan && !u.BiayaTambahan.IsZero() {
			return UbahSiswa{}, &BiayaSaatTidakHadir{Nama: ps.NamaSiswa}
		}
		u.SetBiayaTambahan = true
		u.BiayaTambahan = decimal.Zero
	}
	if u.SetBiayaTambahan && ps.Tarif.Add(u.BiayaTambahan).IsNegative() {
		return UbahSiswa{}, &BiayaMelebihiTarif{Nama: ps.NamaSiswa, Tarif: ps.Tarif}
	}
	return u, nil
}

func (r *Repository) UbahTutorPertemuan(ctx context.Context, u UbahTutor) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi ubah honor tutor: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, u.PertemuanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}

	pt, err := q.GetPertemuanTutorUntukUbah(ctx, sqlc.GetPertemuanTutorUntukUbahParams{
		PertemuanID: u.PertemuanID,
		TutorID:     u.TutorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrTutorTidakTerdaftar
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	if pt.SudahDiproses {
		return DetailPertemuan{}, &HonorTutorSudahDiproses{Nama: pt.Nama}
	}

	if err := cekHonorTutor(u, pt); err != nil {
		return DetailPertemuan{}, err
	}

	err = q.UbahPertemuanTutor(ctx, sqlc.UbahPertemuanTutorParams{
		SetHonor:         u.SetHonor,
		Honor:            u.Honor,
		SetHonorTambahan: u.SetHonorTambahan,
		HonorTambahan:    u.HonorTambahan,
		ID:               pt.ID,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "pertemuan_tutor_total_honor_check" {
		return DetailPertemuan{}, &TotalHonorMinus{Nama: pt.Nama}
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ubah honor tutor: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, u.PertemuanID); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, u.PertemuanID)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit ubah honor tutor: %w", err)
	}
	return detail, nil
}

func (r *Repository) TambahTutorPertemuan(ctx context.Context, id uuid.UUID, tutor []NewTutor) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi tambah tutor pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return DetailPertemuan{}, ErrPertemuanSelesai
	}

	terdaftar, err := q.ListTutorIDPertemuan(ctx, id)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	sudahAda := make(map[uuid.UUID]struct{}, len(terdaftar))
	for _, tid := range terdaftar {
		sudahAda[tid] = struct{}{}
	}

	tutorIDs := make([]uuid.UUID, 0, len(tutor))
	for _, t := range tutor {
		tutorIDs = append(tutorIDs, t.TutorID)
	}
	tutorRows, err := q.LockTutorPertemuan(ctx, sqlc.LockTutorPertemuanParams{
		MapelID: pertemuan.MapelID,
		Ids:     tutorIDs,
	})
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil tutor: %w", err)
	}
	namaTutor := make(map[uuid.UUID]string, len(tutorRows))
	for _, row := range tutorRows {
		namaTutor[row.ID] = row.Nama
	}

	params := sqlc.CreatePertemuanTutorParams{
		Ids:         make([]uuid.UUID, 0, len(tutor)),
		PertemuanID: id,
		TutorIds:    make([]uuid.UUID, 0, len(tutor)),
		Honor:       make([]decimal.Decimal, 0, len(tutor)),
	}
	totalHonor := pertemuan.BagiHasilTutor
	for _, t := range tutor {
		nama, ok := namaTutor[t.TutorID]
		if !ok {
			return DetailPertemuan{}, &TutorTidakValid{ID: t.TutorID}
		}
		if _, ok := sudahAda[t.TutorID]; ok {
			return DetailPertemuan{}, &TutorSudahAda{Nama: nama}
		}
		params.Ids = append(params.Ids, uuid.New())
		params.TutorIds = append(params.TutorIds, t.TutorID)
		params.Honor = append(params.Honor, t.Honor)
		totalHonor = totalHonor.Add(t.Honor)
	}

	if len(terdaftar)+len(tutor) > maksTutor {
		return DetailPertemuan{}, ErrTutorMelebihiBatas
	}
	if totalHonor.GreaterThan(pertemuan.TotalPertemuan) {
		return DetailPertemuan{}, &HonorMelebihiTotal{TotalHonor: totalHonor, TotalPertemuan: pertemuan.TotalPertemuan}
	}

	mulai := int(pertemuan.JamMulai.Microseconds / 60_000_000)
	bentrok, err := q.CariBentrokTutor(ctx, sqlc.CariBentrokTutorParams{
		Ids:          tutorIDs,
		Tanggal:      pertemuan.Tanggal,
		SelesaiMenit: int32(mulai + int(pertemuan.DurasiMenit)),
		MulaiMenit:   int32(mulai),
	})
	if err == nil {
		return DetailPertemuan{}, jadwalBentrok("tutor", bentrok.Nama, bentrok.JamMulai, bentrok.DurasiMenit)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, fmt.Errorf("cek bentrok jadwal tutor: %w", err)
	}

	if err := q.CreatePertemuanTutor(ctx, params); err != nil {
		return DetailPertemuan{}, fmt.Errorf("simpan tutor pertemuan: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, id); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit tambah tutor pertemuan: %w", err)
	}
	return detail, nil
}

func (r *Repository) HapusTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID) (DetailPertemuan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi hapus tutor pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return DetailPertemuan{}, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return DetailPertemuan{}, ErrPertemuanSelesai
	}

	pt, err := q.GetPertemuanTutorUntukHapus(ctx, sqlc.GetPertemuanTutorUntukHapusParams{
		PertemuanID: id,
		TutorID:     tutorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailPertemuan{}, ErrTutorTidakTerdaftar
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("ambil tutor pertemuan: %w", err)
	}
	if pt.SudahDiproses {
		return DetailPertemuan{}, &HonorTutorSudahDiproses{Nama: pt.Nama}
	}
	if pt.SudahMenilai {
		return DetailPertemuan{}, &TutorSudahMenilai{Nama: pt.Nama}
	}
	if pt.JumlahTutor <= 1 {
		return DetailPertemuan{}, ErrTutorTerakhir
	}

	if err := q.HapusPenilaianTutorPertemuan(ctx, sqlc.HapusPenilaianTutorPertemuanParams{
		PertemuanID: id,
		TutorID:     tutorID,
	}); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hapus penilaian kosong tutor: %w", err)
	}

	err = q.HapusPertemuanTutor(ctx, pt.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "honor_item_pertemuan_tutor_id_fkey" {
		return DetailPertemuan{}, &HonorTutorSudahDiproses{Nama: pt.Nama}
	}
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("hapus tutor pertemuan: %w", err)
	}

	if err := q.HitungRingkasanPertemuan(ctx, id); err != nil {
		return DetailPertemuan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit hapus tutor pertemuan: %w", err)
	}
	return detail, nil
}

func cekHonorTutor(u UbahTutor, pt sqlc.GetPertemuanTutorUntukUbahRow) error {
	honor := pt.Honor
	if u.SetHonor {
		honor = u.Honor
	}
	tambahan := pt.HonorTambahan
	if u.SetHonorTambahan {
		tambahan = u.HonorTambahan
	}
	total := honor.Add(tambahan)
	if total.IsNegative() {
		return &TotalHonorMinus{Nama: pt.Nama}
	}
	semua := pt.TotalHonorLain.Add(total)
	if semua.GreaterThan(pt.TotalPertemuan) {
		return &HonorMelebihiTotal{TotalHonor: semua, TotalPertemuan: pt.TotalPertemuan}
	}
	return nil
}

func (r *Repository) SimpanMateriPertemuan(ctx context.Context, a auth.Actor, id uuid.UUID, materiIDs []int64) ([]DetailMateri, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi simpan materi pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukMateri(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return nil, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if !a.IsOwner {
		tutorIDs, err := q.ListTutorIDPertemuan(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("cek tutor pertemuan: %w", err)
		}
		if !slices.Contains(tutorIDs, a.UserID) {
			return nil, ErrBukanTutorPertemuan
		}
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return nil, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return nil, ErrPertemuanSelesai
	}

	if len(materiIDs) > 0 {
		rows, err := q.ListMateriUntukPertemuan(ctx, sqlc.ListMateriUntukPertemuanParams{
			PertemuanID: id,
			Ids:         materiIDs,
			MapelID:     pertemuan.MapelID,
		})
		if err != nil {
			return nil, fmt.Errorf("ambil materi: %w", err)
		}
		dataMateri := make(map[int64]sqlc.ListMateriUntukPertemuanRow, len(rows))
		for _, row := range rows {
			dataMateri[row.ID] = row
		}
		for _, materiID := range materiIDs {
			row, ok := dataMateri[materiID]
			if !ok {
				return nil, &MateriTidakValid{ID: materiID}
			}
			if !row.IsActive && !row.SudahTerpasang {
				return nil, &MateriNonaktif{Topik: row.Topik}
			}
		}
	}

	topik, err := q.MateriDipakaiPenilaianPertemuan(ctx, sqlc.MateriDipakaiPenilaianPertemuanParams{
		PertemuanID: id,
		MateriIds:   append([]int64{}, materiIDs...),
	})
	if err == nil {
		return nil, &MateriDipakaiPenilaian{Topik: topik}
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("cek materi dipakai penilaian: %w", err)
	}

	if err := q.HapusMateriPertemuan(ctx, id); err != nil {
		return nil, fmt.Errorf("hapus materi pertemuan lama: %w", err)
	}

	if len(materiIDs) > 0 {
		urutan := make([]int16, 0, len(materiIDs))
		for i := range materiIDs {
			urutan = append(urutan, int16(i+1))
		}
		if err := q.TambahMateriPertemuan(ctx, sqlc.TambahMateriPertemuanParams{
			PertemuanID: id,
			MateriIds:   materiIDs,
			MapelID:     pertemuan.MapelID,
			Urutan:      urutan,
		}); err != nil {
			return nil, fmt.Errorf("simpan materi pertemuan: %w", err)
		}
	}

	materiRows, err := q.ListMateriDetailPertemuan(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ambil materi pertemuan: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit simpan materi pertemuan: %w", err)
	}
	return susunMateri(materiRows), nil
}

func (r *Repository) UbahStatusPertemuan(ctx context.Context, a auth.Actor, id uuid.UUID, status string) (DetailPertemuan, error) {
	tujuan := sqlc.StatusPertemuanEnum(status)

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return DetailPertemuan{}, fmt.Errorf("mulai transaksi ubah status pertemuan: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	if err := cekUbahStatus(ctx, q, a, id, tujuan); err != nil {
		return DetailPertemuan{}, err
	}

	if err := q.UbahStatusPertemuan(ctx, sqlc.UbahStatusPertemuanParams{Status: tujuan, ID: id}); err != nil {
		return DetailPertemuan{}, fmt.Errorf("ubah status pertemuan: %w", err)
	}

	var fotoDihapus []string
	switch tujuan {
	case sqlc.StatusPertemuanEnumSelesai:
		if err := q.FinalkanPenilaianPertemuan(ctx, id); err != nil {
			return DetailPertemuan{}, fmt.Errorf("finalkan penilaian pertemuan: %w", err)
		}
	case sqlc.StatusPertemuanEnumBatal:
		fotoDihapus, err = q.HapusSemuaDokumentasiPertemuan(ctx, id)
		if err != nil {
			return DetailPertemuan{}, fmt.Errorf("hapus dokumentasi pertemuan: %w", err)
		}
	}

	detail, err := r.bacaDetail(ctx, q, id)
	if err != nil {
		return DetailPertemuan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return DetailPertemuan{}, fmt.Errorf("commit ubah status pertemuan: %w", err)
	}

	r.hapusFoto(ctx, fotoDihapus)
	return detail, nil
}

func cekUbahStatus(ctx context.Context, q *sqlc.Queries, a auth.Actor, id uuid.UUID, tujuan sqlc.StatusPertemuanEnum) error {
	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("kunci pertemuan: %w", err)
	}
	if err := cekTutorTerdaftar(ctx, q, a, id); err != nil {
		return err
	}
	if err := cekMasihTerjadwal(pertemuan.Status); err != nil {
		return err
	}

	progresRow, err := q.GetProgresPertemuan(ctx, id)
	if err != nil {
		return fmt.Errorf("ambil progres pertemuan: %w", err)
	}
	if tujuan == sqlc.StatusPertemuanEnumBatal {
		return cekBisaBatal(ctx, q, id, progresRow)
	}
	if kurang := kekuranganProgres(susunProgres(progresRow)); len(kurang) > 0 {
		return &ProgresBelumLengkap{Kurang: kurang}
	}
	return nil
}

func cekBisaBatal(ctx context.Context, q *sqlc.Queries, id uuid.UUID, progres sqlc.GetProgresPertemuanRow) error {
	if progres.AbsensiAt.Valid {
		return ErrPertemuanSudahAbsensi
	}
	keuangan, err := q.CariKeuanganPertemuan(ctx, id)
	if err != nil {
		return fmt.Errorf("cek keuangan pertemuan: %w", err)
	}
	if keuangan.SiswaDitagih != "" {
		return &SiswaSudahDitagih{Nama: keuangan.SiswaDitagih}
	}
	if keuangan.TutorHonorDiproses != "" {
		return &HonorTutorSudahDiproses{Nama: keuangan.TutorHonorDiproses}
	}
	return nil
}

func (r *Repository) UploadDokumentasi(ctx context.Context, a auth.Actor, id uuid.UUID, foto []FotoBaru) ([]DetailDokumentasi, error) {
	if err := cekUploadDokumentasi(ctx, r.q, a, id, len(foto)); err != nil {
		return nil, err
	}

	keys := make([]string, len(foto))
	for i, f := range foto {
		keys[i] = f.Key
	}

	if err := r.uploadFoto(ctx, foto); err != nil {
		r.hapusFoto(ctx, keys)
		return nil, err
	}

	list, err := r.simpanDokumentasi(ctx, a, id, foto)
	if err != nil {
		r.hapusFoto(ctx, keys)
		return nil, err
	}
	return list, nil
}

func (r *Repository) uploadFoto(ctx context.Context, foto []FotoBaru) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(maksUploadParalel)
	for _, f := range foto {
		g.Go(func() error {
			if err := r.foto.Upload(gctx, f.Key, f.Isi, f.Ukuran, f.ContentType); err != nil {
				return fmt.Errorf("upload foto dokumentasi: %w", err)
			}
			return nil
		})
	}
	return g.Wait()
}

func (r *Repository) simpanDokumentasi(ctx context.Context, a auth.Actor, id uuid.UUID, foto []FotoBaru) ([]DetailDokumentasi, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi upload dokumentasi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	if err := cekUploadDokumentasi(ctx, q, a, id, len(foto)); err != nil {
		return nil, err
	}

	params := sqlc.CreateDokumentasiPertemuanParams{
		PertemuanID: id,
		UploadedBy:  a.UserID,
		Ids:         make([]uuid.UUID, 0, len(foto)),
		FilePaths:   make([]string, 0, len(foto)),
		Keterangan:  make([]string, 0, len(foto)),
	}
	for _, f := range foto {
		params.Ids = append(params.Ids, f.ID)
		params.FilePaths = append(params.FilePaths, f.Key)
		params.Keterangan = append(params.Keterangan, f.Keterangan)
	}
	if err := q.CreateDokumentasiPertemuan(ctx, params); err != nil {
		return nil, fmt.Errorf("simpan dokumentasi pertemuan: %w", err)
	}

	list, err := r.bacaDokumentasi(ctx, q, id)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit upload dokumentasi: %w", err)
	}
	return list, nil
}

func cekUploadDokumentasi(ctx context.Context, q *sqlc.Queries, a auth.Actor, id uuid.UUID, jumlahBaru int) error {
	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("kunci pertemuan: %w", err)
	}
	if err := cekTutorTerdaftar(ctx, q, a, id); err != nil {
		return err
	}
	if err := cekMasihTerjadwal(pertemuan.Status); err != nil {
		return err
	}

	sudah, err := q.HitungDokumentasiPertemuan(ctx, id)
	if err != nil {
		return fmt.Errorf("hitung dokumentasi pertemuan: %w", err)
	}
	if sudah+int64(jumlahBaru) > maksFoto {
		return &DokumentasiMelebihiBatas{Sudah: sudah}
	}
	return nil
}

func (r *Repository) HapusDokumentasi(ctx context.Context, a auth.Actor, id, dokumentasiID uuid.UUID) ([]DetailDokumentasi, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi hapus dokumentasi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukUbah(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return nil, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if err := cekMasihTerjadwal(pertemuan.Status); err != nil {
		return nil, err
	}

	dok, err := q.GetDokumentasiUntukHapus(ctx, sqlc.GetDokumentasiUntukHapusParams{ID: dokumentasiID, PertemuanID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDokumentasiTidakDitemukan
	}
	if err != nil {
		return nil, fmt.Errorf("ambil dokumentasi: %w", err)
	}
	if !a.IsOwner && dok.UploadedBy != a.UserID {
		return nil, ErrBukanPengunggah
	}

	if err := q.HapusDokumentasi(ctx, dok.ID); err != nil {
		return nil, fmt.Errorf("hapus dokumentasi: %w", err)
	}

	list, err := r.bacaDokumentasi(ctx, q, id)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit hapus dokumentasi: %w", err)
	}

	r.hapusFoto(ctx, []string{dok.FilePath})
	return list, nil
}

func cekTutorTerdaftar(ctx context.Context, q *sqlc.Queries, a auth.Actor, id uuid.UUID) error {
	if a.IsOwner {
		return nil
	}
	tutorIDs, err := q.ListTutorIDPertemuan(ctx, id)
	if err != nil {
		return fmt.Errorf("cek tutor pertemuan: %w", err)
	}
	if !slices.Contains(tutorIDs, a.UserID) {
		return ErrBukanTutorPertemuan
	}
	return nil
}

func cekMasihTerjadwal(status sqlc.StatusPertemuanEnum) error {
	switch status {
	case sqlc.StatusPertemuanEnumSelesai:
		return ErrPertemuanSelesai
	case sqlc.StatusPertemuanEnumBatal:
		return ErrPertemuanBatal
	}
	return nil
}

func (r *Repository) hapusFoto(ctx context.Context, keys []string) {
	if len(keys) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	if err := r.foto.HapusBanyak(ctx, keys); err != nil {
		slog.ErrorContext(ctx, "hapus foto dokumentasi gagal", slog.Int("jumlah", len(keys)), slog.Any("keys", keys), slog.Any("error", err))
	}
}

func (r *Repository) bacaDokumentasi(ctx context.Context, q *sqlc.Queries, id uuid.UUID) ([]DetailDokumentasi, error) {
	rows, err := q.ListDokumentasiPertemuan(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("ambil dokumentasi pertemuan: %w", err)
	}

	list := make([]DetailDokumentasi, 0, len(rows))
	for _, d := range rows {
		url, err := r.foto.URLSementara(ctx, d.FilePath, ttlURLFoto)
		if err != nil {
			return nil, fmt.Errorf("buat url dokumentasi: %w", err)
		}
		list = append(list, DetailDokumentasi{
			DokumentasiID: d.ID,
			URL:           url,
			Keterangan:    d.Keterangan,
			Pengunggah:    DetailPengunggah{UserID: d.UploadedBy, Nama: d.NamaPengunggah},
			CreatedAt:     d.CreatedAt.Time,
		})
	}
	return list, nil
}

func susunMateri(materiRows []sqlc.ListMateriDetailPertemuanRow) []DetailMateri {
	materi := make([]DetailMateri, 0, len(materiRows))
	for _, m := range materiRows {
		materi = append(materi, DetailMateri{
			MateriID:  m.MateriID,
			Topik:     m.Topik,
			Deskripsi: m.Deskripsi,
			Urutan:    m.Urutan,
		})
	}
	return materi
}

func susunProgres(row sqlc.GetProgresPertemuanRow) Progres {
	var absensiAt *time.Time
	if row.AbsensiAt.Valid {
		t := row.AbsensiAt.Time
		absensiAt = &t
	}
	return Progres{
		Materi:            row.AdaMateri,
		KomponenPenilaian: JumlahProgres{Sudah: row.SudahKomponen, Total: row.TotalPenilaian},
		Absensi:           absensiAt != nil,
		AbsensiAt:         absensiAt,
		PenilaianSiswa:    JumlahProgres{Sudah: row.SudahDinilai, Total: row.TotalPenilaian},
		Dokumentasi:       row.JumlahDokumentasi,
	}
}

func kekuranganProgres(p Progres) []string {
	var kurang []string
	if !p.Materi {
		kurang = append(kurang, "materi belum diisi")
	}
	if !p.Absensi {
		kurang = append(kurang, "absensi belum diisi")
	}
	if p.PenilaianSiswa.Sudah < p.PenilaianSiswa.Total {
		kurang = append(kurang, fmt.Sprintf("penilaian siswa baru %d dari %d", p.PenilaianSiswa.Sudah, p.PenilaianSiswa.Total))
	}
	if p.Dokumentasi == 0 {
		kurang = append(kurang, "dokumentasi belum ada")
	}
	return kurang
}

func tanggalOpsional(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}

func bagiHasilOwner(dariDB *decimal.Decimal, total, tutor decimal.Decimal) decimal.Decimal {
	if dariDB != nil {
		return *dariDB
	}
	return total.Sub(tutor)
}

func jadwalBentrok(jenis, nama string, jamMulai pgtype.Time, durasi int16) *JadwalBentrok {
	mulai := int(jamMulai.Microseconds / 60_000_000)
	return &JadwalBentrok{
		Jenis:   jenis,
		Nama:    nama,
		Mulai:   formatJam(mulai),
		Selesai: formatJam(mulai + int(durasi)),
	}
}

func formatJam(menit int) string {
	return fmt.Sprintf("%02d:%02d", menit/60, menit%60)
}
