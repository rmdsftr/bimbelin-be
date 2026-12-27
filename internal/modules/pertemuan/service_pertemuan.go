package pertemuan

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/identity"
)

type pertemuanRepository interface {
	GetMapel(ctx context.Context, id int64) (MapelPertemuan, error)
	CreatePertemuan(ctx context.Context, p PertemuanBaru) (PertemuanTersimpan, error)
	GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]RingkasanPertemuan, int64, error)
	GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error)
	LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error)
	GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error)
	CariKeuangan(ctx context.Context, id uuid.UUID) (KeuanganPertemuan, error)
	CariSiswaDinilai(ctx context.Context, id uuid.UUID) (string, error)
	HapusPertemuan(ctx context.Context, id uuid.UUID) error
	UbahStatus(ctx context.Context, id uuid.UUID, status string) error
	FinalkanPenilaian(ctx context.Context, id uuid.UUID) error
	ResetAbsensi(ctx context.Context, id uuid.UUID) error
	HitungRingkasan(ctx context.Context, id uuid.UUID) error
}

func (s *Service) CreatePertemuan(ctx context.Context, n NewPertemuan) (PertemuanDibuat, error) {
	var dibuat PertemuanDibuat
	err := s.repo.WithTx(ctx, "simpan pertemuan", func(tx repository) error {
		p, err := siapkanPertemuan(ctx, tx, n)
		if err != nil {
			return err
		}
		tersimpan, err := tx.CreatePertemuan(ctx, p)
		if err != nil {
			return err
		}
		dibuat = PertemuanDibuat{PertemuanBaru: p, PertemuanTersimpan: tersimpan}
		return nil
	})
	if err != nil {
		return PertemuanDibuat{}, err
	}
	return dibuat, nil
}

func siapkanPertemuan(ctx context.Context, tx repository, n NewPertemuan) (PertemuanBaru, error) {
	mapel, err := tx.GetMapel(ctx, n.MapelID)
	if err != nil {
		return PertemuanBaru{}, err
	}
	if !mapel.Aktif {
		return PertemuanBaru{}, ErrMapelNonaktif
	}

	tutorIDs := idTutor(n.Tutor)
	calonTutor, err := tx.LockCalonTutor(ctx, n.MapelID, tutorIDs)
	if err != nil {
		return PertemuanBaru{}, err
	}
	tutor, err := pilihTutor(n.Tutor, calonTutor, nil)
	if err != nil {
		return PertemuanBaru{}, err
	}

	calonSiswa, err := tx.LockCalonSiswa(ctx, n.MapelID, n.SiswaIDs)
	if err != nil {
		return PertemuanBaru{}, err
	}
	siswa, err := pilihSiswa(n.SiswaIDs, calonSiswa, nil)
	if err != nil {
		return PertemuanBaru{}, err
	}

	totalTarif, totalHonor := jumlahTarif(siswa), jumlahHonor(tutor)
	if err := cekTotalHonor(totalHonor, totalTarif); err != nil {
		return PertemuanBaru{}, err
	}

	jadwal := JadwalPertemuan{Tanggal: n.Tanggal, MulaiMenit: n.MulaiMenit, DurasiMenit: n.DurasiMenit}
	if err := cekBentrokTutor(ctx, tx, tutorIDs, jadwal); err != nil {
		return PertemuanBaru{}, err
	}
	if err := cekBentrokSiswa(ctx, tx, n.SiswaIDs, jadwal); err != nil {
		return PertemuanBaru{}, err
	}

	return PertemuanBaru{
		JadwalPertemuan: jadwal,
		ID:              uuid.New(),
		MapelID:         n.MapelID,
		NamaMapel:       mapel.Nama,
		Lokasi:          n.Lokasi,
		Catatan:         n.Catatan,
		CreatedBy:       n.CreatedBy,
		Siswa:           siswa,
		Tutor:           tutor,
		TotalPertemuan:  totalTarif,
		BagiHasilTutor:  totalHonor,
	}, nil
}

func (s *Service) GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]RingkasanPertemuan, int64, error) {
	return s.repo.GetListPertemuan(ctx, f)
}

func (s *Service) GetDetailPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID) (DataDetail, error) {
	var detail DataDetail
	err := s.repo.WithSnapshot(ctx, "detail pertemuan", func(tx repository) error {
		var err error
		detail, err = s.bacaDetail(ctx, tx, id)
		return err
	})
	if err != nil {
		return DataDetail{}, err
	}
	if !a.IsOwner && !slices.ContainsFunc(detail.Tutor, func(t DataTutor) bool { return t.TutorID == a.UserID }) {
		return DataDetail{}, ErrBukanTutorPertemuan
	}
	return detail, nil
}

func (s *Service) bacaDetail(ctx context.Context, tx repository, id uuid.UUID) (DataDetail, error) {
	detail, err := tx.GetDetailPertemuan(ctx, id)
	if err != nil {
		return DataDetail{}, err
	}
	if err := s.isiURLFoto(ctx, detail.Dokumentasi); err != nil {
		return DataDetail{}, err
	}
	return detail, nil
}

