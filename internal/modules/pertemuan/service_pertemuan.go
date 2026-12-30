package pertemuan

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/identity"
)

type pertemuanRepository interface {
	GetMapel(ctx context.Context, id int64) (MapelPertemuan, error)
	CreatePertemuan(ctx context.Context, p PertemuanBaru) (PertemuanTersimpan, error)
	GetListPertemuan(ctx context.Context, f PertemuanFilter) ([]RingkasanPertemuan, int64, error)
	GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error)
	GetPertemuanEmail(ctx context.Context, id uuid.UUID) (PertemuanEmail, error)
	LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error)
	GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error)
	CariKeuangan(ctx context.Context, id uuid.UUID) (KeuanganPertemuan, error)
	CariSiswaDinilai(ctx context.Context, id uuid.UUID) (string, error)
	HapusPertemuan(ctx context.Context, id uuid.UUID) error
	UbahPertemuan(ctx context.Context, j JadwalPertemuan, u UbahPertemuan) error
	UbahStatus(ctx context.Context, id uuid.UUID, status string) error
	FinalkanPenilaian(ctx context.Context, id uuid.UUID) error
	HitungRingkasan(ctx context.Context, id uuid.UUID) error
}

func (s *Service) CreatePertemuan(ctx context.Context, a identity.Actor, n NewPertemuan) (PertemuanDibuat, error) {
	var dibuat PertemuanDibuat
	var untukEmail PertemuanEmail
	err := s.repo.WithTx(ctx, "simpan pertemuan", func(tx repository) error {
		p, err := siapkanPertemuan(ctx, tx, a, n)
		if err != nil {
			return err
		}
		tersimpan, err := tx.CreatePertemuan(ctx, p)
		if err != nil {
			return err
		}
		dibuat = PertemuanDibuat{PertemuanBaru: p, PertemuanTersimpan: tersimpan}
		untukEmail, err = tx.GetPertemuanEmail(ctx, p.ID)
		return err
	})
	if err != nil {
		return PertemuanDibuat{}, err
	}

	s.aktivitas.Catat(ctx, n.CreatedBy, "Menambah "+sebutPertemuan(dibuat.NamaMapel, dibuat.JadwalPertemuan))
	s.emailJadwalBaru(untukEmail, idTutor(n.Tutor), n.CreatedBy)
	return dibuat, nil
}

