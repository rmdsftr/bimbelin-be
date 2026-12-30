package siswa

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) CreateSiswa(ctx context.Context, s NewSiswa) (Siswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Siswa{}, fmt.Errorf("mulai transaksi simpan siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	rentang, err := q.GetRentangKelasJenjang(ctx, s.JenjangID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrJenjangTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("ambil rentang kelas jenjang: %w", err)
	}
	if err := cekRentangKelas(rentang, s.Kelas); err != nil {
		return Siswa{}, err
	}

	row, err := q.CreateSiswa(ctx, sqlc.CreateSiswaParams{
		ID:        uuid.New(),
		Nisn:      s.NISN,
		NamaSiswa: s.NamaSiswa,
		Nickname:  s.Nickname,
		JenjangID: s.JenjangID,
		Kelas:     s.Kelas,
		Sekolah:   s.Sekolah,
		NamaWali:  s.NamaWali,
		NoHpWali:  s.NoHpWali,
		EmailWali: s.EmailWali,
		Alamat:    s.Alamat,
		Catatan:   s.Catatan,
	})
	if e := konstrainSiswa(err); e != nil {
		return Siswa{}, e
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("simpan siswa baru: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Siswa{}, fmt.Errorf("commit simpan siswa: %w", err)
	}
	return toSiswa(sqlc.GetSiswaRow(row)), nil
}

func (r *Repository) UpdateSiswa(ctx context.Context, u UpdateSiswa) (Siswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Siswa{}, fmt.Errorf("mulai transaksi ubah siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	lama, err := q.LockSiswaUntukUbah(ctx, u.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("kunci siswa: %w", err)
	}

	if u.SetJenjang || u.SetKelas {
		jenjangID, kelas := lama.JenjangID, lama.Kelas
		if u.SetJenjang {
			jenjangID = u.JenjangID
		}
		if u.SetKelas {
			kelas = u.Kelas
		}

		rentang, err := q.GetRentangKelasJenjang(ctx, jenjangID)
		if errors.Is(err, pgx.ErrNoRows) {
			return Siswa{}, ErrJenjangTidakDitemukan
		}
		if err != nil {
			return Siswa{}, fmt.Errorf("ambil rentang kelas jenjang: %w", err)
		}
		if err := cekRentangKelas(rentang, kelas); err != nil {
			return Siswa{}, err
		}
	}

	row, err := q.UpdateSiswa(ctx, sqlc.UpdateSiswaParams{
		SetNisn:      u.SetNISN,
		Nisn:         u.NISN,
		SetNamaSiswa: u.SetNamaSiswa,
		NamaSiswa:    u.NamaSiswa,
		SetNickname:  u.SetNickname,
		Nickname:     u.Nickname,
		SetJenjang:   u.SetJenjang,
		JenjangID:    u.JenjangID,
		SetKelas:     u.SetKelas,
		Kelas:        u.Kelas,
		SetSekolah:   u.SetSekolah,
		Sekolah:      u.Sekolah,
		SetNamaWali:  u.SetNamaWali,
		NamaWali:     u.NamaWali,
		SetNoHpWali:  u.SetNoHpWali,
		NoHpWali:     u.NoHpWali,
		SetEmailWali: u.SetEmailWali,
		EmailWali:    u.EmailWali,
		SetAlamat:    u.SetAlamat,
		Alamat:       u.Alamat,
		SetCatatan:   u.SetCatatan,
		Catatan:      u.Catatan,
		ID:           u.ID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakDitemukan
	}
	if e := konstrainSiswa(err); e != nil {
		return Siswa{}, e
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("ubah siswa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Siswa{}, fmt.Errorf("commit ubah siswa: %w", err)
	}
	return toSiswa(sqlc.GetSiswaRow(row)), nil
}

func (r *Repository) UbahStatusSiswa(ctx context.Context, id uuid.UUID, aktif bool) (Siswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Siswa{}, fmt.Errorf("mulai transaksi ubah status siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktifSekarang, err := q.LockStatusSiswa(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("kunci siswa: %w", err)
	}

	if aktifSekarang != aktif {
		if !aktif {
			p, err := q.PertemuanTerjadwalSiswa(ctx, id)
			if err == nil {
				return Siswa{}, &SiswaMasihTerjadwal{
					NamaMapel: p.NamaMapel,
					Tanggal:   p.Tanggal.Time.Format("2006-01-02"),
				}
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return Siswa{}, fmt.Errorf("cek pertemuan terjadwal siswa: %w", err)
			}
		}

		if err := q.UbahStatusSiswa(ctx, sqlc.UbahStatusSiswaParams{IsActive: aktif, ID: id}); err != nil {
			return Siswa{}, fmt.Errorf("ubah status siswa: %w", err)
		}
	}

	row, err := q.GetSiswa(ctx, id)
	if err != nil {
		return Siswa{}, fmt.Errorf("ambil detail siswa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Siswa{}, fmt.Errorf("commit ubah status siswa: %w", err)
	}
	return toSiswa(row), nil
}

func (r *Repository) DeleteSiswa(ctx context.Context, id uuid.UUID) error {
	rows, err := r.q.DeleteSiswa(ctx, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return ErrSiswaDipakai
	}
	if err != nil {
		return fmt.Errorf("hapus siswa: %w", err)
	}
	if rows == 0 {
		return ErrSiswaTidakDitemukan
	}
	return nil
}

func cekRentangKelas(rentang sqlc.GetRentangKelasJenjangRow, kelas int16) error {
	if rentang.KelasMin != nil && rentang.KelasMax != nil && (kelas < *rentang.KelasMin || kelas > *rentang.KelasMax) {
		return &KelasDiLuarRentang{
			NamaJenjang: rentang.NamaJenjang,
			Min:         *rentang.KelasMin,
			Max:         *rentang.KelasMax,
		}
	}
	return nil
}

func konstrainSiswa(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return nil
	}
	if pgErr.Code == "23505" && pgErr.ConstraintName == "siswa_nisn_key" {
		return ErrNISNSudahTerdaftar
	}
	if pgErr.Code == "23503" && pgErr.ConstraintName == "siswa_jenjang_id_fkey" {
		return ErrJenjangTidakDitemukan
	}
	return nil
}

func (r *Repository) GetSiswa(ctx context.Context, id uuid.UUID) (Siswa, error) {
	row, err := r.q.GetSiswa(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("ambil detail siswa: %w", err)
	}
	return toSiswa(row), nil
}

func toSiswa(row sqlc.GetSiswaRow) Siswa {
	return Siswa{
		ID:          row.ID,
		NISN:        row.Nisn,
		NamaSiswa:   row.NamaSiswa,
		Nickname:    row.Nickname,
		JenjangID:   row.JenjangID,
		NamaJenjang: row.NamaJenjang,
		Kelas:       row.Kelas,
		Sekolah:     row.Sekolah,
		NamaWali:    row.NamaWali,
		NoHpWali:    row.NoHpWali,
		EmailWali:   row.EmailWali,
		Alamat:      row.Alamat,
		Catatan:     row.Catatan,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

func (r *Repository) ListSekolah(ctx context.Context, search *string) ([]string, error) {
	list, err := r.q.ListSekolah(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar sekolah: %w", err)
	}
	return list, nil
}

func (r *Repository) GetListSiswa(ctx context.Context, f SiswaFilter) ([]SiswaListItem, int64, error) {
	rows, err := r.q.ListSiswa(ctx, sqlc.ListSiswaParams{
		Search:   f.Search,
		IsActive: f.IsActive,
		Jenjang:  f.Jenjang,
		Lim:      f.Paging.Limit(),
		Off:      f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar siswa: %w", err)
	}

	total, err := r.q.CountSiswa(ctx, sqlc.CountSiswaParams{
		Search:   f.Search,
		IsActive: f.IsActive,
		Jenjang:  f.Jenjang,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung siswa: %w", err)
	}

	list := make([]SiswaListItem, 0, len(rows))
	for _, row := range rows {
		status := "nonaktif"
		if row.IsActive {
			status = "aktif"
		}
		list = append(list, SiswaListItem{
			ID:          row.ID,
			NamaSiswa:   row.NamaSiswa,
			NamaJenjang: row.NamaJenjang,
			Kelas:       row.Kelas,
			Sekolah:     row.Sekolah,
			Status:      status,
		})
	}
	return list, total, nil
}

func (r *Repository) GetRingkasan(ctx context.Context) (RingkasanSiswa, error) {
	row, err := r.q.RingkasanSiswa(ctx)
	if err != nil {
		return RingkasanSiswa{}, fmt.Errorf("ambil ringkasan siswa: %w", err)
	}
	return RingkasanSiswa{
		TotalSiswa:      row.TotalSiswa,
		TotalSiswaAktif: row.TotalSiswaAktif,
		TotalSekolah:    row.TotalSekolah,
	}, nil
}

func (r *Repository) CreateTarif(ctx context.Context, t NewTarif) (TarifSiswa, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return TarifSiswa{}, fmt.Errorf("mulai transaksi simpan tarif siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, t.MapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TarifSiswa{}, ErrMapelTidakDitemukan
	}
	if err != nil {
		return TarifSiswa{}, fmt.Errorf("cek mapel: %w", err)
	}
	if !aktif {
		return TarifSiswa{}, ErrMapelNonaktif
	}

	siswa, err := q.GetSiswaUntukTarif(ctx, t.SiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TarifSiswa{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return TarifSiswa{}, fmt.Errorf("ambil siswa: %w", err)
	}
	if !siswa.IsActive {
		return TarifSiswa{}, ErrSiswaNonaktif
	}
	if siswa.JenjangID != t.JenjangID {
		return TarifSiswa{}, ErrJenjangTidakSesuai
	}

	row, err := q.CreateTarifSiswa(ctx, sqlc.CreateTarifSiswaParams{
		ID:        uuid.New(),
		SiswaID:   t.SiswaID,
		JenjangID: t.JenjangID,
		MapelID:   t.MapelID,
		Tarif:     t.Tarif,
		Catatan:   t.Catatan,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "tarif_siswa_siswa_id_jenjang_id_mapel_id_key" {
			return TarifSiswa{}, ErrTarifSudahAda
		}
		if pgErr.Code == "23503" {
			switch pgErr.ConstraintName {
			case "tarif_siswa_siswa_id_fkey":
				return TarifSiswa{}, ErrSiswaTidakDitemukan
			case "tarif_siswa_jenjang_id_fkey":
				return TarifSiswa{}, ErrJenjangTidakDitemukan
			case "tarif_siswa_mapel_id_fkey":
				return TarifSiswa{}, ErrMapelTidakDitemukan
			}
		}
	}
	if err != nil {
		return TarifSiswa{}, fmt.Errorf("simpan tarif siswa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return TarifSiswa{}, fmt.Errorf("commit simpan tarif siswa: %w", err)
	}
	return TarifSiswa{
		ID:          row.ID,
		SiswaID:     row.SiswaID,
		JenjangID:   row.JenjangID,
		NamaJenjang: row.NamaJenjang,
		MapelID:     row.MapelID,
		NamaMapel:   row.NamaMapel,
		Tarif:       row.Tarif,
		Catatan:     row.Catatan,
	}, nil
}

func (r *Repository) ListTarif(ctx context.Context, siswaID uuid.UUID) ([]TarifSiswaItem, error) {
	rows, err := r.q.ListTarifSiswa(ctx, siswaID)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar tarif siswa: %w", err)
	}

	if len(rows) == 0 {
		ada, err := r.q.SiswaAda(ctx, siswaID)
		if err != nil {
			return nil, fmt.Errorf("cek siswa: %w", err)
		}
		if !ada {
			return nil, ErrSiswaTidakDitemukan
		}
	}

	tutorRows, err := r.q.ListTutorSiswa(ctx, siswaID)
	if err != nil {
		return nil, fmt.Errorf("ambil tutor siswa: %w", err)
	}
	tutor := make(map[int64][]TutorSiswa, len(rows))
	for _, row := range tutorRows {
		tutor[row.MapelID] = append(tutor[row.MapelID], TutorSiswa{TutorID: row.ID, NamaTutor: row.Nama})
	}

	list := make([]TarifSiswaItem, 0, len(rows))
	for _, row := range rows {
		t := tutor[row.MapelID]
		if t == nil {
			t = []TutorSiswa{}
		}
		list = append(list, TarifSiswaItem{
			ID:          row.ID,
			JenjangID:   row.JenjangID,
			NamaJenjang: row.NamaJenjang,
			MapelID:     row.MapelID,
			NamaMapel:   row.NamaMapel,
			Tarif:       row.Tarif,
			Catatan:     row.Catatan,
			Tutor:       t,
		})
	}
	return list, nil
}

func (r *Repository) GetTarif(ctx context.Context, id uuid.UUID) (DetailTarif, error) {
	row, err := r.q.GetTarifSiswa(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return DetailTarif{}, ErrTarifTidakDitemukan
	}
	if err != nil {
		return DetailTarif{}, fmt.Errorf("ambil tarif siswa: %w", err)
	}
	return DetailTarif{
		NamaSiswa:   row.NamaSiswa,
		NamaJenjang: row.NamaJenjang,
		NamaMapel:   row.NamaMapel,
		Tarif:       row.Tarif,
		Catatan:     row.Catatan,
	}, nil
}

func (r *Repository) UpdateTarif(ctx context.Context, t UpdateTarif) (TarifSiswa, error) {
	row, err := r.q.UpdateTarifSiswa(ctx, sqlc.UpdateTarifSiswaParams{
		SetTarif:   t.SetTarif,
		Tarif:      t.Tarif,
		SetCatatan: t.SetCatatan,
		Catatan:    t.Catatan,
		ID:         t.ID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return TarifSiswa{}, ErrTarifTidakDitemukan
	}
	if err != nil {
		return TarifSiswa{}, fmt.Errorf("ubah tarif siswa: %w", err)
	}
	return TarifSiswa{
		ID:          row.ID,
		SiswaID:     row.SiswaID,
		JenjangID:   row.JenjangID,
		NamaJenjang: row.NamaJenjang,
		MapelID:     row.MapelID,
		NamaMapel:   row.NamaMapel,
		Tarif:       row.Tarif,
		Catatan:     row.Catatan,
	}, nil
}

func (r *Repository) DeleteTarif(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus tarif siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	tarif, err := q.LockTarifSiswaSatuMapel(ctx, id)
	if err != nil {
		return fmt.Errorf("kunci tarif siswa: %w", err)
	}

	rows, err := q.DeleteTarifSiswa(ctx, id)
	if err != nil {
		return fmt.Errorf("hapus tarif siswa: %w", err)
	}
	if rows == 0 {
		return ErrTarifTidakDitemukan
	}

	if len(tarif) == 1 {
		err := q.DeleteTutorSiswaMapel(ctx, sqlc.DeleteTutorSiswaMapelParams{
			SiswaID: tarif[0].SiswaID,
			MapelID: tarif[0].MapelID,
		})
		if err != nil {
			return fmt.Errorf("hapus tutor siswa: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit hapus tarif siswa: %w", err)
	}
	return nil
}