func (s *Service) ubahPertemuan(ctx context.Context, name string, id uuid.UUID, ubah func(tx repository, p PertemuanTerkunci) error) (DataDetail, error) {
	var detail DataDetail
	err := s.repo.WithTx(ctx, name, func(tx repository) error {
		p, err := tx.LockPertemuan(ctx, id)
		if err != nil {
			return err
		}
		if err := ubah(tx, p); err != nil {
			return err
		}
		detail, err = s.bacaDetail(ctx, tx, id)
		return err
	})
	if err != nil {
		return DataDetail{}, err
	}
	return detail, nil
}

func (s *Service) UbahStatusPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, status string) (DataDetail, error) {
	if status == statusBatal && !a.IsOwner {
		return DataDetail{}, ErrHanyaOwnerBatal
	}

	var fotoDihapus []string
	detail, err := s.ubahPertemuan(ctx, "ubah status pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		if err := cekTutorTerdaftar(ctx, tx, a, id); err != nil {
			return err
		}
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}
		if err := cekStatusBaru(ctx, tx, id, status); err != nil {
			return err
		}
		if err := tx.UbahStatus(ctx, id, status); err != nil {
			return err
		}

		if status == statusSelesai {
			return tx.FinalkanPenilaian(ctx, id)
		}
		var err error
		fotoDihapus, err = tx.HapusSemuaDokumentasi(ctx, id)
		return err
	})
	if err != nil {
		return DataDetail{}, err
	}

	s.hapusFoto(ctx, fotoDihapus)
	return detail, nil
}

func (s *Service) HapusPertemuan(ctx context.Context, id uuid.UUID) error {
	var fotoDihapus []string
	err := s.repo.WithTx(ctx, "hapus pertemuan", func(tx repository) error {
		p, err := tx.LockPertemuan(ctx, id)
		if err != nil {
			return err
		}
		if err := cekBisaHapus(ctx, tx, id, p.Status); err != nil {
			return err
		}
		fotoDihapus, err = tx.HapusSemuaDokumentasi(ctx, id)
		if err != nil {
			return err
		}
		return tx.HapusPertemuan(ctx, id)
	})
	if err != nil {
		return err
	}

	s.hapusFoto(ctx, fotoDihapus)
	return nil
}

func cekBisaHapus(ctx context.Context, tx repository, id uuid.UUID, status string) error {
	if status == statusSelesai {
		return ErrPertemuanSelesai
	}
	progres, err := tx.GetProgres(ctx, id)
	if err != nil {
		return err
	}
	if err := cekBisaBatal(ctx, tx, id, progres); err != nil {
		return err
	}
	dinilai, err := tx.CariSiswaDinilai(ctx, id)
	if err != nil {
		return err
	}
	if dinilai != "" {
		return &SiswaSudahDinilai{Nama: dinilai}
	}
	return nil
}

func cekStatusBaru(ctx context.Context, tx repository, id uuid.UUID, status string) error {
	progres, err := tx.GetProgres(ctx, id)
	if err != nil {
		return err
	}
	if status == statusBatal {
		return cekBisaBatal(ctx, tx, id, progres)
	}
	if kurang := kekuranganProgres(progres); len(kurang) > 0 {
		return &ProgresBelumLengkap{Kurang: kurang}
	}
	return nil
}

func cekBisaBatal(ctx context.Context, tx repository, id uuid.UUID, progres DataProgres) error {
	if progres.AbsensiAt != nil {
		return ErrPertemuanSudahAbsensi
	}
	keuangan, err := tx.CariKeuangan(ctx, id)
	if err != nil {
		return err
	}
	if keuangan.SiswaDitagih != "" {
		return &SiswaSudahDitagih{Nama: keuangan.SiswaDitagih}
	}
	if keuangan.TutorHonorDiproses != "" {
		return &HonorTutorSudahDiproses{Nama: keuangan.TutorHonorDiproses}
	}
	return nil
}

func kekuranganProgres(p DataProgres) []string {
	var kurang []string
	if !p.AdaMateri {
		kurang = append(kurang, "materi belum diisi")
	}
	if p.AbsensiAt == nil {
		kurang = append(kurang, "absensi belum diisi")
	}
	if p.SudahDinilai < p.TotalPenilaian {
		kurang = append(kurang, fmt.Sprintf("penilaian siswa baru %d dari %d", p.SudahDinilai, p.TotalPenilaian))
	}
	if p.JumlahDokumentasi == 0 {
		kurang = append(kurang, "dokumentasi belum ada")
	}
	return kurang
}

func cekMasihTerjadwal(status string) error {
	switch status {
	case statusSelesai:
		return ErrPertemuanSelesai
	case statusBatal:
		return ErrPertemuanBatal
	}
	return nil
}

func cekTotalHonor(totalHonor, totalPertemuan decimal.Decimal) error {
	if totalHonor.GreaterThan(totalPertemuan) {
		return &HonorMelebihiTotal{TotalHonor: totalHonor, TotalPertemuan: totalPertemuan}
	}
	return nil
}

func jadwalBentrok(jenis string, b BentrokJadwal) *JadwalBentrok {
	return &JadwalBentrok{
		Jenis:   jenis,
		Nama:    b.Nama,
		Mulai:   formatJam(b.MulaiMenit),
		Selesai: formatJam(b.MulaiMenit + int(b.DurasiMenit)),
	}
}
