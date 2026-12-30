package pertemuan

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/identity"
	"bimbelin/internal/sources/mailer"
)

type fakeEmail struct {
	terkirim []mailer.Surat
}

func (f *fakeEmail) Kirim(s mailer.Surat) {
	f.terkirim = append(f.terkirim, s)
}

func (f *fakeEmail) penerima() []string {
	var email []string
	for _, s := range f.terkirim {
		email = append(email, s.Kepada)
	}
	return email
}

func (r *fakeUbahRepo) GetTutorUntukHapus(ctx context.Context, id, tutorID uuid.UUID) (TutorUntukHapus, error) {
	return TutorUntukHapus{ID: tutorID, Nama: "Dewi", JumlahTutor: int64(len(r.tutor))}, nil
}

func (r *fakeUbahRepo) HapusPenilaianTutor(ctx context.Context, id, tutorID uuid.UUID) error {
	return nil
}

func (r *fakeUbahRepo) HapusTutor(ctx context.Context, t TutorUntukHapus) error {
	return nil
}

func (r *fakeUbahRepo) GetMapel(ctx context.Context, id int64) (MapelPertemuan, error) {
	return MapelPertemuan{Nama: "Matematika", Aktif: true}, nil
}

func (r *fakeUbahRepo) LockCalonTutor(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonTutor, error) {
	calon := make([]CalonTutor, 0, len(ids))
	for _, id := range ids {
		calon = append(calon, CalonTutor{ID: id, Nama: "Sari"})
	}
	return calon, nil
}

func (r *fakeUbahRepo) TambahTutor(ctx context.Context, id uuid.UUID, tutor []TutorBaru) error {
	return nil
}

func (r *fakeUbahRepo) CreatePertemuan(ctx context.Context, p PertemuanBaru) (PertemuanTersimpan, error) {
	return PertemuanTersimpan{}, nil
}

