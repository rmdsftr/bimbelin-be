package pertemuan

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/identity"
)

type fakeAktivitas struct {
	pelaku   []uuid.UUID
	tercatat []string
}

func (f *fakeAktivitas) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	f.pelaku = append(f.pelaku, userID)
	f.tercatat = append(f.tercatat, aktivitas)
}

func TestAktivitasUbahPertemuan(t *testing.T) {
	lama := PertemuanEmail{
		JadwalPertemuan: JadwalPertemuan{Tanggal: time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), MulaiMenit: 10 * 60, DurasiMenit: 90},
		NamaMapel:       "Matematika",
		Lokasi:          "Kopkit",
	}
	cases := []struct {
		test    string
		ubah    func(p *PertemuanEmail)
		catatan bool
		want    string
	}{
		{test: "tidak ada yang berubah", ubah: func(p *PertemuanEmail) {}},
		{test: "tanggal", ubah: func(p *PertemuanEmail) { p.Tanggal = p.Tanggal.AddDate(0, 0, 1) }, want: "Mengubah jadwal pertemuan Matematika dari 5 Jan 2027, 10.00 jadi 6 Jan 2027, 10.00"},
		{test: "jam", ubah: func(p *PertemuanEmail) { p.MulaiMenit = 13*60 + 5 }, want: "Mengubah jadwal pertemuan Matematika dari 5 Jan 2027, 10.00 jadi 5 Jan 2027, 13.05"},
		{test: "jam dan lokasi", ubah: func(p *PertemuanEmail) { p.MulaiMenit, p.Lokasi = 13*60, "Online" }, want: "Mengubah jadwal pertemuan Matematika dari 5 Jan 2027, 10.00 jadi 5 Jan 2027, 13.00 beserta Lokasi"},
		{test: "durasi saja", ubah: func(p *PertemuanEmail) { p.DurasiMenit = 60 }, want: "Mengubah pertemuan Matematika 5 Jan 2027, 10.00: Durasi"},
		{test: "durasi, lokasi, dan catatan", ubah: func(p *PertemuanEmail) { p.DurasiMenit, p.Lokasi = 60, "Online" }, catatan: true, want: "Mengubah pertemuan Matematika 5 Jan 2027, 10.00: Durasi, Lokasi, Catatan"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			baru := lama
			c.ubah(&baru)
			if got := aktivitasUbahPertemuan(lama, baru, c.catatan); got != c.want {
				t.Errorf("aktivitas = %q, seharusnya %q", got, c.want)
			}
		})
	}
}

func TestAktivitasUbahTutor(t *testing.T) {
	terisi := TutorUntukUbah{Nama: "Levi", Honor: honorIsi(50_000), HonorTambahan: uang(5_000)}
	kosong := TutorUntukUbah{Nama: "Levi"}
	cases := []struct {
		test string
		lama TutorUntukUbah
		ubah UbahTutor
		want string
	}{
		{test: "nilai yang sama", lama: terisi, ubah: UbahTutor{SetHonor: true, Honor: honorIsi(50_000), SetHonorTambahan: true, HonorTambahan: uang(5_000)}},
		{test: "tetap kosong", lama: kosong, ubah: UbahTutor{SetHonor: true}},
		{test: "honor diganti", lama: terisi, ubah: UbahTutor{SetHonor: true, Honor: honorIsi(60_000)}, want: "Mengubah honor Levi dari Rp50.000 jadi Rp60.000"},
		{test: "honor baru diisi", lama: kosong, ubah: UbahTutor{SetHonor: true, Honor: honorIsi(0)}, want: "Mengubah honor Levi dari belum diisi jadi Rp0"},
		{test: "honor dikosongkan", lama: terisi, ubah: UbahTutor{SetHonor: true}, want: "Mengubah honor Levi dari Rp50.000 jadi belum diisi"},
		{test: "tambahan minus", lama: terisi, ubah: UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(-100_000)}, want: "Mengubah honor tambahan Levi dari Rp5.000 jadi -Rp100.000"},
		{test: "dua-duanya", lama: terisi, ubah: UbahTutor{SetHonor: true, Honor: honorIsi(60_000), SetHonorTambahan: true}, want: "Mengubah honor Levi dari Rp50.000 jadi Rp60.000 dan honor tambahannya dari Rp5.000 jadi Rp0"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := aktivitasUbahTutor(c.lama, c.ubah); got != c.want {
				t.Errorf("aktivitas = %q, seharusnya %q", got, c.want)
			}
		})
	}
}

