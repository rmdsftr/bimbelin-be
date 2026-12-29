package pertemuan

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"bimbelin/internal/platform/identity"
)

const (
	ttlURLFoto        = time.Hour
	maksUploadParalel = 4
	batasHapusFoto    = 5 * time.Second
)

type dokumentasiRepository interface {
	HitungDokumentasi(ctx context.Context, pertemuanID uuid.UUID) (int64, error)
	ListDokumentasi(ctx context.Context, pertemuanID uuid.UUID) ([]DataDokumentasi, error)
	TambahDokumentasi(ctx context.Context, pertemuanID, pengunggahID uuid.UUID, foto []FotoBaru) error
	GetDokumentasiUntukHapus(ctx context.Context, pertemuanID, id uuid.UUID) (DokumentasiUntukHapus, error)
	HapusDokumentasi(ctx context.Context, id uuid.UUID) error
	HapusSemuaDokumentasi(ctx context.Context, pertemuanID uuid.UUID) ([]string, error)
}

func (s *Service) UploadDokumentasi(ctx context.Context, a identity.Actor, id uuid.UUID, baru []NewFoto) ([]DataDokumentasi, error) {
	foto, err := siapkanFoto(id, baru)
	if err != nil {
		return nil, err
	}
	if err := cekUploadDokumentasi(ctx, s.repo, a, id, len(foto)); err != nil {
		return nil, err
	}

	keys := make([]string, len(foto))
	for i, f := range foto {
		keys[i] = f.Key
	}

	if err := s.uploadFoto(ctx, foto); err != nil {
		s.hapusFoto(ctx, keys)
		return nil, err
	}

	list, err := s.simpanDokumentasi(ctx, a, id, foto)
	if err != nil {
		s.hapusFoto(ctx, keys)
		return nil, err
	}
	return list, nil
}

func siapkanFoto(pertemuanID uuid.UUID, baru []NewFoto) ([]FotoBaru, error) {
	foto := make([]FotoBaru, 0, len(baru))
	for _, f := range baru {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("buat id dokumentasi: %w", err)
		}
		foto = append(foto, FotoBaru{
			NewFoto: f,
			ID:      id,
			Key:     fmt.Sprintf("dokumentasi/%s/%s.%s", pertemuanID, id, f.Ekstensi),
		})
	}
	return foto, nil
}

func (s *Service) simpanDokumentasi(ctx context.Context, a identity.Actor, id uuid.UUID, foto []FotoBaru) ([]DataDokumentasi, error) {
	var list []DataDokumentasi
	err := s.repo.WithTx(ctx, "upload dokumentasi", func(tx repository) error {
		if err := cekUploadDokumentasi(ctx, tx, a, id, len(foto)); err != nil {
			return err
		}
		if err := tx.TambahDokumentasi(ctx, id, a.UserID, foto); err != nil {
			return err
		}
		var err error
		list, err = s.bacaDokumentasi(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

func cekUploadDokumentasi(ctx context.Context, repo repository, a identity.Actor, id uuid.UUID, jumlahBaru int) error {
	p, err := repo.LockPertemuan(ctx, id)
	if err != nil {
		return err
	}
	if err := cekTutorTerdaftar(ctx, repo, a, id); err != nil {
		return err
	}
	if err := cekMasihTerjadwal(p.Status); err != nil {
		return err
	}
	if err := cekSudahMulai(p.JadwalPertemuan, time.Now()); err != nil {
		return err
	}

	sudah, err := repo.HitungDokumentasi(ctx, id)
	if err != nil {
		return err
	}
	if sudah+int64(jumlahBaru) > maksFoto {
		return &DokumentasiMelebihiBatas{Sudah: sudah}
	}
	return nil
}

func (s *Service) HapusDokumentasi(ctx context.Context, a identity.Actor, id, dokumentasiID uuid.UUID) ([]DataDokumentasi, error) {
	var list []DataDokumentasi
	var dihapus DokumentasiUntukHapus
	err := s.repo.WithTx(ctx, "hapus dokumentasi", func(tx repository) error {
		p, err := tx.LockPertemuan(ctx, id)
		if err != nil {
			return err
		}
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}

		dihapus, err = tx.GetDokumentasiUntukHapus(ctx, id, dokumentasiID)
		if err != nil {
			return err
		}
		if !a.IsOwner && dihapus.PengunggahID != a.UserID {
			return ErrBukanPengunggah
		}

		if err := tx.HapusDokumentasi(ctx, dihapus.ID); err != nil {
			return err
		}
		list, err = s.bacaDokumentasi(ctx, tx, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	s.hapusFoto(ctx, []string{dihapus.Key})
	return list, nil
}

func (s *Service) bacaDokumentasi(ctx context.Context, tx repository, id uuid.UUID) ([]DataDokumentasi, error) {
	list, err := tx.ListDokumentasi(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.isiURLFoto(ctx, list); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) isiURLFoto(ctx context.Context, list []DataDokumentasi) error {
	for i := range list {
		url, err := s.foto.URLSementara(ctx, list[i].Key, ttlURLFoto)
		if err != nil {
			return fmt.Errorf("buat url dokumentasi: %w", err)
		}
		list[i].URL = url
	}
	return nil
}

func (s *Service) uploadFoto(ctx context.Context, foto []FotoBaru) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(maksUploadParalel)
	for _, f := range foto {
		g.Go(func() (err error) {
			defer func() {
				if p := recover(); p != nil {
					err = fmt.Errorf("upload foto dokumentasi: panic: %v", p)
				}
			}()

			if err := s.foto.Upload(gctx, f.Key, f.Isi, f.Ukuran, f.ContentType); err != nil {
				return fmt.Errorf("upload foto dokumentasi: %w", err)
			}
			return nil
		})
	}
	return g.Wait()
}

func (s *Service) hapusFoto(ctx context.Context, keys []string) {
	if len(keys) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batasHapusFoto)
	defer cancel()

	if err := s.foto.HapusBanyak(ctx, keys); err != nil {
		slog.ErrorContext(ctx, "hapus foto dokumentasi gagal", slog.Int("jumlah", len(keys)), slog.Any("keys", keys), slog.Any("error", err))
	}
}