func TestPenerimaEmailPertemuan(t *testing.T) {
	andi, budi, sari, owner := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	hariIni := hariIniWIB(time.Now())
	besok := hariIni.AddDate(0, 0, 1)
	lusa := hariIni.AddDate(0, 0, 2)
	kemarin := hariIni.AddDate(0, 0, -1)
	online := "Online"
	kopkit := "Kopkit"
	sebagaiOwner := identity.Actor{UserID: owner, IsOwner: true}

	buat := func(pelaku uuid.UUID, tutor ...uuid.UUID) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			n := NewPertemuan{MapelID: 1, SiswaIDs: []uuid.UUID{uuid.New()}, Tanggal: besok, CreatedBy: pelaku}
			for _, tutorID := range tutor {
				n.Tutor = append(n.Tutor, NewTutor{TutorID: tutorID})
			}
			_, err := s.CreatePertemuan(context.Background(), identity.Actor{UserID: pelaku, IsOwner: pelaku == owner}, n)
			return err
		}
	}
	ubah := func(a identity.Actor, u UbahPertemuan) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			u.PertemuanID = id
			_, err := s.UbahPertemuan(context.Background(), a, u)
			return err
		}
	}
	ubahStatus := func(a identity.Actor, status string) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			_, err := s.UbahStatusPertemuan(context.Background(), a, id, status)
			return err
		}
	}
	hapus := func(a identity.Actor) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			return s.HapusPertemuan(context.Background(), a, id)
		}
	}
	tambahTutor := func(a identity.Actor, tutorID uuid.UUID) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			_, err := s.TambahTutorPertemuan(context.Background(), a, id, []NewTutor{{TutorID: tutorID}})
			return err
		}
	}
	hapusTutor := func(a identity.Actor, tutorID uuid.UUID) func(s *Service, id uuid.UUID) error {
		return func(s *Service, id uuid.UUID) error {
			_, err := s.HapusTutorPertemuan(context.Background(), a, id, tutorID)
			return err
		}
	}

	const (
		judulBaru  = "Jadwal Pertemuan baru"
		judulUbah  = "Perubahan jadwal pertemuan"
		judulBatal = "Pembatalan jadwal pertemuan"
		judulHapus = "Penghapusan jadwal pertemuan"
	)
	cases := []struct {
		test     string
		tanggal  time.Time
		status   string
		tutor    []uuid.UUID
		ditambah []uuid.UUID
		jalankan func(s *Service, id uuid.UUID) error
		judul    string
		want     []string
	}{
		{test: "owner membuat untuk dua tutor", tutor: []uuid.UUID{andi, budi}, jalankan: buat(owner, andi, budi), judul: judulBaru, want: []string{"andi", "budi"}},
		{test: "tutor membuat untuk dirinya sendiri", tutor: []uuid.UUID{andi}, jalankan: buat(andi, andi)},
		{test: "owner yang ikut mengajar tidak dikirimi", tutor: []uuid.UUID{andi, owner}, jalankan: buat(owner, andi, owner), judul: judulBaru, want: []string{"andi"}},
		{test: "dibuat untuk kelas yang sudah lewat", tanggal: kemarin, tutor: []uuid.UUID{andi}, jalankan: buat(owner, andi)},

		{test: "owner mengubah tanggal", tutor: []uuid.UUID{andi, budi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{Tanggal: &lusa}), judul: judulUbah, want: []string{"andi", "budi"}},
		{test: "owner mengubah lokasi", tutor: []uuid.UUID{andi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{Lokasi: &online}), judul: judulUbah, want: []string{"andi"}},
		{test: "tutor mengubah jadwalnya sendiri", tutor: []uuid.UUID{andi}, jalankan: ubah(identity.Actor{UserID: andi}, UbahPertemuan{Tanggal: &lusa})},
		{test: "cuma catatan yang diubah", tutor: []uuid.UUID{andi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{SetCatatan: true})},
		{test: "disimpan dengan nilai yang sama", tutor: []uuid.UUID{andi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{Tanggal: &besok, Lokasi: &kopkit})},
		{test: "lokasi kelas yang sudah lewat diubah", tanggal: kemarin, tutor: []uuid.UUID{andi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{Lokasi: &online})},
		{test: "kelas yang sudah lewat dipindah ke besok", tanggal: kemarin, tutor: []uuid.UUID{andi}, jalankan: ubah(sebagaiOwner, UbahPertemuan{Tanggal: &besok}), judul: judulUbah, want: []string{"andi"}},

		{test: "owner membatalkan", tutor: []uuid.UUID{andi, budi}, jalankan: ubahStatus(sebagaiOwner, statusBatal), judul: judulBatal, want: []string{"andi", "budi"}},
		{test: "tutor membatalkan sendiri", tutor: []uuid.UUID{andi}, jalankan: ubahStatus(identity.Actor{UserID: andi}, statusBatal)},
		{test: "kelas yang sudah lewat dibatalkan", tanggal: kemarin, tutor: []uuid.UUID{andi}, jalankan: ubahStatus(sebagaiOwner, statusBatal)},

		{test: "owner menghapus", tutor: []uuid.UUID{andi}, jalankan: hapus(sebagaiOwner), judul: judulHapus, want: []string{"andi"}},
		{test: "tutor menghapus sendiri", tutor: []uuid.UUID{andi}, jalankan: hapus(identity.Actor{UserID: andi})},
		{test: "kelas yang sudah lewat dihapus", tanggal: kemarin, tutor: []uuid.UUID{andi}, jalankan: hapus(sebagaiOwner)},
		{test: "owner menghapus yang sudah batal", status: statusBatal, tutor: []uuid.UUID{andi}, jalankan: hapus(sebagaiOwner)},

		{test: "tutor baru saja yang dikirimi", tutor: []uuid.UUID{andi}, ditambah: []uuid.UUID{sari}, jalankan: tambahTutor(sebagaiOwner, sari), judul: judulBaru, want: []string{"sari"}},
		{test: "owner menambahkan dirinya sendiri", tutor: []uuid.UUID{andi}, ditambah: []uuid.UUID{owner}, jalankan: tambahTutor(sebagaiOwner, owner)},
		{test: "tutor yang dikeluarkan saja yang dikirimi", tutor: []uuid.UUID{andi, budi}, jalankan: hapusTutor(sebagaiOwner, budi), judul: judulBatal, want: []string{"budi"}},
		{test: "owner mengeluarkan dirinya sendiri", tutor: []uuid.UUID{andi, owner}, jalankan: hapusTutor(sebagaiOwner, owner)},
	}

	akun := map[uuid.UUID]PenerimaEmail{
		andi:  {ID: andi, Email: "andi", Role: "tutor"},
		budi:  {ID: budi, Email: "budi", Role: "tutor"},
		sari:  {ID: sari, Email: "sari", Role: "tutor"},
		owner: {ID: owner, Email: "owner", Role: "owner"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			tanggal := c.tanggal
			if tanggal.IsZero() {
				tanggal = besok
			}
			jadwal := JadwalPertemuan{Tanggal: tanggal, MulaiMenit: 14 * 60, DurasiMenit: 90}
			repo := &fakeUbahRepo{id: uuid.New(), status: "terjadwal", jadwal: jadwal, tutor: c.tutor}
			if c.status != "" {
				repo.status = c.status
			}
			repo.email = PertemuanEmail{JadwalPertemuan: jadwal, ID: repo.id, NamaMapel: "Matematika", Lokasi: kopkit}
			for _, id := range slices.Concat(c.tutor, c.ditambah) {
				repo.email.Tutor = append(repo.email.Tutor, akun[id])
			}

			email := &fakeEmail{}
			if err := c.jalankan(NewService(repo, &fakeFoto{}, email, &fakeAktivitas{}), repo.id); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(email.penerima(), c.want) {
				t.Fatalf("penerima = %v, seharusnya %v", email.penerima(), c.want)
			}
			for _, s := range email.terkirim {
				if s.Judul != c.judul {
					t.Errorf("judul = %q, seharusnya %q", s.Judul, c.judul)
				}
			}
		})
	}
}

