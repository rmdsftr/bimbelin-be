package tutoring

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"bimbelin/internal/helpers/pagination"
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

func (r *Repository) TambahTutorMapel(ctx context.Context, mapelID int64, ids []uuid.UUID) (PerubahanTutor, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("mulai transaksi tambah tutor mapel: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, mapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return PerubahanTutor{}, ErrMapelTidakDitemukan
	}
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("cek mapel: %w", err)
	}
	if !aktif {
		return PerubahanTutor{}, ErrMapelNonaktif
	}

	valid, err := q.ListTutorAktifByIDs(ctx, ids)
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("cek akun tutor: %w", err)
	}
	ada := make(map[uuid.UUID]struct{}, len(valid))
	for _, id := range valid {
		ada[id] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := ada[id]; !ok {
			return PerubahanTutor{}, &TutorTidakValid{ID: id}
		}
	}

	rows, err := q.TambahTutorMapel(ctx, sqlc.TambahTutorMapelParams{
		UserIds: ids,
		MapelID: mapelID,
	})
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("tambah tutor mapel: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return PerubahanTutor{}, fmt.Errorf("commit tambah tutor mapel: %w", err)
	}

	var p PerubahanTutor
	for _, row := range rows {
		p.NamaMapel = row.NamaMapel
		p.NamaTutor = append(p.NamaTutor, row.Nama)
	}
	return p, nil
}

func (r *Repository) GetListTutorMapel(ctx context.Context, f TutorMapelFilter) ([]MapelTutor, int64, error) {
	rows, err := r.q.ListMapelTutor(ctx, sqlc.ListMapelTutorParams{
		IsActive: f.IsActive,
		MapelID:  f.MapelID,
		Search:   f.Search,
		Lim:      f.Paging.Limit(),
		Off:      f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar mapel: %w", err)
	}

	total, err := r.q.CountMapelTutor(ctx, sqlc.CountMapelTutorParams{
		IsActive: f.IsActive,
		MapelID:  f.MapelID,
		Search:   f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung mapel: %w", err)
	}

	list := make([]MapelTutor, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	tutorRows, err := r.q.ListTutorByMapel(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil tutor mapel: %w", err)
	}
	tutorMapel := make(map[int64][]Tutor, len(rows))
	for _, p := range tutorRows {
		tutorMapel[p.MapelID] = append(tutorMapel[p.MapelID], Tutor{
			ID:        p.ID,
			NamaTutor: p.Nama,
		})
	}

	for _, row := range rows {
		tutors := tutorMapel[row.ID]
		if tutors == nil {
			tutors = []Tutor{}
		}
		list = append(list, MapelTutor{
			ID:         row.ID,
			NamaMapel:  row.NamaMapel,
			IsActive:   row.IsActive,
			TotalTutor: len(tutors),
			Tutors:     tutors,
		})
	}
	return list, total, nil
}

func (r *Repository) HapusTutorMapel(ctx context.Context, mapelID int64, userID uuid.UUID) (PerubahanTutor, error) {
	tutor, err := r.q.GetTutorMapelUntukHapus(ctx, sqlc.GetTutorMapelUntukHapusParams{
		MapelID: mapelID,
		UserID:  userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PerubahanTutor{}, ErrTutorTidakTerdaftar
	}
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("cek pertemuan tutor mapel: %w", err)
	}
	if tutor.SudahAdaPertemuan {
		return PerubahanTutor{}, ErrTutorSudahPunyaPertemuan
	}

	rows, err := r.q.HapusTutorMapel(ctx, sqlc.HapusTutorMapelParams{
		MapelID: mapelID,
		UserID:  userID,
	})
	if err != nil {
		return PerubahanTutor{}, fmt.Errorf("hapus tutor mapel: %w", err)
	}
	if rows == 0 {
		return PerubahanTutor{}, ErrTutorTidakTerdaftar
	}
	return PerubahanTutor{NamaMapel: tutor.NamaMapel, NamaTutor: []string{tutor.Nama}}, nil
}

func (r *Repository) TambahSiswaTutor(ctx context.Context, b SiswaTutorBaru) (PerubahanSiswaTutor, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("mulai transaksi tambah tutor siswa: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, b.MapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return PerubahanSiswaTutor{}, ErrMapelTidakDitemukan
	}
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("cek mapel: %w", err)
	}
	if !aktif {
		return PerubahanSiswaTutor{}, ErrMapelNonaktif
	}

	siswa, err := q.GetSiswaUntukTarif(ctx, b.SiswaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return PerubahanSiswaTutor{}, ErrSiswaTidakDitemukan
	}
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("ambil siswa: %w", err)
	}
	if !siswa.IsActive {
		return PerubahanSiswaTutor{}, ErrSiswaNonaktif
	}

	tarif, err := q.LockTarifUntukTutor(ctx, sqlc.LockTarifUntukTutorParams{
		SiswaID: b.SiswaID,
		MapelID: b.MapelID,
	})
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("cek tarif siswa: %w", err)
	}
	if len(tarif) == 0 {
		return PerubahanSiswaTutor{}, ErrSiswaTanpaTarif
	}

	if err := cekTutorPengajar(ctx, q, b); err != nil {
		return PerubahanSiswaTutor{}, err
	}

	rows, err := q.TambahSiswaTutor(ctx, sqlc.TambahSiswaTutorParams{
		SiswaID:  b.SiswaID,
		MapelID:  b.MapelID,
		TutorIds: b.TutorIDs,
	})
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("tambah tutor siswa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("commit tambah tutor siswa: %w", err)
	}

	var p PerubahanSiswaTutor
	for _, row := range rows {
		p.NamaSiswa = row.NamaSiswa
		p.NamaMapel = row.NamaMapel
		p.NamaTutor = append(p.NamaTutor, row.Nama)
	}
	return p, nil
}

