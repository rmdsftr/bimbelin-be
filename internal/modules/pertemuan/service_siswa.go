package pertemuan

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/identity"
)

type siswaRepository interface {
	LockCalonSiswa(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonSiswa, error)
	ListSiswaDiajar(ctx context.Context, tutorID uuid.UUID, mapelID int64, ids []uuid.UUID) ([]uuid.UUID, error)
	LockSiswaTerdaftar(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error)
	CariBentrokSiswa(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error)
	ListSiswaID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error)
	TambahSiswa(ctx context.Context, pertemuanID uuid.UUID, siswa []SiswaBaru) error
	GetSiswaUntukUbah(ctx context.Context, pertemuanID, siswaID uuid.UUID) (SiswaUntukUbah, error)
	UbahSiswa(ctx context.Context, s SiswaUntukUbah, u UbahSiswa) error
	GetSiswaUntukHapus(ctx context.Context, pertemuanID, siswaID uuid.UUID) (SiswaUntukHapus, error)
	HapusSiswa(ctx context.Context, s SiswaUntukHapus) error
}

func (s *Service) TambahSiswaPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, siswaIDs []uuid.UUID) (DataDetail, error) {
	var ditambah []SiswaBaru
	detail, err := s.ubahPertemuan(ctx, "tambah siswa pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		if err := cekSatuSatunyaTutor(ctx, tx, a, id); err != nil {
			return err
		}
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}
		progres, err := tx.GetProgres(ctx, id)
		if err != nil {
			return err
		}
		if progres.AbsensiAt != nil {
			return ErrPertemuanSudahAbsensi
		}

		terdaftar, err := tx.ListSiswaID(ctx, id)
		if err != nil {
			return err
		}
		calon, err := tx.LockCalonSiswa(ctx, p.MapelID, siswaIDs)
		if err != nil {
			return err
		}
		siswa, err := pilihSiswa(siswaIDs, calon, terdaftar)
		if err != nil {
			return err
		}
		if err := cekSiswaDiajar(ctx, tx, a, p.MapelID, siswa); err != nil {
			return err
		}
		if len(terdaftar)+len(siswa) > maksSiswa {
			return ErrSiswaMelebihiBatas
		}
		if err := cekBentrokSiswa(ctx, tx, id, siswaIDs, p.JadwalPertemuan); err != nil {
			return err
		}

		if err := tx.TambahSiswa(ctx, id, siswa); err != nil {
			return err
		}
		ditambah = siswa
		return tx.HitungRingkasan(ctx, id)
	})
	if err != nil {
		return DataDetail{}, err
	}

	s.aktivitas.Catat(ctx, a.UserID, "Menambah siswa "+sebutSiswaBaru(ditambah)+" ke "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))
	return detail, nil
}

func (s *Service) UbahSiswaPertemuan(ctx context.Context, a identity.Actor, u UbahSiswa) (DataDetail, error) {
	var perubahan string
	detail, err := s.ubahPertemuan(ctx, "ubah siswa pertemuan", u.PertemuanID, func(tx repository, p PertemuanTerkunci) error {
		if p.Status == statusBatal {
			return ErrPertemuanBatal
		}

		siswa, err := tx.GetSiswaUntukUbah(ctx, u.PertemuanID, u.SiswaID)
		if err != nil {
			return err
		}
		if siswa.SudahDitagih {
			return &SiswaSudahDitagih{Nama: siswa.Nama}
		}
		sesuai, err := biayaSesuaiKehadiran(u, siswa)
		if err != nil {
			return err
		}

		if err := tx.UbahSiswa(ctx, siswa, sesuai); err != nil {
			return err
		}
		perubahan = aktivitasUbahSiswa(siswa, sesuai)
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

func (s *Service) HapusSiswaPertemuan(ctx context.Context, a identity.Actor, id, siswaID uuid.UUID) (DataDetail, error) {
	var dihapus string
	detail, err := s.ubahPertemuan(ctx, "hapus siswa pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		if err := cekSatuSatunyaTutor(ctx, tx, a, id); err != nil {
			return err
		}
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}

		siswa, err := tx.GetSiswaUntukHapus(ctx, id, siswaID)
		if err != nil {
			return err
		}
		if siswa.SudahDitagih {
			return &SiswaSudahDitagih{Nama: siswa.Nama}
		}
		if siswa.SudahDinilai {
			return &SiswaSudahDinilai{Nama: siswa.Nama}
		}
		if siswa.JumlahSiswa <= 1 {
			return ErrSiswaTerakhir
		}

		if err := tx.HapusSiswa(ctx, siswa); err != nil {
			return err
		}
		dihapus = siswa.Nama
		return tx.HitungRingkasan(ctx, id)
	})
	if err != nil {
		return DataDetail{}, err
	}

	s.aktivitas.Catat(ctx, a.UserID, "Menghapus siswa "+dihapus+" dari "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))
	return detail, nil
}

