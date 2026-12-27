package pertemuan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"bimbelin/internal/platform/database/sqlc"
)

func (r *Repository) HitungDokumentasi(ctx context.Context, pertemuanID uuid.UUID) (int64, error) {
	jumlah, err := r.q.HitungDokumentasiPertemuan(ctx, pertemuanID)
	if err != nil {
		return 0, fmt.Errorf("hitung dokumentasi pertemuan: %w", err)
	}
	return jumlah, nil
}

func (r *Repository) ListDokumentasi(ctx context.Context, pertemuanID uuid.UUID) ([]DataDokumentasi, error) {
	rows, err := r.q.ListDokumentasiPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("ambil dokumentasi pertemuan: %w", err)
	}
	dokumentasi := make([]DataDokumentasi, 0, len(rows))
	for _, row := range rows {
		dokumentasi = append(dokumentasi, DataDokumentasi{
			ID:             row.ID,
			Key:            row.FilePath,
			Keterangan:     row.Keterangan,
			PengunggahID:   row.UploadedBy,
			NamaPengunggah: row.NamaPengunggah,
			CreatedAt:      row.CreatedAt.Time,
		})
	}
	return dokumentasi, nil
}

func (r *Repository) TambahDokumentasi(ctx context.Context, pertemuanID, pengunggahID uuid.UUID, foto []FotoBaru) error {
	params := sqlc.CreateDokumentasiPertemuanParams{
		PertemuanID: pertemuanID,
		UploadedBy:  pengunggahID,
		Ids:         make([]uuid.UUID, 0, len(foto)),
		FilePaths:   make([]string, 0, len(foto)),
		Keterangan:  make([]string, 0, len(foto)),
	}
	for _, f := range foto {
		params.Ids = append(params.Ids, f.ID)
		params.FilePaths = append(params.FilePaths, f.Key)
		params.Keterangan = append(params.Keterangan, f.Keterangan)
	}
	if err := r.q.CreateDokumentasiPertemuan(ctx, params); err != nil {
		return fmt.Errorf("simpan dokumentasi pertemuan: %w", err)
	}
	return nil
}

func (r *Repository) GetDokumentasiUntukHapus(ctx context.Context, pertemuanID, id uuid.UUID) (DokumentasiUntukHapus, error) {
	row, err := r.q.GetDokumentasiUntukHapus(ctx, sqlc.GetDokumentasiUntukHapusParams{ID: id, PertemuanID: pertemuanID})
	if errors.Is(err, pgx.ErrNoRows) {
		return DokumentasiUntukHapus{}, ErrDokumentasiTidakDitemukan
	}
	if err != nil {
		return DokumentasiUntukHapus{}, fmt.Errorf("ambil dokumentasi: %w", err)
	}
	return DokumentasiUntukHapus{ID: row.ID, Key: row.FilePath, PengunggahID: row.UploadedBy}, nil
}

func (r *Repository) HapusDokumentasi(ctx context.Context, id uuid.UUID) error {
	if err := r.q.HapusDokumentasi(ctx, id); err != nil {
		return fmt.Errorf("hapus dokumentasi: %w", err)
	}
	return nil
}

func (r *Repository) HapusSemuaDokumentasi(ctx context.Context, pertemuanID uuid.UUID) ([]string, error) {
	keys, err := r.q.HapusSemuaDokumentasiPertemuan(ctx, pertemuanID)
	if err != nil {
		return nil, fmt.Errorf("hapus dokumentasi pertemuan: %w", err)
	}
	return keys, nil
}
