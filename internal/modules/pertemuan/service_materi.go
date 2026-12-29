package pertemuan

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"bimbelin/internal/platform/identity"
)

type materiRepository interface {
	LockPertemuanUntukMateri(ctx context.Context, id uuid.UUID) (mapelID int64, status string, err error)
	ListCalonMateri(ctx context.Context, pertemuanID uuid.UUID, mapelID int64, ids []int64) ([]CalonMateri, error)
	CariMateriDipakaiPenilaian(ctx context.Context, pertemuanID uuid.UUID, kecuali []int64) (string, bool, error)
	BuatMateri(ctx context.Context, mapelID int64, m MateriBaru) (int64, error)
	GantiMateri(ctx context.Context, pertemuanID uuid.UUID, mapelID int64, ids []int64) error
	ListMateri(ctx context.Context, pertemuanID uuid.UUID) ([]DataMateri, error)
}

func (s *Service) SimpanMateriPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, materiIDs []int64, baru *MateriBaru) ([]DataMateri, error) {
	var materi []DataMateri
	err := s.repo.WithTx(ctx, "simpan materi pertemuan", func(tx repository) error {
		mapelID, status, err := tx.LockPertemuanUntukMateri(ctx, id)
		if err != nil {
			return err
		}
		if err := cekTutorTerdaftar(ctx, tx, a, id); err != nil {
			return err
		}
		if err := cekMasihTerjadwal(status); err != nil {
			return err
		}
		if err := cekPilihanMateri(ctx, tx, id, mapelID, materiIDs); err != nil {
			return err
		}

		terpasang := slices.Clone(materiIDs)
		if baru != nil {
			materiID, err := buatMateriBaru(ctx, tx, mapelID, *baru)
			if err != nil {
				return err
			}
			terpasang = append(terpasang, materiID)
		}

		if err := tx.GantiMateri(ctx, id, mapelID, terpasang); err != nil {
			return err
		}
		materi, err = tx.ListMateri(ctx, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return materi, nil
}

func buatMateriBaru(ctx context.Context, tx repository, mapelID int64, m MateriBaru) (int64, error) {
	mapel, err := tx.GetMapel(ctx, mapelID)
	if err != nil {
		return 0, err
	}
	if !mapel.Aktif {
		return 0, ErrMapelNonaktif
	}
	return tx.BuatMateri(ctx, mapelID, m)
}

func cekPilihanMateri(ctx context.Context, tx repository, id uuid.UUID, mapelID int64, materiIDs []int64) error {
	if len(materiIDs) > 0 {
		calon, err := tx.ListCalonMateri(ctx, id, mapelID, materiIDs)
		if err != nil {
			return err
		}
		if err := cekCalonMateri(materiIDs, calon); err != nil {
			return err
		}
	}

	topik, dipakai, err := tx.CariMateriDipakaiPenilaian(ctx, id, materiIDs)
	if err != nil {
		return err
	}
	if dipakai {
		return &MateriDipakaiPenilaian{Topik: topik}
	}
	return nil
}

func cekCalonMateri(ids []int64, calon []CalonMateri) error {
	data := make(map[int64]CalonMateri, len(calon))
	for _, c := range calon {
		data[c.ID] = c
	}
	for _, id := range ids {
		c, ok := data[id]
		if !ok {
			return &MateriTidakValid{ID: id}
		}
		if !c.Aktif && !c.SudahTerpasang {
			return &MateriNonaktif{Topik: c.Topik}
		}
	}
	return nil
}