func cekTutorPengajar(ctx context.Context, q *sqlc.Queries, b SiswaTutorBaru) error {
	rows, err := q.ListTutorUntukSiswa(ctx, sqlc.ListTutorUntukSiswaParams{
		MapelID: b.MapelID,
		Ids:     b.TutorIDs,
	})
	if err != nil {
		return fmt.Errorf("cek tutor mapel: %w", err)
	}

	pengajar := make(map[uuid.UUID]sqlc.ListTutorUntukSiswaRow, len(rows))
	for _, row := range rows {
		pengajar[row.ID] = row
	}
	for _, id := range b.TutorIDs {
		tutor, ok := pengajar[id]
		if !ok {
			return &TutorBukanPengajar{ID: id}
		}
		if !tutor.IsActive {
			return &TutorNonaktif{Nama: tutor.Nama}
		}
	}
	return nil
}

func (r *Repository) HapusSiswaTutor(ctx context.Context, siswaID uuid.UUID, mapelID int64, tutorID uuid.UUID) (PerubahanSiswaTutor, error) {
	row, err := r.q.HapusSiswaTutor(ctx, sqlc.HapusSiswaTutorParams{
		SiswaID: siswaID,
		MapelID: mapelID,
		TutorID: tutorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PerubahanSiswaTutor{}, ErrBukanTutorSiswa
	}
	if err != nil {
		return PerubahanSiswaTutor{}, fmt.Errorf("hapus tutor siswa: %w", err)
	}
	return PerubahanSiswaTutor{NamaSiswa: row.NamaSiswa, NamaMapel: row.NamaMapel, NamaTutor: []string{row.Nama}}, nil
}

func (r *Repository) GetListPertemuanTutor(ctx context.Context, f PertemuanTutorFilter) ([]PertemuanTutor, int64, error) {
	dari := tanggalOpsional(f.TanggalDari)
	sampai := tanggalOpsional(f.TanggalSampai)

	rows, err := r.q.ListPertemuanTutor(ctx, sqlc.ListPertemuanTutorParams{
		TutorID:       f.TutorID,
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
		return nil, 0, fmt.Errorf("ambil daftar pertemuan tutor: %w", err)
	}

	total, err := r.q.CountPertemuanTutor(ctx, sqlc.CountPertemuanTutorParams{
		TutorID:       f.TutorID,
		TanggalDari:   dari,
		TanggalSampai: sampai,
		Status:        f.Status,
		MapelID:       f.MapelID,
		Search:        f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung pertemuan tutor: %w", err)
	}

	list := make([]PertemuanTutor, 0, len(rows))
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
	tutor := make(map[uuid.UUID][]TutorPertemuan, len(rows))
	for _, row := range tutorRows {
		tutor[row.PertemuanID] = append(tutor[row.PertemuanID], TutorPertemuan{TutorID: row.ID, NamaTutor: row.Nama})
	}

	siswaRows, err := r.q.ListSiswaByPertemuan(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil siswa pertemuan: %w", err)
	}
	siswa := make(map[uuid.UUID][]SiswaPertemuan, len(rows))
	for _, row := range siswaRows {
		siswa[row.PertemuanID] = append(siswa[row.PertemuanID], SiswaPertemuan{SiswaID: row.ID, NamaSiswa: row.NamaSiswa})
	}

	for _, row := range rows {
		mulai := int(row.JamMulai.Microseconds / 60_000_000)
		lokasi := ""
		if row.Lokasi != nil {
			lokasi = *row.Lokasi
		}
		t := tutor[row.ID]
		if t == nil {
			t = []TutorPertemuan{}
		}
		sw := siswa[row.ID]
		if sw == nil {
			sw = []SiswaPertemuan{}
		}
		list = append(list, PertemuanTutor{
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
			Siswa:       sw,
		})
	}
	return list, total, nil
}

func (r *Repository) TutorAda(ctx context.Context, id uuid.UUID) (bool, error) {
	ada, err := r.q.TutorAda(ctx, id)
	if err != nil {
		return false, fmt.Errorf("cek tutor: %w", err)
	}
	return ada, nil
}

func (r *Repository) GetListMapelTutor(ctx context.Context, tutorID uuid.UUID, paging pagination.Params) ([]MapelPerTutor, int64, error) {
	rows, err := r.q.ListMapelByTutor(ctx, sqlc.ListMapelByTutorParams{
		TutorID: tutorID,
		Lim:     paging.Limit(),
		Off:     paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar mapel tutor: %w", err)
	}

	total, err := r.q.CountMapelByTutor(ctx, tutorID)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung mapel tutor: %w", err)
	}

	list := make([]MapelPerTutor, 0, len(rows))
	for _, row := range rows {
		list = append(list, MapelPerTutor{
			ID:          row.ID,
			NamaMapel:   row.NamaMapel,
			TotalMateri: row.TotalMateri,
		})
	}
	return list, total, nil
}

func (r *Repository) GetListSiswaTutor(ctx context.Context, f SiswaTutorFilter) ([]SiswaPerTutor, int64, error) {
	rows, err := r.q.ListSiswaByTutor(ctx, sqlc.ListSiswaByTutorParams{
		TutorID: f.TutorID,
		MapelID: f.MapelID,
		Jenjang: f.Jenjang,
		Search:  f.Search,
		Lim:     f.Paging.Limit(),
		Off:     f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar siswa tutor: %w", err)
	}

	total, err := r.q.CountSiswaByTutor(ctx, sqlc.CountSiswaByTutorParams{
		TutorID: f.TutorID,
		MapelID: f.MapelID,
		Jenjang: f.Jenjang,
		Search:  f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung siswa tutor: %w", err)
	}

	list := make([]SiswaPerTutor, 0, len(rows))
	if len(rows) == 0 {
		return list, total, nil
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	mapelRows, err := r.q.ListMapelBySiswaTutor(ctx, sqlc.ListMapelBySiswaTutorParams{
		TutorID:  f.TutorID,
		SiswaIds: ids,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil mapel siswa tutor: %w", err)
	}
	mapel := make(map[uuid.UUID][]MapelSiswa, len(rows))
	for _, row := range mapelRows {
		mapel[row.SiswaID] = append(mapel[row.SiswaID], MapelSiswa{MapelID: row.ID, NamaMapel: row.NamaMapel})
	}

	for _, row := range rows {
		m := mapel[row.ID]
		if m == nil {
			m = []MapelSiswa{}
		}
		list = append(list, SiswaPerTutor{
			SiswaID:     row.ID,
			NamaSiswa:   row.NamaSiswa,
			Kelas:       row.Kelas,
			NamaJenjang: row.NamaJenjang,
			NamaSekolah: row.Sekolah,
			Mapel:       m,
		})
	}
	return list, total, nil
}

func (r *Repository) GetListCalonSiswa(ctx context.Context, f CalonSiswaFilter) ([]CalonSiswa, int64, error) {
	rows, err := r.q.ListCalonSiswaByTutor(ctx, sqlc.ListCalonSiswaByTutorParams{
		TutorID: f.TutorID,
		MapelID: f.MapelID,
		Search:  f.Search,
		Lim:     f.Paging.Limit(),
		Off:     f.Paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar calon siswa: %w", err)
	}

	total, err := r.q.CountCalonSiswaByTutor(ctx, sqlc.CountCalonSiswaByTutorParams{
		TutorID: f.TutorID,
		MapelID: f.MapelID,
		Search:  f.Search,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("hitung calon siswa: %w", err)
	}

	list := make([]CalonSiswa, 0, len(rows))
	for _, row := range rows {
		list = append(list, CalonSiswa{
			SiswaID:            row.ID,
			NamaSiswa:          row.NamaSiswa,
			Kelas:              row.Kelas,
			JenjangID:          row.JenjangID,
			NamaJenjang:        row.NamaJenjang,
			DefaultDurasiMenit: row.DefaultDurasiMenit,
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