func TestEmailTidakTerkirimKalauGagal(t *testing.T) {
	andi := uuid.New()
	jadwal := JadwalPertemuan{Tanggal: hariIniWIB(time.Now()).AddDate(0, 0, 1), MulaiMenit: 14 * 60, DurasiMenit: 90}
	repo := &fakeUbahRepo{
		id:           uuid.New(),
		status:       "terjadwal",
		jadwal:       jadwal,
		tutor:        []uuid.UUID{andi},
		bentrokTutor: true,
		email:        PertemuanEmail{JadwalPertemuan: jadwal, Tutor: []PenerimaEmail{{ID: andi, Email: "andi"}}},
	}
	lusa := jadwal.Tanggal.AddDate(0, 0, 1)
	email := &fakeEmail{}

	_, err := NewService(repo, nil, email, &fakeAktivitas{}).UbahPertemuan(context.Background(), identity.Actor{IsOwner: true}, UbahPertemuan{PertemuanID: repo.id, Tanggal: &lusa})
	if err == nil {
		t.Fatal("seharusnya ditolak karena bentrok")
	}
	if len(email.terkirim) > 0 {
		t.Errorf("email terkirim padahal gagal: %v", email.penerima())
	}
}

func TestIsiEmailPertemuan(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	lama := PertemuanEmail{
		JadwalPertemuan: JadwalPertemuan{Tanggal: time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC), MulaiMenit: 14 * 60, DurasiMenit: 90},
		ID:              id,
		NamaMapel:       "Matematika",
		Lokasi:          "Kopkit",
		Siswa:           []string{"Dimas", "Rani"},
	}
	tutor := PenerimaEmail{Nickname: "Andi", Email: "andi@gmail.com", Role: "tutor"}

	s := suratJadwalBaru(lama, tutor)
	if s.Cuplikan != "Matematika, Sen 4 Jan 14.00 di Kopkit, 2 siswa" {
		t.Errorf("cuplikan = %q", s.Cuplikan)
	}
	if s.Tujuan != "/tutor/pertemuan/"+id.String() {
		t.Errorf("tujuan = %q", s.Tujuan)
	}
	want := []mailer.Baris{
		{Label: "Mapel", Nilai: "Matematika"},
		{Label: "Tanggal", Nilai: "Sen, 4 Jan 2027"},
		{Label: "Jam", Nilai: "14.00 – 15.30"},
		{Label: "Lokasi", Nilai: "Kopkit"},
		{Label: "Siswa", Nilai: "2 siswa", Tambahan: "Dimas, Rani"},
	}
	if !slices.Equal(s.Rincian, want) {
		t.Errorf("rincian = %+v", s.Rincian)
	}

	baru := lama
	baru.Tanggal = time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	baru.DurasiMenit = 60
	s = suratJadwalDiubah(lama, baru, tutor)
	if s.Cuplikan != "Matematika jadi Sel 5 Jan 14.00 di Kopkit" {
		t.Errorf("cuplikan = %q", s.Cuplikan)
	}
	want[1] = mailer.Baris{Label: "Tanggal", Lama: "Sen, 4 Jan 2027", Nilai: "Sel, 5 Jan 2027"}
	want[2] = mailer.Baris{Label: "Jam", Lama: "14.00 – 15.30", Nilai: "14.00 – 15.00"}
	if !slices.Equal(s.Rincian, want) {
		t.Errorf("rincian = %+v", s.Rincian)
	}

	tanpaLokasi := lama
	tanpaLokasi.Lokasi = ""
	s = suratDibatalkan(tanpaLokasi, PenerimaEmail{Role: "owner"})
	if s.Cuplikan != "Matematika, Sen 4 Jan 14.00 dibatalkan" || s.Tujuan != "/owner/pertemuan" || len(s.Rincian) != 4 {
		t.Errorf("surat batal = %+v", s)
	}

	s = suratDihapus(lama, tutor)
	if s.Cuplikan != "Matematika, Sen 4 Jan 14.00 dihapus" || s.Isi != "Pertemuan ini dihapus dari jadwal kamu." || s.Tujuan != "/tutor/pertemuan" {
		t.Errorf("surat hapus = %+v", s)
	}
}

func TestRingkasSiswa(t *testing.T) {
	banyak := make([]string, 30)
	for i := range banyak {
		banyak[i] = "Siswa"
	}
	cases := []struct {
		nama []string
		want string
	}{
		{nama: nil, want: ""},
		{nama: []string{"Rani"}, want: "Rani"},
		{nama: []string{"Rani", "Dimas", "Sari"}, want: "Rani, Dimas, Sari"},
		{nama: []string{"Rani", "Dimas", "Sari", "Tono"}, want: "Rani, Dimas, Sari, dan 1 lainnya"},
		{nama: banyak, want: "Siswa, Siswa, Siswa, dan 27 lainnya"},
	}
	for _, c := range cases {
		if got := ringkasSiswa(c.nama); got != c.want {
			t.Errorf("%d siswa = %q, seharusnya %q", len(c.nama), got, c.want)
		}
	}
}