func TestAktivitasUbahSiswa(t *testing.T) {
	rahasia, lain := "nomor orang tua 0812", "lain"
	lama := SiswaUntukUbah{Nama: "Armin", BiayaTambahan: uang(10_000), Catatan: &rahasia}
	cases := []struct {
		test string
		ubah UbahSiswa
		want string
	}{
		{test: "nilai yang sama", ubah: UbahSiswa{SetBiayaTambahan: true, BiayaTambahan: uang(10_000), SetCatatan: true, Catatan: &rahasia}},
		{test: "biaya diganti", ubah: UbahSiswa{SetBiayaTambahan: true, BiayaTambahan: uang(-20_000)}, want: "Mengubah biaya tambahan Armin dari Rp10.000 jadi -Rp20.000"},
		{test: "catatan diganti", ubah: UbahSiswa{SetCatatan: true, Catatan: &lain}, want: "Mengubah catatan Armin"},
		{test: "dua-duanya", ubah: UbahSiswa{SetBiayaTambahan: true, SetCatatan: true}, want: "Mengubah biaya tambahan Armin dari Rp10.000 jadi Rp0 beserta catatannya"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := aktivitasUbahSiswa(lama, c.ubah); got != c.want {
				t.Errorf("aktivitas = %q, seharusnya %q", got, c.want)
			}
		})
	}
}

func TestAktivitasTercatat(t *testing.T) {
	owner := identity.Actor{UserID: uuid.New(), IsOwner: true}
	andi, budi := uuid.New(), uuid.New()
	jadwal := JadwalPertemuan{Tanggal: hariIniWIB(time.Now()).AddDate(0, 0, 1), MulaiMenit: 14 * 60, DurasiMenit: 90}
	lusa := jadwal.Tanggal.AddDate(0, 0, 1)
	sebutan := "pertemuan Matematika " + waktuPertemuan(jadwal)
	ctx := context.Background()

	cases := []struct {
		test     string
		bentrok  bool
		jalankan func(s *Service, id uuid.UUID) error
		want     string
	}{
		{test: "tambah pertemuan", want: "Menambah " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.CreatePertemuan(ctx, owner, NewPertemuan{MapelID: 1, SiswaIDs: []uuid.UUID{uuid.New()}, Tutor: []NewTutor{{TutorID: andi}}, Tanggal: jadwal.Tanggal, MulaiMenit: jadwal.MulaiMenit, DurasiMenit: jadwal.DurasiMenit, CreatedBy: owner.UserID})
			return err
		}},
		{test: "batalkan", want: "Membatalkan " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.UbahStatusPertemuan(ctx, owner, id, statusBatal)
			return err
		}},
		{test: "hapus", want: "Menghapus " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			return s.HapusPertemuan(ctx, owner, id)
		}},
		{test: "tambah tutor", want: "Menambah tutor Sari (honor Rp0), Sari ke " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.TambahTutorPertemuan(ctx, owner, id, []NewTutor{{TutorID: uuid.New(), Honor: honorIsi(0)}, {TutorID: uuid.New()}})
			return err
		}},
		{test: "hapus tutor", want: "Menghapus tutor Dewi dari " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.HapusTutorPertemuan(ctx, owner, id, budi)
			return err
		}},
		{test: "tambah siswa", want: "Menambah siswa Citra, Citra ke " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.TambahSiswaPertemuan(ctx, owner, id, []uuid.UUID{uuid.New(), uuid.New()})
			return err
		}},
		{test: "hapus siswa", want: "Menghapus siswa Budi dari " + sebutan, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.HapusSiswaPertemuan(ctx, owner, id, uuid.New())
			return err
		}},
		{test: "gagal karena bentrok", bentrok: true, jalankan: func(s *Service, id uuid.UUID) error {
			_, err := s.UbahPertemuan(ctx, owner, UbahPertemuan{PertemuanID: id, Tanggal: &lusa})
			return err
		}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := &fakeUbahRepo{
				id:           uuid.New(),
				status:       "terjadwal",
				jadwal:       jadwal,
				tutor:        []uuid.UUID{andi, budi},
				siswa:        []uuid.UUID{uuid.New(), uuid.New()},
				bentrokTutor: c.bentrok,
				email:        PertemuanEmail{JadwalPertemuan: jadwal, NamaMapel: "Matematika"},
			}
			aktivitas := &fakeAktivitas{}

			err := c.jalankan(NewService(repo, &fakeFoto{}, &fakeEmail{}, aktivitas), repo.id)

			if c.want == "" {
				if err == nil || len(aktivitas.tercatat) > 0 {
					t.Errorf("error = %v, tercatat = %v, seharusnya gagal dan tidak tercatat", err, aktivitas.tercatat)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(aktivitas.tercatat, []string{c.want}) || !slices.Equal(aktivitas.pelaku, []uuid.UUID{owner.UserID}) {
				t.Errorf("tercatat = %v oleh %v, seharusnya %q oleh %v", aktivitas.tercatat, aktivitas.pelaku, c.want, owner.UserID)
			}
		})
	}
}
