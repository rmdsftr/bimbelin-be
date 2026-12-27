package pertemuan

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/identity"
)

type tutorRepository interface {
	LockCalonTutor(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonTutor, error)
	CariBentrokTutor(ctx context.Context, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error)
	ListTutorID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error)
	TambahTutor(ctx context.Context, pertemuanID uuid.UUID, tutor []TutorBaru) error
	GetTutorUntukUbah(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukUbah, error)
	UbahTutor(ctx context.Context, t TutorUntukUbah, u UbahTutor) error
	GetTutorUntukHapus(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukHapus, error)
	HapusPenilaianTutor(ctx context.Context, pertemuanID, tutorID uuid.UUID) error
	HapusTutor(ctx context.Context, t TutorUntukHapus) error
}

func (s *Service) TambahTutorPertemuan(ctx context.Context, id uuid.UUID, baru []NewTutor) (DataDetail, error) {
	return s.ubahPertemuan(ctx, "tambah tutor pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}

		terdaftar, err := tx.ListTutorID(ctx, id)
		if err != nil {
			return err
		}
		tutorIDs := idTutor(baru)
		calon, err := tx.LockCalonTutor(ctx, p.MapelID, tutorIDs)
		if err != nil {
			return err
		}
		tutor, err := pilihTutor(baru, calon, terdaftar)
		if err != nil {
			return err
		}
		if len(terdaftar)+len(tutor) > maksTutor {
			return ErrTutorMelebihiBatas
		}
		if err := cekTotalHonor(p.BagiHasilTutor.Add(jumlahHonor(tutor)), p.TotalPertemuan); err != nil {
			return err
		}
		if err := cekBentrokTutor(ctx, tx, tutorIDs, p.JadwalPertemuan); err != nil {
			return err
		}

		if err := tx.TambahTutor(ctx, id, tutor); err != nil {
			return err
		}
		return tx.HitungRingkasan(ctx, id)
	})
}

func (s *Service) UbahTutorPertemuan(ctx context.Context, u UbahTutor) (DataDetail, error) {
	return s.ubahPertemuan(ctx, "ubah honor tutor", u.PertemuanID, func(tx repository, p PertemuanTerkunci) error {
		if p.Status == statusBatal {
			return ErrPertemuanBatal
		}

		tutor, err := tx.GetTutorUntukUbah(ctx, u.PertemuanID, u.TutorID)
		if err != nil {
			return err
		}
		if tutor.SudahDiproses {
			return &HonorTutorSudahDiproses{Nama: tutor.Nama}
		}
		if err := cekHonorTutor(u, tutor); err != nil {
			return err
		}

		if err := tx.UbahTutor(ctx, tutor, u); err != nil {
			return err
		}
		return tx.HitungRingkasan(ctx, u.PertemuanID)
	})
}

func (s *Service) HapusTutorPertemuan(ctx context.Context, id, tutorID uuid.UUID) (DataDetail, error) {
	return s.ubahPertemuan(ctx, "hapus tutor pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}

		tutor, err := tx.GetTutorUntukHapus(ctx, id, tutorID)
		if err != nil {
			return err
		}
		if tutor.SudahDiproses {
			return &HonorTutorSudahDiproses{Nama: tutor.Nama}
		}
		if tutor.SudahMenilai {
			return &TutorSudahMenilai{Nama: tutor.Nama}
		}
		if tutor.JumlahTutor <= 1 {
			return ErrTutorTerakhir
		}

		if err := tx.HapusPenilaianTutor(ctx, id, tutorID); err != nil {
			return err
		}
		if err := tx.HapusTutor(ctx, tutor); err != nil {
			return err
		}
		return tx.HitungRingkasan(ctx, id)
	})
}

func idTutor(tutor []NewTutor) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(tutor))
	for _, t := range tutor {
		ids = append(ids, t.TutorID)
	}
	return ids
}

func pilihTutor(baru []NewTutor, calon []CalonTutor, terdaftar []uuid.UUID) ([]TutorBaru, error) {
	nama := make(map[uuid.UUID]string, len(calon))
	for _, c := range calon {
		nama[c.ID] = c.Nama
	}

	tutor := make([]TutorBaru, 0, len(baru))
	for _, t := range baru {
		namaTutor, ok := nama[t.TutorID]
		if !ok {
			return nil, &TutorTidakValid{ID: t.TutorID}
		}
		if slices.Contains(terdaftar, t.TutorID) {
			return nil, &TutorSudahAda{Nama: namaTutor}
		}
		tutor = append(tutor, TutorBaru{ID: uuid.New(), TutorID: t.TutorID, Nama: namaTutor, Honor: t.Honor})
	}
	return tutor, nil
}

func jumlahHonor(tutor []TutorBaru) decimal.Decimal {
	total := decimal.Zero
	for _, t := range tutor {
		total = total.Add(t.Honor)
	}
	return total
}

func cekHonorTutor(u UbahTutor, t TutorUntukUbah) error {
	honor := t.Honor
	if u.SetHonor {
		honor = u.Honor
	}
	tambahan := t.HonorTambahan
	if u.SetHonorTambahan {
		tambahan = u.HonorTambahan
	}
	total := honor.Add(tambahan)
	if total.IsNegative() {
		return &TotalHonorMinus{Nama: t.Nama}
	}
	if total.LessThanOrEqual(t.Honor.Add(t.HonorTambahan)) {
		return nil
	}
	return cekTotalHonor(t.TotalHonorLain.Add(total), t.TotalPertemuan)
}

func cekBentrokTutor(ctx context.Context, tx repository, ids []uuid.UUID, j JadwalPertemuan) error {
	bentrok, ada, err := tx.CariBentrokTutor(ctx, ids, j)
	if err != nil {
		return err
	}
	if ada {
		return jadwalBentrok("tutor", bentrok)
	}
	return nil
}

func cekTutorTerdaftar(ctx context.Context, tx repository, a identity.Actor, id uuid.UUID) error {
	if a.IsOwner {
		return nil
	}
	tutorIDs, err := tx.ListTutorID(ctx, id)
	if err != nil {
		return err
	}
	if !slices.Contains(tutorIDs, a.UserID) {
		return ErrBukanTutorPertemuan
	}
	return nil
}
