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

	"bimbelin/internal/platform/database/sqlc"
	"bimbelin/internal/platform/pagination"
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

func (r *Repository) TambahTutorMapel(ctx context.Context, mapelID int64, ids []uuid.UUID) (int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("mulai transaksi tambah pengajar mapel: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	aktif, err := q.CekMapelAktif(ctx, mapelID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrMapelTidakDitemukan
	}
	if err != nil {
		return 0, fmt.Errorf("cek mapel: %w", err)
	}
	if !aktif {
		return 0, ErrMapelNonaktif
	}

	valid, err := q.ListPengajarAktifByIDs(ctx, ids)
	if err != nil {
		return 0, fmt.Errorf("cek akun pengajar: %w", err)
	}
	ada := make(map[uuid.UUID]struct{}, len(valid))
	for _, id := range valid {
		ada[id] = struct{}{}
	}
	for _, id := range ids {
		if _, ok := ada[id]; !ok {
			return 0, &PengajarTidakValid{ID: id}
		}
	}

	ditambahkan, err := q.TambahTutorMapel(ctx, sqlc.TambahTutorMapelParams{
		UserIds: ids,
		MapelID: mapelID,
	})
	if err != nil {
		return 0, fmt.Errorf("tambah pengajar mapel: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit tambah pengajar mapel: %w", err)
	}
	return ditambahkan, nil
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

	pengajarRows, err := r.q.ListPengajarByMapel(ctx, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("ambil pengajar mapel: %w", err)
	}
	pengajar := make(map[int64][]Pengajar, len(rows))
	for _, p := range pengajarRows {
		pengajar[p.MapelID] = append(pengajar[p.MapelID], Pengajar{
			ID:        p.ID,
			NamaTutor: p.Nama,
		})
	}

	for _, row := range rows {
		tutors := pengajar[row.ID]
		if tutors == nil {
			tutors = []Pengajar{}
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

func (r *Repository) HapusTutorMapel(ctx context.Context, mapelID int64, userID uuid.UUID) error {
	rows, err := r.q.HapusTutorMapel(ctx, sqlc.HapusTutorMapelParams{
		MapelID: mapelID,
		UserID:  userID,
	})
	if err != nil {
		return fmt.Errorf("hapus pengajar mapel: %w", err)
	}
	if rows == 0 {
		return ErrPengajarTidakTerdaftar
	}
	return nil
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
		return nil, 0, fmt.Errorf("ambil daftar pertemuan pengajar: %w", err)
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
		return nil, 0, fmt.Errorf("hitung pertemuan pengajar: %w", err)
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
		return nil, 0, fmt.Errorf("ambil pengajar pertemuan: %w", err)
	}
	tutor := make(map[uuid.UUID][]PengajarPertemuan, len(rows))
	for _, row := range tutorRows {
		tutor[row.PertemuanID] = append(tutor[row.PertemuanID], PengajarPertemuan{TutorID: row.ID, NamaTutor: row.Nama})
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
			t = []PengajarPertemuan{}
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

func (r *Repository) PengajarAda(ctx context.Context, id uuid.UUID) (bool, error) {
	ada, err := r.q.PengajarAda(ctx, id)
	if err != nil {
		return false, fmt.Errorf("cek pengajar: %w", err)
	}
	return ada, nil
}

func (r *Repository) GetListMapelPengajar(ctx context.Context, tutorID uuid.UUID, paging pagination.Params) ([]MapelPengajar, int64, error) {
	rows, err := r.q.ListMapelByTutor(ctx, sqlc.ListMapelByTutorParams{
		TutorID: tutorID,
		Lim:     paging.Limit(),
		Off:     paging.Offset(),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar mapel pengajar: %w", err)
	}

	total, err := r.q.CountMapelByTutor(ctx, tutorID)
	if err != nil {
		return nil, 0, fmt.Errorf("hitung mapel pengajar: %w", err)
	}

	list := make([]MapelPengajar, 0, len(rows))
	for _, row := range rows {
		list = append(list, MapelPengajar{
			ID:          row.ID,
			NamaMapel:   row.NamaMapel,
			TotalMateri: row.TotalMateri,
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
