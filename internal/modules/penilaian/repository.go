package penilaian

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/middleware/auth"
)

var zonaWIB = time.FixedZone("WIB", 7*60*60)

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

func (r *Repository) CreatePenilaian(ctx context.Context, n NewPenilaian) (Penilaian, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Penilaian{}, fmt.Errorf("mulai transaksi buat penilaian: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuanID, err := q.GetPertemuanIDSiswa(ctx, n.PertemuanSiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Penilaian{}, ErrPertemuanSiswaTidakDitemukan
	}
	if err != nil {
		return Penilaian{}, fmt.Errorf("ambil pertemuan siswa: %w", err)
	}

	status, err := q.LockPertemuanUntukPenilaian(ctx, pertemuanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Penilaian{}, ErrPertemuanSiswaTidakDitemukan
	}
	if err != nil {
		return Penilaian{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if status == sqlc.StatusPertemuanEnumBatal {
		return Penilaian{}, ErrPertemuanBatal
	}
	if status == sqlc.StatusPertemuanEnumSelesai {
		return Penilaian{}, ErrPertemuanSelesai
	}

	terdaftar, err := q.TutorTerdaftarPertemuan(ctx, sqlc.TutorTerdaftarPertemuanParams{
		PertemuanID: pertemuanID,
		TutorID:     n.TutorID,
	})
	if err != nil {
		return Penilaian{}, fmt.Errorf("cek tutor pertemuan: %w", err)
	}
	if !terdaftar {
		return Penilaian{}, ErrTutorTidakTerdaftar
	}

	materiIDs := make([]int64, 0, len(n.Komponen))
	diminta := make(map[int64]struct{}, len(n.Komponen))
	for _, k := range n.Komponen {
		if _, ok := diminta[k.MateriID]; ok {
			continue
		}
		diminta[k.MateriID] = struct{}{}
		materiIDs = append(materiIDs, k.MateriID)
	}
	rows, err := q.ListMateriPertemuanUntukPenilaian(ctx, sqlc.ListMateriPertemuanUntukPenilaianParams{
		PertemuanID: pertemuanID,
		Ids:         materiIDs,
	})
	if err != nil {
		return Penilaian{}, fmt.Errorf("cek materi pertemuan: %w", err)
	}
	valid := make(map[int64]struct{}, len(rows))
	for _, id := range rows {
		valid[id] = struct{}{}
	}
	for _, id := range materiIDs {
		if _, ok := valid[id]; !ok {
			return Penilaian{}, &MateriTidakValid{ID: id}
		}
	}

	penilaianID, err := ambilAtauBuatPenilaian(ctx, q, n)
	if err != nil {
		return Penilaian{}, err
	}

	ringkasan, err := q.RingkasanKomponenPenilaian(ctx, penilaianID)
	if err != nil {
		return Penilaian{}, fmt.Errorf("ambil ringkasan komponen penilaian: %w", err)
	}
	if ringkasan.Jumlah+int64(len(n.Komponen)) > maksKomponen {
		return Penilaian{}, &KomponenMelebihiBatas{Sudah: ringkasan.Jumlah}
	}

	params := sqlc.CreateKomponenPenilaianParams{
		PenilaianID: penilaianID,
		Ids:         make([]uuid.UUID, 0, len(n.Komponen)),
		Urutan:      make([]int16, 0, len(n.Komponen)),
		MateriIds:   make([]int64, 0, len(n.Komponen)),
		Komponen:    make([]string, 0, len(n.Komponen)),
	}
	for i, k := range n.Komponen {
		params.Ids = append(params.Ids, uuid.New())
		params.Urutan = append(params.Urutan, ringkasan.MaxUrutan+int16(i+1))
		params.MateriIds = append(params.MateriIds, k.MateriID)
		params.Komponen = append(params.Komponen, k.Komponen)
	}
	if err := q.CreateKomponenPenilaian(ctx, params); err != nil {
		return Penilaian{}, fmt.Errorf("buat komponen penilaian: %w", err)
	}

	pn, err := q.GetPenilaianLengkap(ctx, penilaianID)
	if err != nil {
		return Penilaian{}, fmt.Errorf("ambil penilaian: %w", err)
	}
	komponenRows, err := q.ListKomponenPenilaian(ctx, penilaianID)
	if err != nil {
		return Penilaian{}, fmt.Errorf("ambil komponen penilaian: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Penilaian{}, fmt.Errorf("commit buat penilaian: %w", err)
	}

	komponen := make([]Komponen, 0, len(komponenRows))
	for _, k := range komponenRows {
		komponen = append(komponen, Komponen{
			KomponenID:   k.ID,
			Urutan:       k.Urutan,
			MateriID:     k.MateriID,
			TopikMateri:  k.TopikMateri,
			Komponen:     k.Komponen,
			CapaianSiswa: k.CapaianSiswa,
			Nilai:        k.Nilai,
		})
	}
	return Penilaian{
		PenilaianID:      pn.ID,
		PertemuanSiswaID: pn.PertemuanSiswaID,
		TutorID:          pn.TutorID,
		CatatanTutor:     pn.CatatanTutor,
		Status:           string(pn.Status),
		CreatedAt:        pn.CreatedAt.Time,
		UpdatedAt:        pn.UpdatedAt.Time,
		Komponen:         komponen,
	}, nil
}

func ambilAtauBuatPenilaian(ctx context.Context, q *sqlc.Queries, n NewPenilaian) (uuid.UUID, error) {
	kunci := sqlc.GetPenilaianSiswaTutorParams{
		PertemuanSiswaID: n.PertemuanSiswaID,
		TutorID:          n.TutorID,
	}

	ada, err := q.GetPenilaianSiswaTutor(ctx, kunci)
	if err == nil {
		if ada.Status == sqlc.StatusDokumenEnumFinal {
			return uuid.Nil, ErrPenilaianFinal
		}
		return ada.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("ambil penilaian: %w", err)
	}

	id, err := q.CreatePenilaian(ctx, sqlc.CreatePenilaianParams{
		ID:               uuid.New(),
		PertemuanSiswaID: n.PertemuanSiswaID,
		TutorID:          n.TutorID,
	})
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("buat penilaian: %w", err)
	}

	ada, err = q.GetPenilaianSiswaTutor(ctx, kunci)
	if err != nil {
		return uuid.Nil, fmt.Errorf("ambil penilaian: %w", err)
	}
	if ada.Status == sqlc.StatusDokumenEnumFinal {
		return uuid.Nil, ErrPenilaianFinal
	}
	return ada.ID, nil
}

func (r *Repository) GetPenilaianPertemuan(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID) ([]SiswaPenilaian, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("mulai transaksi list penilaian: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	ada, err := q.PertemuanAdaUntukPenilaian(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("cek pertemuan: %w", err)
	}
	if !ada {
		return nil, ErrPertemuanTidakDitemukan
	}

	if !a.IsOwner {
		terdaftar, err := q.TutorTerdaftarPertemuan(ctx, sqlc.TutorTerdaftarPertemuanParams{
			PertemuanID: pertemuanID,
			TutorID:     a.UserID,
		})
		if err != nil {
			return nil, fmt.Errorf("cek tutor pertemuan: %w", err)
		}
		if !terdaftar {
			return nil, ErrBukanTutorPertemuan
		}
	}

	list, err := bacaPenilaian(ctx, q, pertemuanID, nil)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit list penilaian: %w", err)
	}
	return list, nil
}

func bacaPenilaian(ctx context.Context, q *sqlc.Queries, pertemuanID uuid.UUID, pertemuanSiswaID *uuid.UUID) ([]SiswaPenilaian, error) {
	siswaRows, err := q.ListSiswaPenilaianPertemuan(ctx, sqlc.ListSiswaPenilaianPertemuanParams{
		PertemuanID:      pertemuanID,
		PertemuanSiswaID: pertemuanSiswaID,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	penilaianRows, err := q.ListPenilaianPertemuan(ctx, sqlc.ListPenilaianPertemuanParams{
		PertemuanID:      pertemuanID,
		PertemuanSiswaID: pertemuanSiswaID,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil penilaian pertemuan: %w", err)
	}
	komponenRows, err := q.ListKomponenPenilaianPertemuan(ctx, sqlc.ListKomponenPenilaianPertemuanParams{
		PertemuanID:      pertemuanID,
		PertemuanSiswaID: pertemuanSiswaID,
	})
	if err != nil {
		return nil, fmt.Errorf("ambil komponen penilaian: %w", err)
	}
	return susunPenilaian(siswaRows, penilaianRows, komponenRows), nil
}

func susunPenilaian(siswaRows []sqlc.ListSiswaPenilaianPertemuanRow, penilaianRows []sqlc.ListPenilaianPertemuanRow, komponenRows []sqlc.ListKomponenPenilaianPertemuanRow) []SiswaPenilaian {
	komponen := make(map[uuid.UUID][]KomponenPenilaian, len(penilaianRows))
	for _, k := range komponenRows {
		komponen[k.PenilaianID] = append(komponen[k.PenilaianID], KomponenPenilaian{
			ID:           k.ID,
			PenilaianID:  k.PenilaianID,
			Urutan:       k.Urutan,
			MateriID:     k.MateriID,
			TopikMateri:  k.TopikMateri,
			Komponen:     k.Komponen,
			CapaianSiswa: k.CapaianSiswa,
			Nilai:        k.Nilai,
		})
	}

	penilaian := make(map[uuid.UUID][]PenilaianSiswa, len(siswaRows))
	for _, p := range penilaianRows {
		k := komponen[p.ID]
		if k == nil {
			k = []KomponenPenilaian{}
		}
		penilaian[p.PertemuanSiswaID] = append(penilaian[p.PertemuanSiswaID], PenilaianSiswa{
			PenilaianID:  p.ID,
			TutorID:      p.TutorID,
			NamaTutor:    p.Nama,
			CatatanTutor: p.CatatanTutor,
			Status:       string(p.Status),
			Komponen:     k,
		})
	}

	list := make([]SiswaPenilaian, 0, len(siswaRows))
	for _, s := range siswaRows {
		p := penilaian[s.ID]
		if p == nil {
			p = []PenilaianSiswa{}
		}
		list = append(list, SiswaPenilaian{
			PertemuanSiswaID: s.ID,
			SiswaID:          s.SiswaID,
			NamaSiswa:        s.NamaSiswa,
			Kehadiran:        s.IsHadir,
			DurasiTambahan:   s.DurasiTambahan,
			Penilaian:        p,
		})
	}
	return list
}

func (r *Repository) UbahKomponenPenilaian(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, ids []uuid.UUID) (PenilaianSiswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return PenilaianSiswa{}, fmt.Errorf("mulai transaksi ubah komponen penilaian: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	if _, err := kunciPenilaianDraft(ctx, q, a, penilaianID); err != nil {
		return PenilaianSiswa{}, err
	}

	existing, err := q.ListKomponenIDPenilaian(ctx, penilaianID)
	if err != nil {
		return PenilaianSiswa{}, fmt.Errorf("ambil komponen penilaian: %w", err)
	}
	milik := make(map[uuid.UUID]struct{}, len(existing))
	for _, id := range existing {
		milik[id] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := milik[id]; !ok {
			return PenilaianSiswa{}, &KomponenTidakValid{ID: id}
		}
	}

	if err := q.HapusKomponenSelain(ctx, sqlc.HapusKomponenSelainParams{
		PenilaianID: penilaianID,
		KeepIds:     ids,
	}); err != nil {
		return PenilaianSiswa{}, fmt.Errorf("hapus komponen penilaian: %w", err)
	}
	if err := q.NegasiUrutanKomponen(ctx, penilaianID); err != nil {
		return PenilaianSiswa{}, fmt.Errorf("geser urutan komponen penilaian: %w", err)
	}
	rows, err := q.UpdateUrutanKomponen(ctx, sqlc.UpdateUrutanKomponenParams{
		PenilaianID: penilaianID,
		Ids:         ids,
	})
	if err != nil {
		return PenilaianSiswa{}, fmt.Errorf("perbarui urutan komponen penilaian: %w", err)
	}
	if rows != int64(len(ids)) {
		return PenilaianSiswa{}, fmt.Errorf("perbarui urutan komponen penilaian: %d dari %d baris", rows, len(ids))
	}

	hasil, err := ambilPenilaianSiswa(ctx, q, penilaianID)
	if err != nil {
		return PenilaianSiswa{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return PenilaianSiswa{}, fmt.Errorf("commit ubah komponen penilaian: %w", err)
	}
	return hasil, nil
}

func kunciPenilaianDraft(ctx context.Context, q *sqlc.Queries, a auth.Actor, penilaianID uuid.UUID) (sqlc.GetPenilaianUntukUbahRow, error) {
	info, err := q.GetPenilaianUntukUbah(ctx, penilaianID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPenilaianTidakDitemukan
	}
	if err != nil {
		return sqlc.GetPenilaianUntukUbahRow{}, fmt.Errorf("ambil penilaian: %w", err)
	}
	if info.TutorID != a.UserID {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrBukanPemilikPenilaian
	}

	statusPertemuan, err := q.LockPertemuanUntukPenilaian(ctx, info.PertemuanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPenilaianTidakDitemukan
	}
	if err != nil {
		return sqlc.GetPenilaianUntukUbahRow{}, fmt.Errorf("kunci pertemuan: %w", err)
	}
	if statusPertemuan == sqlc.StatusPertemuanEnumBatal {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPertemuanBatal
	}
	if statusPertemuan == sqlc.StatusPertemuanEnumSelesai {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPertemuanSelesai
	}

	status, err := q.LockPenilaian(ctx, penilaianID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPenilaianTidakDitemukan
	}
	if err != nil {
		return sqlc.GetPenilaianUntukUbahRow{}, fmt.Errorf("kunci penilaian: %w", err)
	}
	if status == sqlc.StatusDokumenEnumFinal {
		return sqlc.GetPenilaianUntukUbahRow{}, ErrPenilaianFinal
	}
	return info, nil
}

func (r *Repository) SimpanPenilaianSiswa(ctx context.Context, a auth.Actor, penilaianID uuid.UUID, isi IsiPenilaian) (SiswaPenilaian, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return SiswaPenilaian{}, fmt.Errorf("mulai transaksi simpan penilaian siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	info, err := kunciPenilaianDraft(ctx, q, a, penilaianID)
	if err != nil {
		return SiswaPenilaian{}, err
	}

	kehadiran, err := q.GetKehadiranUntukPenilaian(ctx, info.PertemuanSiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return SiswaPenilaian{}, ErrPenilaianTidakDitemukan
	}
	if err != nil {
		return SiswaPenilaian{}, fmt.Errorf("ambil kehadiran siswa: %w", err)
	}
	if !kehadiran.AbsensiAt.Valid {
		return SiswaPenilaian{}, ErrBelumAbsensi
	}
	if !kehadiran.IsHadir {
		return SiswaPenilaian{}, ErrSiswaTidakHadir
	}

	existing, err := q.ListKomponenIDPenilaian(ctx, penilaianID)
	if err != nil {
		return SiswaPenilaian{}, fmt.Errorf("ambil komponen penilaian: %w", err)
	}
	milik := make(map[uuid.UUID]struct{}, len(existing))
	for _, id := range existing {
		milik[id] = struct{}{}
	}
	for _, k := range isi.Komponen {
		if _, ok := milik[k.ID]; !ok {
			return SiswaPenilaian{}, &KomponenTidakValid{ID: k.ID}
		}
	}
	if len(isi.Komponen) < len(existing) {
		return SiswaPenilaian{}, &KomponenTidakLengkap{Kurang: len(existing) - len(isi.Komponen)}
	}

	params := sqlc.IsiKomponenPenilaianParams{
		PenilaianID: penilaianID,
		Ids:         make([]uuid.UUID, 0, len(isi.Komponen)),
		Capaian:     make([]string, 0, len(isi.Komponen)),
		Nilai:       make([]int16, 0, len(isi.Komponen)),
	}
	for _, k := range isi.Komponen {
		capaian := ""
		if k.CapaianSiswa != nil {
			capaian = *k.CapaianSiswa
		}
		nilai := int16(-1)
		if k.Nilai != nil {
			nilai = *k.Nilai
		}
		params.Ids = append(params.Ids, k.ID)
		params.Capaian = append(params.Capaian, capaian)
		params.Nilai = append(params.Nilai, nilai)
	}
	rows, err := q.IsiKomponenPenilaian(ctx, params)
	if err != nil {
		return SiswaPenilaian{}, fmt.Errorf("isi komponen penilaian: %w", err)
	}
	if rows != int64(len(isi.Komponen)) {
		return SiswaPenilaian{}, fmt.Errorf("isi komponen penilaian: %d dari %d baris", rows, len(isi.Komponen))
	}

	if err := q.SimpanCatatanPenilaian(ctx, sqlc.SimpanCatatanPenilaianParams{
		CatatanTutor: isi.CatatanTutor,
		ID:           penilaianID,
	}); err != nil {
		return SiswaPenilaian{}, fmt.Errorf("simpan catatan penilaian: %w", err)
	}

	list, err := bacaPenilaian(ctx, q, info.PertemuanID, &info.PertemuanSiswaID)
	if err != nil {
		return SiswaPenilaian{}, err
	}
	if len(list) != 1 {
		return SiswaPenilaian{}, fmt.Errorf("baca penilaian siswa: %d baris", len(list))
	}

	if err := tx.Commit(ctx); err != nil {
		return SiswaPenilaian{}, fmt.Errorf("commit simpan penilaian siswa: %w", err)
	}
	return list[0], nil
}

func (r *Repository) SimpanKehadiran(ctx context.Context, a auth.Actor, pertemuanID uuid.UUID, list []KehadiranSiswa) (KehadiranTersimpan, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("mulai transaksi simpan kehadiran: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	pertemuan, err := q.LockPertemuanUntukIsiPenilaian(ctx, pertemuanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return KehadiranTersimpan{}, ErrPertemuanTidakDitemukan
	}
	if err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("kunci pertemuan: %w", err)
	}

	tutorTerdaftar, err := q.TutorTerdaftarPertemuan(ctx, sqlc.TutorTerdaftarPertemuanParams{
		PertemuanID: pertemuanID,
		TutorID:     a.UserID,
	})
	if err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("cek tutor pertemuan: %w", err)
	}
	if !tutorTerdaftar {
		return KehadiranTersimpan{}, ErrBukanTutorPertemuan
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumBatal {
		return KehadiranTersimpan{}, ErrPertemuanBatal
	}
	if pertemuan.Status == sqlc.StatusPertemuanEnumSelesai {
		return KehadiranTersimpan{}, ErrPertemuanSelesai
	}
	mulaiMenit := int(pertemuan.JamMulai.Microseconds / 60_000_000)
	if err := cekSudahMulai(pertemuan.Tanggal.Time, mulaiMenit, time.Now()); err != nil {
		return KehadiranTersimpan{}, err
	}

	rows, err := q.ListSiswaUntukAbsensi(ctx, pertemuanID)
	if err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	ubah, err := susunUbahKehadiran(pertemuanID, rows, list)
	if err != nil {
		return KehadiranTersimpan{}, err
	}

	if len(ubah.Ids) > 0 {
		n, err := q.UbahKehadiranSiswaPertemuan(ctx, ubah)
		if err != nil {
			return KehadiranTersimpan{}, fmt.Errorf("ubah kehadiran siswa: %w", err)
		}
		if n != int64(len(ubah.Ids)) {
			return KehadiranTersimpan{}, fmt.Errorf("ubah kehadiran siswa: %d dari %d baris", n, len(ubah.Ids))
		}
		if err := q.HitungRingkasanPertemuan(ctx, pertemuanID); err != nil {
			return KehadiranTersimpan{}, fmt.Errorf("hitung ringkasan pertemuan: %w", err)
		}
	}

	if err := q.TandaiAbsensiPertemuan(ctx, pertemuanID); err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("tandai absensi pertemuan: %w", err)
	}

	hasil, err := bacaPenilaian(ctx, q, pertemuanID, nil)
	if err != nil {
		return KehadiranTersimpan{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return KehadiranTersimpan{}, fmt.Errorf("commit simpan kehadiran: %w", err)
	}
	return KehadiranTersimpan{
		Siswa:       hasil,
		NamaMapel:   pertemuan.NamaMapel,
		Tanggal:     pertemuan.Tanggal.Time,
		MulaiMenit:  mulaiMenit,
		PertamaKali: !pertemuan.AbsensiAt.Valid,
		Perubahan:   susunPerubahanKehadiran(rows, list),
	}, nil
}

func cekSudahMulai(tanggal time.Time, mulaiMenit int, sekarang time.Time) error {
	mulai := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, mulaiMenit, 0, 0, zonaWIB)
	if sekarang.Before(mulai) {
		return &SesiBelumMulai{Tanggal: tanggal.Format("2006-01-02"), JamMulai: formatJam(mulaiMenit)}
	}
	return nil
}

func susunPerubahanKehadiran(rows []sqlc.ListSiswaUntukAbsensiRow, list []KehadiranSiswa) []PerubahanKehadiran {
	diminta := make(map[uuid.UUID]KehadiranSiswa, len(list))
	for _, k := range list {
		diminta[k.SiswaID] = k
	}

	perubahan := make([]PerubahanKehadiran, 0, len(rows))
	for _, row := range rows {
		k := diminta[row.SiswaID]
		baru := IsiKehadiran{Hadir: k.Hadir, DurasiTambahan: k.DurasiTambahan}
		if k.Hadir || !row.IsHadir {
			baru.BiayaTambahan = row.BiayaTambahan
		}
		perubahan = append(perubahan, PerubahanKehadiran{
			NamaSiswa: row.NamaSiswa,
			Lama:      IsiKehadiran{Hadir: row.IsHadir, DurasiTambahan: row.DurasiTambahan, BiayaTambahan: row.BiayaTambahan},
			Baru:      baru,
		})
	}
	return perubahan
}

func susunUbahKehadiran(pertemuanID uuid.UUID, rows []sqlc.ListSiswaUntukAbsensiRow, list []KehadiranSiswa) (sqlc.UbahKehadiranSiswaPertemuanParams, error) {
	terdaftar := make(map[uuid.UUID]struct{}, len(rows))
	for _, row := range rows {
		terdaftar[row.SiswaID] = struct{}{}
	}
	diminta := make(map[uuid.UUID]KehadiranSiswa, len(list))
	for _, k := range list {
		if _, ok := terdaftar[k.SiswaID]; !ok {
			return sqlc.UbahKehadiranSiswaPertemuanParams{}, &SiswaTidakTerdaftar{ID: k.SiswaID}
		}
		diminta[k.SiswaID] = k
	}
	if len(list) < len(rows) {
		return sqlc.UbahKehadiranSiswaPertemuanParams{}, &SiswaKurang{Kurang: len(rows) - len(list)}
	}

	ubah := sqlc.UbahKehadiranSiswaPertemuanParams{
		PertemuanID:    pertemuanID,
		Ids:            make([]uuid.UUID, 0, len(rows)),
		Hadir:          make([]bool, 0, len(rows)),
		DurasiTambahan: make([]int16, 0, len(rows)),
	}
	for _, row := range rows {
		baru := diminta[row.SiswaID]
		if baru.Hadir == row.IsHadir && baru.DurasiTambahan == row.DurasiTambahan {
			continue
		}
		if baru.Hadir != row.IsHadir && row.SudahDitagih {
			return sqlc.UbahKehadiranSiswaPertemuanParams{}, &SiswaSudahDitagih{Nama: row.NamaSiswa}
		}
		if baru.Hadir != row.IsHadir && row.SudahDinilai {
			return sqlc.UbahKehadiranSiswaPertemuanParams{}, &SiswaSudahDinilai{Nama: row.NamaSiswa}
		}
		ubah.Ids = append(ubah.Ids, row.ID)
		ubah.Hadir = append(ubah.Hadir, baru.Hadir)
		ubah.DurasiTambahan = append(ubah.DurasiTambahan, baru.DurasiTambahan)
	}
	return ubah, nil
}

func ambilPenilaianSiswa(ctx context.Context, q *sqlc.Queries, penilaianID uuid.UUID) (PenilaianSiswa, error) {
	ringkas, err := q.GetPenilaianRingkas(ctx, penilaianID)
	if err != nil {
		return PenilaianSiswa{}, fmt.Errorf("ambil penilaian: %w", err)
	}
	komponenRows, err := q.ListKomponenPenilaian(ctx, penilaianID)
	if err != nil {
		return PenilaianSiswa{}, fmt.Errorf("ambil komponen penilaian: %w", err)
	}

	komponen := make([]KomponenPenilaian, 0, len(komponenRows))
	for _, k := range komponenRows {
		komponen = append(komponen, KomponenPenilaian{
			ID:           k.ID,
			PenilaianID:  k.PenilaianID,
			Urutan:       k.Urutan,
			MateriID:     k.MateriID,
			TopikMateri:  k.TopikMateri,
			Komponen:     k.Komponen,
			CapaianSiswa: k.CapaianSiswa,
			Nilai:        k.Nilai,
		})
	}
	return PenilaianSiswa{
		PenilaianID:  ringkas.ID,
		TutorID:      ringkas.TutorID,
		NamaTutor:    ringkas.Nama,
		CatatanTutor: ringkas.CatatanTutor,
		Status:       string(ringkas.Status),
		Komponen:     komponen,
	}, nil
}

func (r *Repository) GetPenilaianSiswa(ctx context.Context, siswaID uuid.UUID, f PenilaianSiswaFilter) ([]PertemuanPenilaianSiswa, int64, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, fmt.Errorf("mulai transaksi list penilaian siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	ada, err := q.SiswaAdaUntukPenilaian(ctx, siswaID)
	if err != nil {
		return nil, 0, fmt.Errorf("cek siswa: %w", err)
	}
	if !ada {
		return nil, 0, ErrSiswaTidakDitemukan
	}

	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	total, err := q.CountPertemuanPenilaianSiswa(ctx, sqlc.CountPertemuanPenilaianSiswaParams{
		SiswaID:       siswaID,
		MapelID:       f.MapelID,
		TanggalDari:   dari,
		TanggalSampai: sampai,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung pertemuan penilaian siswa: %w", err)
	}

	pertemuanRows, err := q.ListPertemuanPenilaianSiswa(ctx, sqlc.ListPertemuanPenilaianSiswaParams{
		SiswaID:       siswaID,
		MapelID:       f.MapelID,
		TanggalDari:   dari,
		TanggalSampai: sampai,
		UrutanAsc:     f.UrutanAsc,
		Lim:           f.Paging.Limit(),
		Off:           f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pertemuan penilaian siswa: %w", err)
	}

	var penilaianRows []sqlc.ListHasilPenilaianSiswaRow
	var komponenRows []sqlc.ListKomponenHasilPenilaianSiswaRow
	if len(pertemuanRows) > 0 {
		ids := make([]uuid.UUID, 0, len(pertemuanRows))
		for _, row := range pertemuanRows {
			ids = append(ids, row.ID)
		}

		penilaianRows, err = q.ListHasilPenilaianSiswa(ctx, ids)
		if err != nil {
			return nil, 0, fmt.Errorf("ambil hasil penilaian siswa: %w", err)
		}
		komponenRows, err = q.ListKomponenHasilPenilaianSiswa(ctx, ids)
		if err != nil {
			return nil, 0, fmt.Errorf("ambil komponen hasil penilaian siswa: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit list penilaian siswa: %w", err)
	}
	return susunHasilPenilaian(pertemuanRows, penilaianRows, komponenRows), total, nil
}

func susunHasilPenilaian(pertemuanRows []sqlc.ListPertemuanPenilaianSiswaRow, penilaianRows []sqlc.ListHasilPenilaianSiswaRow, komponenRows []sqlc.ListKomponenHasilPenilaianSiswaRow) []PertemuanPenilaianSiswa {
	materi := make(map[uuid.UUID][]MateriPenilaian, len(penilaianRows))
	for _, k := range komponenRows {
		list := materi[k.PenilaianID]
		if n := len(list); n == 0 || list[n-1].MateriID != k.MateriID {
			list = append(list, MateriPenilaian{
				MateriID: k.MateriID,
				Topik:    k.Topik,
				Komponen: []HasilKomponen{},
			})
		}
		akhir := &list[len(list)-1]
		akhir.Komponen = append(akhir.Komponen, HasilKomponen{
			KomponenID:   k.ID,
			Urutan:       k.Urutan,
			Komponen:     k.Komponen,
			CapaianSiswa: k.CapaianSiswa,
			Nilai:        k.Nilai,
		})
		materi[k.PenilaianID] = list
	}

	penilaian := make(map[uuid.UUID][]HasilPenilaian, len(pertemuanRows))
	for _, p := range penilaianRows {
		m := materi[p.ID]
		if m == nil {
			m = []MateriPenilaian{}
		}
		penilaian[p.PertemuanSiswaID] = append(penilaian[p.PertemuanSiswaID], HasilPenilaian{
			PenilaianID:  p.ID,
			TutorID:      p.TutorID,
			NamaTutor:    p.Nama,
			CatatanTutor: p.CatatanTutor,
			CreatedAt:    p.CreatedAt.Time,
			UpdatedAt:    p.UpdatedAt.Time,
			Materi:       m,
		})
	}

	list := make([]PertemuanPenilaianSiswa, 0, len(pertemuanRows))
	for _, row := range pertemuanRows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		p := penilaian[row.ID]
		if p == nil {
			p = []HasilPenilaian{}
		}
		list = append(list, PertemuanPenilaianSiswa{
			PertemuanSiswaID: row.ID,
			PertemuanID:      row.PertemuanID,
			Tanggal:          row.Tanggal.Time.Format("2006-01-02"),
			JamMulai:         formatJam(mulai),
			JamSelesai:       formatJam(mulai + int(row.DurasiMenit)),
			MapelID:          row.MapelID,
			NamaMapel:        row.NamaMapel,
			SudahDilaporkan:  row.SudahDilaporkan,
			Penilaian:        p,
		})
	}
	return list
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