func pilihSiswa(ids []uuid.UUID, calon []CalonSiswa, terdaftar []uuid.UUID) ([]SiswaBaru, error) {
	data := make(map[uuid.UUID]CalonSiswa, len(calon))
	for _, c := range calon {
		data[c.ID] = c
	}

	siswa := make([]SiswaBaru, 0, len(ids))
	for _, id := range ids {
		c, ok := data[id]
		if !ok {
			return nil, &SiswaTidakDitemukan{ID: id}
		}
		if slices.Contains(terdaftar, id) {
			return nil, &SiswaSudahAda{Nama: c.Nama}
		}
		if !c.Aktif {
			return nil, &SiswaNonaktif{Nama: c.Nama}
		}
		if c.Tarif == nil {
			return nil, &SiswaTanpaTarif{Nama: c.Nama}
		}
		siswa = append(siswa, SiswaBaru{ID: uuid.New(), SiswaID: id, Nama: c.Nama, Tarif: *c.Tarif})
	}
	return siswa, nil
}

func cekSiswaDiajar(ctx context.Context, tx repository, a identity.Actor, mapelID int64, siswa []SiswaBaru) error {
	if a.IsOwner {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(siswa))
	for _, s := range siswa {
		ids = append(ids, s.SiswaID)
	}
	diajar, err := tx.ListSiswaDiajar(ctx, a.UserID, mapelID, ids)
	if err != nil {
		return err
	}
	for _, s := range siswa {
		if !slices.Contains(diajar, s.SiswaID) {
			return &SiswaBukanAjaran{Nama: s.Nama}
		}
	}
	return nil
}

func jumlahTarif(siswa []SiswaBaru) decimal.Decimal {
	total := decimal.Zero
	for _, s := range siswa {
		total = total.Add(s.Tarif)
	}
	return total
}

func biayaSesuaiKehadiran(u UbahSiswa, s SiswaUntukUbah) (UbahSiswa, error) {
	if !s.Hadir {
		if u.SetBiayaTambahan && !u.BiayaTambahan.IsZero() {
			return UbahSiswa{}, &BiayaSaatTidakHadir{Nama: s.Nama}
		}
		u.SetBiayaTambahan = true
		u.BiayaTambahan = decimal.Zero
	}
	if u.SetBiayaTambahan && s.Tarif.Add(u.BiayaTambahan).IsNegative() {
		return UbahSiswa{}, &BiayaMelebihiTarif{Nama: s.Nama, Tarif: s.Tarif}
	}
	return u, nil
}

func cekBentrokSiswa(ctx context.Context, tx repository, pertemuanID uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) error {
	bentrok, ada, err := tx.CariBentrokSiswa(ctx, pertemuanID, ids, j)
	if err != nil {
		return err
	}
	if ada {
		return jadwalBentrok("siswa", bentrok)
	}
	return nil
}
