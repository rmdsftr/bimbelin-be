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
	LockTutorTerdaftar(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error)
	CariBentrokTutor(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error)
	ListTutorID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error)
	JumlahHonor(ctx context.Context, pertemuanID uuid.UUID) (decimal.Decimal, error)
	TambahTutor(ctx context.Context, pertemuanID uuid.UUID, tutor []TutorBaru) error
	GetTutorUntukUbah(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukUbah, error)
	UbahTutor(ctx context.Context, t TutorUntukUbah, u UbahTutor) error
	GetTutorUntukHapus(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukHapus, error)
	HapusPenilaianTutor(ctx context.Context, pertemuanID, tutorID uuid.UUID) error
	HapusTutor(ctx context.Context, t TutorUntukHapus) error
}

func (s *Service) TambahTutorPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, baru []NewTutor) (DataDetail, error) {
	var ditambah []TutorBaru
	var untukEmail PertemuanEmail
	detail, err := s.ubahPertemuan(ctx, "tambah tutor pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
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
		ditambah = tutor
		if len(terdaftar)+len(tutor) > maksTutor {
			return ErrTutorMelebihiBatas
		}
		if honorBaru := jumlahHonor(tutor); honorBaru.IsPositive() {
			honorTerisi, err := tx.JumlahHonor(ctx, id)
			if err != nil {
				return err
			}
			if err := cekTotalHonor(honorTerisi.Add(honorBaru), p.TotalPertemuan); err != nil {
				return err
			}
		}
		if err := cekBentrokTutor(ctx, tx, id, tutorIDs, p.JadwalPertemuan); err != nil {
			return err
		}

		if err := tx.TambahTutor(ctx, id, tutor); err != nil {
			return err
		}
		if untukEmail, err = tx.GetPertemuanEmail(ctx, id); err != nil {
			return err
		}
		return tx.HitungRingkasan(ctx, id)
	})
	if err != nil {
		return DataDetail{}, err
	}

	s.aktivitas.Catat(ctx, a.UserID, "Menambah tutor "+sebutTutorBaru(ditambah)+" ke "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))
	s.emailJadwalBaru(untukEmail, idTutor(baru), a.UserID)
	return detail, nil
}

func (s *Service) UbahTutorPertemuan(ctx context.Context, a identity.Actor, u UbahTutor) (DataDetail, error) {
	var perubahan string
	detail, err := s.ubahPertemuan(ctx, "ubah honor tutor", u.PertemuanID, func(tx repository, p PertemuanTerkunci) error {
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
		perubahan = aktivitasUbahTutor(tutor, u)
		return tx.HitungRingkasan(ctx, u.PertemuanID)
	})
	if err != nil {
		return DataDetail{}, err
	}

	if perubahan != "" {
		s.aktivitas.Catat(ctx, a.UserID, perubahan+" di "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))
	}
	return detail, nil
}

func (s *Service) HapusTutorPertemuan(ctx context.Context, a identity.Actor, id, tutorID uuid.UUID) (DataDetail, error) {
	var dihapus string
	var untukEmail PertemuanEmail
	detail, err := s.ubahPertemuan(ctx, "hapus tutor pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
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

		if untukEmail, err = tx.GetPertemuanEmail(ctx, id); err != nil {
			return err
		}
		if err := tx.HapusPenilaianTutor(ctx, id, tutorID); err != nil {
			return err
		}
		if err := tx.HapusTutor(ctx, tutor); err != nil {
			return err
		}
		dihapus = tutor.Nama
		return tx.HitungRingkasan(ctx, id)
	})
	if err != nil {
		return DataDetail{}, err
	}

	s.aktivitas.Catat(ctx, a.UserID, "Menghapus tutor "+dihapus+" dari "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))
	s.emailTutorDikeluarkan(untukEmail, tutorID, a.UserID)
	return detail, nil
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
		if t.Honor != nil {
			total = total.Add(*t.Honor)
		}
	}
	return total
}

func bagiHasilTutor(tutor []TutorBaru) *decimal.Decimal {
	if slices.ContainsFunc(tutor, func(t TutorBaru) bool { return t.Honor == nil }) {
		return nil
	}
	total := jumlahHonor(tutor)
	return &total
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
	if honor == nil {
		if !tambahan.IsZero() {
			return ErrHonorBelumDiisi
		}
		return nil
	}

	total := honor.Add(tambahan)
	if total.IsNegative() {
		return &TotalHonorMinus{Nama: t.Nama}
	}
	lama := t.HonorTambahan
	if t.Honor != nil {
		lama = lama.Add(*t.Honor)
	}
	if total.LessThanOrEqual(lama) {
		return nil
	}
	return cekTotalHonor(t.TotalHonorLain.Add(total), t.TotalPertemuan)
}

func cekBentrokTutor(ctx context.Context, tx repository, pertemuanID uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) error {
	bentrok, ada, err := tx.CariBentrokTutor(ctx, pertemuanID, ids, j)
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

func cekSatuSatunyaTutor(ctx context.Context, tx repository, a identity.Actor, id uuid.UUID) error {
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
	if len(tutorIDs) > 1 {
		return ErrTutorLebihDariSatu
	}
	return nil
}