func siapkanPertemuan(ctx context.Context, tx repository, a identity.Actor, n NewPertemuan) (PertemuanBaru, error) {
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
	if err := cekSiswaDiajar(ctx, tx, a, n.MapelID, siswa); err != nil {
		return PertemuanBaru{}, err
	}

	totalTarif := jumlahTarif(siswa)
	if err := cekTotalHonor(jumlahHonor(tutor), totalTarif); err != nil {
		return PertemuanBaru{}, err
	}

	id := uuid.New()
	jadwal := JadwalPertemuan{Tanggal: n.Tanggal, MulaiMenit: n.MulaiMenit, DurasiMenit: n.DurasiMenit}
	if err := cekBentrokTutor(ctx, tx, id, tutorIDs, jadwal); err != nil {
		return PertemuanBaru{}, err
	}
	if err := cekBentrokSiswa(ctx, tx, id, n.SiswaIDs, jadwal); err != nil {
		return PertemuanBaru{}, err
	}

	return PertemuanBaru{
		JadwalPertemuan: jadwal,
		ID:              id,
		MapelID:         n.MapelID,
		NamaMapel:       mapel.Nama,
		Lokasi:          n.Lokasi,
		Catatan:         n.Catatan,
		CreatedBy:       n.CreatedBy,
		Siswa:           siswa,
		Tutor:           tutor,
		TotalPertemuan:  totalTarif,
		BagiHasilTutor:  bagiHasilTutor(tutor),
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

func (s *Service) UbahPertemuan(ctx context.Context, a identity.Actor, u UbahPertemuan) (DataDetail, error) {
	var lama, baru PertemuanEmail
	var catatanBerubah bool
	detail, err := s.ubahPertemuan(ctx, "ubah pertemuan", u.PertemuanID, func(tx repository, p PertemuanTerkunci) error {
		if err := cekSatuSatunyaTutor(ctx, tx, a, u.PertemuanID); err != nil {
			return err
		}
		if err := cekMasihTerjadwal(p.Status); err != nil {
			return err
		}

		jadwal := terapkanJadwal(p.JadwalPertemuan, u)
		if err := cekJadwalBaru(ctx, tx, u.PertemuanID, p.JadwalPertemuan, jadwal, hariIniWIB(time.Now())); err != nil {
			return err
		}

		var err error
		if lama, err = tx.GetPertemuanEmail(ctx, u.PertemuanID); err != nil {
			return err
		}
		baru = lama
		baru.JadwalPertemuan = jadwal
		if u.Lokasi != nil {
			baru.Lokasi = *u.Lokasi
		}
		catatanBerubah = u.SetCatatan && teksAtauKosong(p.Catatan) != teksAtauKosong(u.Catatan)
		return tx.UbahPertemuan(ctx, jadwal, u)
	})
	if err != nil {
		return DataDetail{}, err
	}

	if aktivitas := aktivitasUbahPertemuan(lama, baru, catatanBerubah); aktivitas != "" {
		s.aktivitas.Catat(ctx, a.UserID, aktivitas)
	}
	s.emailJadwalDiubah(lama, baru, a.UserID)
	return detail, nil
}

func (s *Service) UbahStatusPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, status string) (DataDetail, error) {
	var fotoDihapus []string
	var untukEmail PertemuanEmail
	detail, err := s.ubahPertemuan(ctx, "ubah status pertemuan", id, func(tx repository, p PertemuanTerkunci) error {
		cekAkses := cekTutorTerdaftar
		if status == statusBatal {
			cekAkses = cekSatuSatunyaTutor
		}
		if err := cekAkses(ctx, tx, a, id); err != nil {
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
		if untukEmail, err = tx.GetPertemuanEmail(ctx, id); err != nil {
			return err
		}
		fotoDihapus, err = tx.HapusSemuaDokumentasi(ctx, id)
		return err
	})
	if err != nil {
		return DataDetail{}, err
	}

	kegiatan := "Menyelesaikan"
	if status == statusBatal {
		kegiatan = "Membatalkan"
	}
	s.aktivitas.Catat(ctx, a.UserID, kegiatan+" "+sebutPertemuan(detail.Pertemuan.NamaMapel, detail.Pertemuan.JadwalPertemuan))

	s.hapusFoto(ctx, fotoDihapus)
	if status == statusBatal {
		s.emailDibatalkan(untukEmail, a.UserID)
	}
	return detail, nil
}

func (s *Service) HapusPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID) error {
	var fotoDihapus []string
	var untukEmail PertemuanEmail
	var sudahBatal bool
	err := s.repo.WithTx(ctx, "hapus pertemuan", func(tx repository) error {
		p, err := tx.LockPertemuan(ctx, id)
		if err != nil {
			return err
		}
		if err := cekSatuSatunyaTutor(ctx, tx, a, id); err != nil {
			return err
		}
		if err := cekBisaHapus(ctx, tx, id, p.Status); err != nil {
			return err
		}
		sudahBatal = p.Status == statusBatal
		if untukEmail, err = tx.GetPertemuanEmail(ctx, id); err != nil {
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

	s.aktivitas.Catat(ctx, a.UserID, "Menghapus "+sebutPertemuan(untukEmail.NamaMapel, untukEmail.JadwalPertemuan))

	s.hapusFoto(ctx, fotoDihapus)
	if !sudahBatal {
		s.emailDihapus(untukEmail, a.UserID)
	}
	return nil
}

func terapkanJadwal(j JadwalPertemuan, u UbahPertemuan) JadwalPertemuan {
	if u.Tanggal != nil {
		j.Tanggal = *u.Tanggal
	}
	if u.MulaiMenit != nil {
		j.MulaiMenit = *u.MulaiMenit
	}
	if u.DurasiMenit != nil {
		j.DurasiMenit = *u.DurasiMenit
	}
	return j
}

func cekJadwalBaru(ctx context.Context, tx repository, id uuid.UUID, lama, baru JadwalPertemuan, hariIni time.Time) error {
	tanggalTetap := baru.Tanggal.Equal(lama.Tanggal)
	if tanggalTetap && baru.MulaiMenit == lama.MulaiMenit && baru.DurasiMenit == lama.DurasiMenit {
		return nil
	}
	progres, err := tx.GetProgres(ctx, id)
	if err != nil {
		return err
	}
	if progres.AbsensiAt != nil || progres.JumlahDokumentasi > 0 {
		return ErrJadwalTerkunci
	}
	if !tanggalTetap && baru.Tanggal.Before(hariIni) {
		return ErrTanggalLewat
	}
	if baru.MulaiMenit+int(baru.DurasiMenit) > menitSehari {
		return ErrLewatTengahMalam
	}

	tutorIDs, err := tx.LockTutorTerdaftar(ctx, id)
	if err != nil {
		return err
	}
	siswaIDs, err := tx.LockSiswaTerdaftar(ctx, id)
	if err != nil {
		return err
	}
	if err := cekBentrokTutor(ctx, tx, id, tutorIDs, baru); err != nil {
		return err
	}
	return cekBentrokSiswa(ctx, tx, id, siswaIDs, baru)
}

func cekBisaHapus(ctx context.Context, tx repository, id uuid.UUID, status string) error {
	if status == statusSelesai {
		return ErrPertemuanSelesai
	}
	progres, err := tx.GetProgres(ctx, id)
	if err != nil {
		return err
	}
	if progres.AbsensiAt != nil {
		return ErrPertemuanSudahAbsensi
	}
	return cekBisaBatal(ctx, tx, id)
}

func cekStatusBaru(ctx context.Context, tx repository, id uuid.UUID, status string) error {
	if status == statusBatal {
		return cekBisaBatal(ctx, tx, id)
	}
	progres, err := tx.GetProgres(ctx, id)
	if err != nil {
		return err
	}
	if kurang := kekuranganProgres(progres); len(kurang) > 0 {
		return &ProgresBelumLengkap{Kurang: kurang}
	}
	return nil
}

func cekBisaBatal(ctx context.Context, tx repository, id uuid.UUID) error {
	dinilai, err := tx.CariSiswaDinilai(ctx, id)
	if err != nil {
		return err
	}
	if dinilai != "" {
		return &SiswaSudahDinilai{Nama: dinilai}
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
	if p.SudahKomponen < p.TotalPenilaian {
		kurang = append(kurang, fmt.Sprintf("komponen penilaian baru %d dari %d", p.SudahKomponen, p.TotalPenilaian))
	}
	if p.JumlahDokumentasi == 0 {
		kurang = append(kurang, "dokumentasi belum ada")
	}
	if p.AbsensiAt == nil {
		kurang = append(kurang, "absensi belum diisi")
	}
	if p.SudahDinilai < p.TotalPenilaian {
		kurang = append(kurang, fmt.Sprintf("penilaian siswa baru %d dari %d", p.SudahDinilai, p.TotalPenilaian))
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

func cekSudahMulai(j JadwalPertemuan, sekarang time.Time) error {
	mulai := time.Date(j.Tanggal.Year(), j.Tanggal.Month(), j.Tanggal.Day(), 0, j.MulaiMenit, 0, 0, zonaWIB)
	if sekarang.Before(mulai) {
		return &SesiBelumMulai{Tanggal: j.Tanggal.Format("2006-01-02"), JamMulai: formatJam(j.MulaiMenit)}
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
