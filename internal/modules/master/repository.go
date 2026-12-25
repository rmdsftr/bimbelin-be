package master

import (
	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/pagination"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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

func (r *Repository) CreateJenjang(ctx context.Context, j CreateJenjang) error {
	err := r.q.CreateJenjang(ctx, sqlc.CreateJenjangParams{
		NamaJenjang:        j.NamaJenjang,
		DefaultTarif:       j.DefaultTarif,
		DefaultDurasiMenit: j.DefaultDurasiMenit,
		KelasMin:           j.KelasMin,
		KelasMax:           j.KelasMax,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "jenjang_nama_jenjang_lower_key" {
		return ErrDuplicateJenjang
	}

	if err != nil {
		return fmt.Errorf("tambah jenjang: %w", err)
	}
	return nil
}

func (r *Repository) GetListJenjang(ctx context.Context, p pagination.Params) ([]Jenjang, int64, error) {
	data, err := r.q.ListJenjang(ctx, sqlc.ListJenjangParams{
		Lim: p.Limit(),
		Off: p.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil data jenjang: %w", err)
	}

	total, err := r.q.CountJenjang(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung jenjang: %w", err)
	}

	list := make([]Jenjang, 0, len(data))
	for _, d := range data {
		list = append(list, Jenjang{
			ID:                 d.ID,
			NamaJenjang:        d.NamaJenjang,
			Urutan:             d.Urutan,
			DefaultTarif:       d.DefaultTarif,
			DefaultDurasiMenit: d.DefaultDurasiMenit,
			KelasMin:           d.KelasMin,
			KelasMax:           d.KelasMax,
		})
	}

	return list, total, nil
}

func (r *Repository) UpdateUrutanJenjang(ctx context.Context, ids []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi urutan jenjang: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	total, err := q.CountJenjang(ctx)
	if err != nil {
		return fmt.Errorf("hitung jenjang: %w", err)
	}
	if total != int64(len(ids)) {
		return ErrUrutanTidakValid
	}

	rows, err := q.UpdateUrutanJenjang(ctx, ids)
	if err != nil {
		return fmt.Errorf("memperbarui urutan jenjang: %w", err)
	}
	if rows != int64(len(ids)) {
		return ErrUrutanTidakValid
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit urutan jenjang: %w", err)
	}
	return nil
}

func (r *Repository) UpdateJenjang(ctx context.Context, id int64, j UpdateJenjang) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi ubah jenjang: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	params := sqlc.UpdateJenjangParams{
		ID:        id,
		SetNama:   j.NamaJenjang.Set,
		SetTarif:  j.DefaultTarif.Set,
		SetDurasi: j.DefaultDurasiMenit.Set,
		SetKelas:  j.KelasMin.Set,
	}
	if j.NamaJenjang.Set {
		params.NamaJenjang = j.NamaJenjang.V
	}
	if j.DefaultTarif.Set && !j.DefaultTarif.Null {
		params.DefaultTarif = &j.DefaultTarif.V
	}
	if j.DefaultDurasiMenit.Set && !j.DefaultDurasiMenit.Null {
		params.DefaultDurasiMenit = &j.DefaultDurasiMenit.V
	}
	if j.KelasMin.Set && !j.KelasMin.Null {
		params.KelasMin = &j.KelasMin.V
	}
	if j.KelasMax.Set && !j.KelasMax.Null {
		params.KelasMax = &j.KelasMax.V
	}

	rows, err := q.UpdateJenjang(ctx, params)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "jenjang_nama_jenjang_lower_key" {
		return ErrDuplicateJenjang
	}
	if err != nil {
		return fmt.Errorf("ubah jenjang: %w", err)
	}
	if rows == 0 {
		return ErrJenjangTidakDitemukan
	}

	if params.KelasMin != nil && params.KelasMax != nil {
		bentrok, err := q.SiswaDiLuarRentang(ctx, sqlc.SiswaDiLuarRentangParams{
			ID:       id,
			KelasMin: *params.KelasMin,
			KelasMax: *params.KelasMax,
		})
		if err != nil {
			return fmt.Errorf("cek kelas siswa: %w", err)
		}
		if bentrok {
			return ErrRentangKelasBentrok
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit ubah jenjang: %w", err)
	}
	return nil
}

func (r *Repository) DeleteJenjang(ctx context.Context, id int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus jenjang: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	rows, err := q.DeleteJenjang(ctx, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrJenjangDipakai
	}
	if err != nil {
		return fmt.Errorf("hapus jenjang: %w", err)
	}
	if rows == 0 {
		return ErrJenjangTidakDitemukan
	}

	if err := q.RapikanUrutanJenjang(ctx); err != nil {
		return fmt.Errorf("rapikan urutan jenjang: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit hapus jenjang: %w", err)
	}
	return nil
}

func (r *Repository) CreateMapel(ctx context.Context, m CreateMapel) error {
	err := r.q.CreateMapel(ctx, m.NamaMapel)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "mapel_nama_mapel_lower_key" {
		existing, lookupErr := r.q.GetMapelByNama(ctx, m.NamaMapel)
		if lookupErr != nil {
			return ErrDuplicateMapel
		}
		return &MapelDuplikat{
			ID:        existing.ID,
			NamaMapel: existing.NamaMapel,
			IsActive:  existing.IsActive,
		}
	}
	if err != nil {
		return fmt.Errorf("tambah mapel: %w", err)
	}
	return nil
}

func (r *Repository) GetListMapel(ctx context.Context, f MapelFilter) ([]Mapel, int64, error) {
	data, err := r.q.ListMapel(ctx, sqlc.ListMapelParams{
		IsActive: f.IsActive,
		Lim:      f.Paging.Limit(),
		Off:      f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil data mapel: %w", err)
	}

	total, err := r.q.CountMapel(ctx, f.IsActive)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung mapel: %w", err)
	}

	list := make([]Mapel, 0, len(data))
	for _, d := range data {
		list = append(list, Mapel{
			ID:          d.ID,
			NamaMapel:   d.NamaMapel,
			IsActive:    d.IsActive,
			TotalMateri: d.TotalMateri,
			TotalTutor:  d.TotalTutor,
		})
	}
	return list, total, nil
}

func (r *Repository) UpdateMapel(ctx context.Context, id int64, m UpdateMapel) error {
	rows, err := r.q.UpdateMapel(ctx, sqlc.UpdateMapelParams{
		NamaMapel: m.NamaMapel,
		ID:        id,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "mapel_nama_mapel_lower_key" {
		return ErrDuplicateMapel
	}
	if err != nil {
		return fmt.Errorf("ubah mapel: %w", err)
	}
	if rows == 0 {
		return ErrMapelTidakDitemukan
	}
	return nil
}

func (r *Repository) DeleteMapel(ctx context.Context, id int64) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("mulai transaksi hapus mapel: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	if _, err := q.LockMapel(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrMapelTidakDitemukan
		}
		return false, fmt.Errorf("kunci mapel: %w", err)
	}

	dipakai, err := q.MapelDipakai(ctx, id)
	if err != nil {
		return false, fmt.Errorf("cek pemakaian mapel: %w", err)
	}

	if dipakai {
		if err := q.NonaktifkanMapel(ctx, id); err != nil {
			return false, fmt.Errorf("nonaktifkan mapel: %w", err)
		}
		if err := q.NonaktifkanMateriByMapel(ctx, id); err != nil {
			return false, fmt.Errorf("nonaktifkan materi mapel: %w", err)
		}
	} else {
		if err := q.DeleteMapel(ctx, id); err != nil {
			return false, fmt.Errorf("hapus mapel: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit hapus mapel: %w", err)
	}
	return dipakai, nil
}

func (r *Repository) CreateMateri(ctx context.Context, a Aktor, m CreateMateri) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi tambah materi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, m.MapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMapelTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek mapel: %w", err)
	}
	if err := cekPengajarMapel(ctx, q, a, m.MapelID); err != nil {
		return err
	}
	if !aktif {
		return ErrMapelNonaktif
	}

	materiID, err := q.CreateMateri(ctx, sqlc.CreateMateriParams{
		MapelID:   m.MapelID,
		JenjangID: m.JenjangID,
		Topik:     m.Topik,
		Deskripsi: m.Deskripsi,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "materi_mapel_jenjang_topik_lower_key" {
			return ErrDuplicateMateri
		}
		if pgErr.Code == "23503" && pgErr.ConstraintName == "materi_jenjang_id_fkey" {
			return ErrJenjangTidakDitemukan
		}
	}
	if err != nil {
		return fmt.Errorf("tambah materi: %w", err)
	}

	if len(m.Tujuan) > 0 {
		if err := q.CreateTujuanMateri(ctx, sqlc.CreateTujuanMateriParams{
			MateriID:  materiID,
			Deskripsi: m.Tujuan,
		}); err != nil {
			return fmt.Errorf("tambah tujuan materi: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tambah materi: %w", err)
	}
	return nil
}

func (r *Repository) GetListMateri(ctx context.Context, f MateriFilter) ([]Materi, int64, error) {
	rows, err := r.q.ListMateri(ctx, sqlc.ListMateriParams{
		IsActive: f.IsActive,
		TutorID:  f.TutorID,
		Jenjang:  f.Jenjang,
		Mapel:    f.Mapel,
		Search:   f.Search,
		Off:      f.Paging.Offset(),
		Lim:      f.Paging.Limit(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil data materi: %w", err)
	}

	total, err := r.q.CountMateri(ctx, sqlc.CountMateriParams{
		IsActive: f.IsActive,
		TutorID:  f.TutorID,
		Jenjang:  f.Jenjang,
		Mapel:    f.Mapel,
		Search:   f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung materi: %w", err)
	}

	list := make([]Materi, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]int64, 0, len(rows))
	for _, d := range rows {
		ids = append(ids, d.ID)
	}

	tujuanRows, err := r.q.ListTujuanByMateri(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil tujuan materi: %w", err)
	}

	tujuan := make(map[int64][]TujuanMateri, len(rows))
	for _, t := range tujuanRows {
		tujuan[t.MateriID] = append(tujuan[t.MateriID], TujuanMateri{
			ID:        t.ID,
			Urutan:    t.Urutan,
			Deskripsi: t.Deskripsi,
		})
	}

	for _, d := range rows {
		t := tujuan[d.ID]
		if t == nil {
			t = []TujuanMateri{}
		}
		list = append(list, Materi{
			ID:          d.ID,
			MapelID:     d.MapelID,
			NamaMapel:   d.NamaMapel,
			JenjangID:   d.JenjangID,
			NamaJenjang: d.NamaJenjang,
			Topik:       d.Topik,
			Deskripsi:   d.Deskripsi,
			Urutan:      d.Urutan,
			IsActive:    d.IsActive,
			Tujuan:      t,
		})
	}

	return list, total, nil
}

func (r *Repository) AktifkanMapel(ctx context.Context, id int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi aktifkan mapel: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	rows, err := q.AktifkanMapel(ctx, id)
	if err != nil {
		return fmt.Errorf("aktifkan mapel: %w", err)
	}
	if rows == 0 {
		return ErrMapelTidakDitemukan
	}

	if err := q.AktifkanMateriByMapel(ctx, id); err != nil {
		return fmt.Errorf("aktifkan materi mapel: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit aktifkan mapel: %w", err)
	}
	return nil
}

func (r *Repository) UpdateMateri(ctx context.Context, a Aktor, id int64, m UpdateMateri) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi ubah materi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	mapel, err := q.GetMapelMateri(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMateriTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek mapel materi: %w", err)
	}
	if err := cekPengajarMapel(ctx, q, a, mapel.MapelID); err != nil {
		return err
	}
	if !mapel.IsActive {
		return ErrMapelNonaktif
	}

	if err := q.LockMateri(ctx, id); err != nil {
		return fmt.Errorf("kunci materi: %w", err)
	}

	if m.Topik.Set || m.Deskripsi.Set {
		var deskripsi *string
		if m.Deskripsi.Set && !m.Deskripsi.Null {
			deskripsi = &m.Deskripsi.V
		}
		err := q.UpdateMateri(ctx, sqlc.UpdateMateriParams{
			SetTopik:     m.Topik.Set,
			Topik:        m.Topik.V,
			SetDeskripsi: m.Deskripsi.Set,
			Deskripsi:    deskripsi,
			ID:           id,
		})
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "materi_mapel_jenjang_topik_lower_key" {
			return ErrDuplicateMateri
		}
		if err != nil {
			return fmt.Errorf("ubah materi: %w", err)
		}
	}

	if m.Tujuan.Set {
		if err := updateTujuan(ctx, q, id, m.Tujuan.V); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit ubah materi: %w", err)
	}
	return nil
}

func updateTujuan(ctx context.Context, q *sqlc.Queries, materiID int64, tujuan []UpdateTujuan) error {
	existing, err := q.ListTujuanIDByMateri(ctx, materiID)
	if err != nil {
		return fmt.Errorf("ambil tujuan materi: %w", err)
	}
	milik := make(map[int64]struct{}, len(existing))
	for _, e := range existing {
		milik[e] = struct{}{}
	}

	keepIDs := make([]int64, 0, len(tujuan))
	keepUrutan := make([]int16, 0, len(tujuan))
	keepDeskripsi := make([]string, 0, len(tujuan))
	newUrutan := make([]int16, 0, len(tujuan))
	newDeskripsi := make([]string, 0, len(tujuan))
	for i, t := range tujuan {
		urutan := int16(i + 1)
		if t.ID == nil {
			newUrutan = append(newUrutan, urutan)
			newDeskripsi = append(newDeskripsi, t.Deskripsi)
			continue
		}
		if _, ok := milik[*t.ID]; !ok {
			return ErrTujuanTidakDitemukan
		}
		keepIDs = append(keepIDs, *t.ID)
		keepUrutan = append(keepUrutan, urutan)
		keepDeskripsi = append(keepDeskripsi, t.Deskripsi)
	}

	if err := q.DeleteTujuanSelain(ctx, sqlc.DeleteTujuanSelainParams{
		MateriID: materiID,
		KeepIds:  keepIDs,
	}); err != nil {
		return fmt.Errorf("hapus tujuan materi: %w", err)
	}

	if len(keepIDs) > 0 {
		if err := q.NegasiUrutanTujuan(ctx, materiID); err != nil {
			return fmt.Errorf("geser urutan tujuan materi: %w", err)
		}
		if err := q.UpdateTujuanMateri(ctx, sqlc.UpdateTujuanMateriParams{
			MateriID:  materiID,
			Ids:       keepIDs,
			Urutan:    keepUrutan,
			Deskripsi: keepDeskripsi,
		}); err != nil {
			return fmt.Errorf("ubah tujuan materi: %w", err)
		}
	}

	if len(newUrutan) > 0 {
		if err := q.InsertTujuanMateri(ctx, sqlc.InsertTujuanMateriParams{
			MateriID:  materiID,
			Urutan:    newUrutan,
			Deskripsi: newDeskripsi,
		}); err != nil {
			return fmt.Errorf("tambah tujuan materi: %w", err)
		}
	}
	return nil
}

func (r *Repository) UpdateUrutanTujuanMateri(ctx context.Context, a Aktor, materiID int64, ids []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi urutan tujuan materi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	mapel, err := q.GetMapelMateri(ctx, materiID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMateriTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek mapel materi: %w", err)
	}
	if err := cekPengajarMapel(ctx, q, a, mapel.MapelID); err != nil {
		return err
	}
	if !mapel.IsActive {
		return ErrMapelNonaktif
	}

	if err := q.LockMateri(ctx, materiID); err != nil {
		return fmt.Errorf("kunci materi: %w", err)
	}

	existing, err := q.ListTujuanIDByMateri(ctx, materiID)
	if err != nil {
		return fmt.Errorf("ambil tujuan materi: %w", err)
	}
	if len(existing) != len(ids) {
		return ErrUrutanTujuanTidakValid
	}

	if err := q.NegasiUrutanTujuan(ctx, materiID); err != nil {
		return fmt.Errorf("geser urutan tujuan materi: %w", err)
	}

	rows, err := q.UpdateUrutanTujuanMateri(ctx, sqlc.UpdateUrutanTujuanMateriParams{
		Ids:      ids,
		MateriID: materiID,
	})
	if err != nil {
		return fmt.Errorf("memperbarui urutan tujuan materi: %w", err)
	}
	if rows != int64(len(ids)) {
		return ErrUrutanTujuanTidakValid
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit urutan tujuan materi: %w", err)
	}
	return nil
}

func (r *Repository) DeleteMateri(ctx context.Context, a Aktor, id int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus materi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	materi, err := q.GetMateriUntukHapus(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMateriTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("ambil materi: %w", err)
	}
	if err := cekPengajarMapel(ctx, q, a, materi.MapelID); err != nil {
		return err
	}

	err = q.DeleteMateri(ctx, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "pertemuan_materi_materi_fkey" {
		return ErrMateriDipakai
	}
	if err != nil {
		return fmt.Errorf("hapus materi: %w", err)
	}

	if err := q.RapikanUrutanMateri(ctx, sqlc.RapikanUrutanMateriParams{
		MapelID:   materi.MapelID,
		JenjangID: materi.JenjangID,
	}); err != nil {
		return fmt.Errorf("rapikan urutan materi: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit hapus materi: %w", err)
	}
	return nil
}

func (r *Repository) UpdateUrutanMateri(ctx context.Context, a Aktor, u UpdateUrutanMateri) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi urutan materi: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, u.MapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMapelTidakDitemukan
	}
	if err != nil {
		return fmt.Errorf("cek mapel: %w", err)
	}
	if err := cekPengajarMapel(ctx, q, a, u.MapelID); err != nil {
		return err
	}
	if !aktif {
		return ErrMapelNonaktif
	}

	existing, err := q.ListMateriIDByMapelJenjang(ctx, sqlc.ListMateriIDByMapelJenjangParams{
		MapelID:   u.MapelID,
		JenjangID: u.JenjangID,
	})
	if err != nil {
		return fmt.Errorf("ambil materi: %w", err)
	}
	if len(existing) != len(u.IDs) {
		return ErrUrutanMateriTidakValid
	}

	rows, err := q.UpdateUrutanMateri(ctx, sqlc.UpdateUrutanMateriParams{
		Ids:       u.IDs,
		MapelID:   u.MapelID,
		JenjangID: u.JenjangID,
	})
	if err != nil {
		return fmt.Errorf("memperbarui urutan materi: %w", err)
	}
	if rows != int64(len(u.IDs)) {
		return ErrUrutanMateriTidakValid
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit urutan materi: %w", err)
	}
	return nil
}

func cekPengajarMapel(ctx context.Context, q *sqlc.Queries, a Aktor, mapelID int64) error {
	if a.IsOwner {
		return nil
	}
	mengampu, err := q.MengampuMapel(ctx, sqlc.MengampuMapelParams{
		UserID:  a.UserID,
		MapelID: mapelID,
	})
	if err != nil {
		return fmt.Errorf("cek pengajar mapel: %w", err)
	}
	if !mengampu {
		return ErrBukanPengajarMapel
	}
	return nil
}
