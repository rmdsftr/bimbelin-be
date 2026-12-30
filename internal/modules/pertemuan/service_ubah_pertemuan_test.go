package pertemuan

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

type fakeUbahRepo struct {
	repository
	id           uuid.UUID
	status       string
	jadwal       JadwalPertemuan
	tutor        []uuid.UUID
	siswa        []uuid.UUID
	bukanAjaran  []uuid.UUID
	cekDiajar    []uuid.UUID
	absensi      *time.Time
	foto         int64
	bentrokTutor bool
	bentrokSiswa bool
	cekBentrok   []JadwalPertemuan
	kecuali      []uuid.UUID
	langkah      []string
	tersimpan    *JadwalPertemuan
	ubah         UbahPertemuan
	email        PertemuanEmail
}

func (r *fakeUbahRepo) catat(langkah string) {
	r.langkah = append(r.langkah, langkah)
}

func (r *fakeUbahRepo) WithTx(ctx context.Context, name string, fn func(repository) error) error {
	return fn(r)
}

func (r *fakeUbahRepo) LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error) {
	if id != r.id {
		return PertemuanTerkunci{}, ErrPertemuanTidakDitemukan
	}
	return PertemuanTerkunci{JadwalPertemuan: r.jadwal, MapelID: 1, Status: r.status}, nil
}

func (r *fakeUbahRepo) ListTutorID(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	return r.tutor, nil
}

func (r *fakeUbahRepo) ListSiswaID(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	return r.siswa, nil
}

func (r *fakeUbahRepo) LockTutorTerdaftar(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	r.catat("kunci tutor")
	return r.tutor, nil
}

func (r *fakeUbahRepo) LockSiswaTerdaftar(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	r.catat("kunci siswa")
	return r.siswa, nil
}

func (r *fakeUbahRepo) CariBentrokTutor(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error) {
	r.catat("bentrok tutor")
	r.kecuali = append(r.kecuali, kecuali)
	r.cekBentrok = append(r.cekBentrok, j)
	return BentrokJadwal{Nama: "Andi"}, r.bentrokTutor && slices.Equal(ids, r.tutor), nil
}

func (r *fakeUbahRepo) CariBentrokSiswa(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error) {
	r.catat("bentrok siswa")
	r.kecuali = append(r.kecuali, kecuali)
	r.cekBentrok = append(r.cekBentrok, j)
	return BentrokJadwal{Nama: "Budi"}, r.bentrokSiswa, nil
}

func (r *fakeUbahRepo) UbahPertemuan(ctx context.Context, j JadwalPertemuan, u UbahPertemuan) error {
	r.tersimpan = &j
	r.ubah = u
	return nil
}

func (r *fakeUbahRepo) GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error) {
	return DataProgres{AbsensiAt: r.absensi, JumlahDokumentasi: r.foto}, nil
}

func (r *fakeUbahRepo) CariKeuangan(ctx context.Context, id uuid.UUID) (KeuanganPertemuan, error) {
	return KeuanganPertemuan{}, nil
}

func (r *fakeUbahRepo) CariSiswaDinilai(ctx context.Context, id uuid.UUID) (string, error) {
	return "", nil
}

func (r *fakeUbahRepo) HapusSemuaDokumentasi(ctx context.Context, id uuid.UUID) ([]string, error) {
	return nil, nil
}

func (r *fakeUbahRepo) UbahStatus(ctx context.Context, id uuid.UUID, status string) error {
	r.catat("ubah status")
	return nil
}

func (r *fakeUbahRepo) HapusPertemuan(ctx context.Context, id uuid.UUID) error {
	r.catat("hapus pertemuan")
	return nil
}

func (r *fakeUbahRepo) LockCalonSiswa(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonSiswa, error) {
	calon := make([]CalonSiswa, 0, len(ids))
	for _, id := range ids {
		tarif := uang(50_000)
		calon = append(calon, CalonSiswa{ID: id, Nama: "Citra", Aktif: true, Tarif: &tarif})
	}
	return calon, nil
}

func (r *fakeUbahRepo) ListSiswaDiajar(ctx context.Context, tutorID uuid.UUID, mapelID int64, ids []uuid.UUID) ([]uuid.UUID, error) {
	r.cekDiajar = append(r.cekDiajar, tutorID)
	return slices.DeleteFunc(slices.Clone(ids), func(id uuid.UUID) bool { return slices.Contains(r.bukanAjaran, id) }), nil
}

func (r *fakeUbahRepo) TambahSiswa(ctx context.Context, id uuid.UUID, siswa []SiswaBaru) error {
	r.catat("tambah siswa")
	return nil
}

func (r *fakeUbahRepo) GetSiswaUntukHapus(ctx context.Context, id, siswaID uuid.UUID) (SiswaUntukHapus, error) {
	return SiswaUntukHapus{ID: siswaID, Nama: "Budi", JumlahSiswa: int64(len(r.siswa))}, nil
}

func (r *fakeUbahRepo) HapusSiswa(ctx context.Context, s SiswaUntukHapus) error {
	r.catat("hapus siswa")
	return nil
}

func (r *fakeUbahRepo) HitungRingkasan(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (r *fakeUbahRepo) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error) {
	return DataDetail{Pertemuan: DataPertemuan{ID: id, NamaMapel: r.email.NamaMapel, JadwalPertemuan: r.jadwal}}, nil
}

func (r *fakeUbahRepo) GetPertemuanEmail(ctx context.Context, id uuid.UUID) (PertemuanEmail, error) {
	return r.email, nil
}

func TestUbahPertemuan(t *testing.T) {
	hariIni := hariIniWIB(time.Now())
	kemarin := hariIni.AddDate(0, 0, -1)
	besok := hariIni.AddDate(0, 0, 1)
	lama := JadwalPertemuan{Tanggal: hariIni, MulaiMenit: 15 * 60, DurasiMenit: 90}
	lewat := JadwalPertemuan{Tanggal: kemarin, MulaiMenit: 15 * 60, DurasiMenit: 90}
	jam := func(menit int) *int { return &menit }
	durasi := func(menit int16) *int16 { return &menit }
	teks := func(s string) *string { return &s }
	sekarang := time.Now()

	cases := []struct {
		test         string
		status       string
		jadwal       JadwalPertemuan
		ubah         UbahPertemuan
		absensi      *time.Time
		foto         int64
		bentrokTutor bool
		bentrokSiswa bool
		want         JadwalPertemuan
		tanpaBentrok bool
		wantErr      error
		wantStatus   int
	}{
		{
			test:   "tanggal diganti, jam dan durasi tetap",
			jadwal: lama,
			ubah:   UbahPertemuan{Tanggal: &besok},
			want:   JadwalPertemuan{Tanggal: besok, MulaiMenit: 15 * 60, DurasiMenit: 90},
		},
		{
			test:   "tanggal yang sudah lewat boleh diganti ke hari ini",
			jadwal: lewat,
			ubah:   UbahPertemuan{Tanggal: &hariIni},
			want:   lama,
		},
		{
			test:   "jam diganti walau tanggalnya sudah lewat",
			jadwal: lewat,
			ubah:   UbahPertemuan{MulaiMenit: jam(16 * 60)},
			want:   JadwalPertemuan{Tanggal: kemarin, MulaiMenit: 16 * 60, DurasiMenit: 90},
		},
		{
			test:   "durasi pas sampai tengah malam",
			jadwal: lama,
			ubah:   UbahPertemuan{DurasiMenit: durasi(9 * 60)},
			want:   JadwalPertemuan{Tanggal: hariIni, MulaiMenit: 15 * 60, DurasiMenit: 9 * 60},
		},
		{
			test:         "lokasi dan catatan tidak memicu cek bentrok",
			jadwal:       lama,
			ubah:         UbahPertemuan{Lokasi: teks("Online"), SetCatatan: true},
			bentrokTutor: true,
			want:         lama,
			tanpaBentrok: true,
		},
		{
			test:         "jadwal yang sama tidak memicu cek bentrok",
			jadwal:       lewat,
			ubah:         UbahPertemuan{Tanggal: &kemarin, MulaiMenit: jam(15 * 60)},
			bentrokTutor: true,
			want:         lewat,
			tanpaBentrok: true,
		},
		{
			test:         "lokasi dan catatan tetap bisa diubah setelah ada foto dan absensi",
			jadwal:       lewat,
			ubah:         UbahPertemuan{Tanggal: &kemarin, Lokasi: teks("Online"), SetCatatan: true},
			absensi:      &sekarang,
			foto:         2,
			want:         lewat,
			tanpaBentrok: true,
		},
		{
			test:       "tanggal ditolak kalau sudah ada foto",
			jadwal:     lama,
			ubah:       UbahPertemuan{Tanggal: &besok},
			foto:       1,
			wantErr:    ErrJadwalTerkunci,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "jam mulai ditolak kalau sudah absensi",
			jadwal:     lama,
			ubah:       UbahPertemuan{MulaiMenit: jam(16 * 60)},
			absensi:    &sekarang,
			wantErr:    ErrJadwalTerkunci,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "durasi ditolak kalau sudah absensi",
			jadwal:     lama,
			ubah:       UbahPertemuan{DurasiMenit: durasi(60), Lokasi: teks("Online")},
			absensi:    &sekarang,
			wantErr:    ErrJadwalTerkunci,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau tanggal baru sudah lewat",
			jadwal:     lama,
			ubah:       UbahPertemuan{Tanggal: &kemarin},
			wantErr:    ErrTanggalLewat,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau durasi baru melewati tengah malam",
			jadwal:     lama,
			ubah:       UbahPertemuan{DurasiMenit: durasi(9*60 + 1)},
			wantErr:    ErrLewatTengahMalam,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau jam baru melewati tengah malam",
			jadwal:     lama,
			ubah:       UbahPertemuan{MulaiMenit: jam(23 * 60)},
			wantErr:    ErrLewatTengahMalam,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:         "ditolak kalau tutor bentrok",
			jadwal:       lama,
			ubah:         UbahPertemuan{Tanggal: &besok},
			bentrokTutor: true,
			wantErr:      &JadwalBentrok{Jenis: "tutor", Nama: "Andi", Mulai: "00:00", Selesai: "00:00"},
			wantStatus:   http.StatusConflict,
		},
		{
			test:         "ditolak kalau siswa bentrok",
			jadwal:       lama,
			ubah:         UbahPertemuan{Tanggal: &besok},
			bentrokSiswa: true,
			wantErr:      &JadwalBentrok{Jenis: "siswa", Nama: "Budi", Mulai: "00:00", Selesai: "00:00"},
			wantStatus:   http.StatusConflict,
		},
		{
			test:       "ditolak kalau sudah selesai",
			status:     statusSelesai,
			jadwal:     lama,
			ubah:       UbahPertemuan{Tanggal: &besok},
			wantErr:    ErrPertemuanSelesai,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau sudah batal",
			status:     statusBatal,
			jadwal:     lama,
			ubah:       UbahPertemuan{Lokasi: teks("Online")},
			wantErr:    ErrPertemuanBatal,
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			tutor := uuid.New()
			repo := &fakeUbahRepo{
				id:           uuid.New(),
				status:       c.status,
				jadwal:       c.jadwal,
				tutor:        []uuid.UUID{tutor},
				siswa:        []uuid.UUID{uuid.New()},
				absensi:      c.absensi,
				foto:         c.foto,
				bentrokTutor: c.bentrokTutor,
				bentrokSiswa: c.bentrokSiswa,
			}
			c.ubah.PertemuanID = repo.id

			_, err := NewService(repo, nil, &fakeEmail{}, &fakeAktivitas{}).UbahPertemuan(context.Background(), identity.Actor{UserID: tutor}, c.ubah)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if c.wantErr != nil {
				cekStatusHTTP(t, errorUbahPertemuan(err), c.wantStatus)
				if repo.tersimpan != nil {
					t.Error("pertemuan tersimpan padahal ditolak")
				}
				return
			}
			if repo.tersimpan == nil || *repo.tersimpan != c.want {
				t.Fatalf("jadwal tersimpan = %+v, seharusnya %+v", repo.tersimpan, c.want)
			}
			if c.tanpaBentrok {
				if len(repo.langkah) > 0 {
					t.Errorf("langkah = %v, seharusnya tidak ada cek bentrok", repo.langkah)
				}
				return
			}
			urutan := []string{"kunci tutor", "kunci siswa", "bentrok tutor", "bentrok siswa"}
			if !slices.Equal(repo.langkah, urutan) {
				t.Errorf("langkah = %v, seharusnya %v", repo.langkah, urutan)
			}
			for i, j := range repo.cekBentrok {
				if j != c.want || repo.kecuali[i] != repo.id {
					t.Errorf("cek bentrok %+v kecuali %s, seharusnya %+v kecuali %s", j, repo.kecuali[i], c.want, repo.id)
				}
			}
		})
	}
}

func TestAksesKelolaPertemuan(t *testing.T) {
	andi, budi := uuid.New(), uuid.New()
	besok := hariIniWIB(time.Now()).AddDate(0, 0, 1)
	siswa := []uuid.UUID{uuid.New(), uuid.New()}

	aksi := map[string]struct {
		jalankan func(s *Service, a identity.Actor, id uuid.UUID) error
		respons  func(error) error
	}{
		"edit": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID) error {
				_, err := s.UbahPertemuan(context.Background(), a, UbahPertemuan{PertemuanID: id, Tanggal: &besok})
				return err
			},
			respons: errorUbahPertemuan,
		},
		"batal": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID) error {
				_, err := s.UbahStatusPertemuan(context.Background(), a, id, statusBatal)
				return err
			},
			respons: errorUbahStatus,
		},
		"hapus": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID) error {
				return s.HapusPertemuan(context.Background(), a, id)
			},
			respons: errorHapusPertemuan,
		},
		"tambah siswa": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID) error {
				_, err := s.TambahSiswaPertemuan(context.Background(), a, id, []uuid.UUID{uuid.New()})
				return err
			},
			respons: errorTambahSiswa,
		},
		"hapus siswa": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID) error {
				_, err := s.HapusSiswaPertemuan(context.Background(), a, id, siswa[0])
				return err
			},
			respons: errorHapusSiswa,
		},
	}
	pelaku := []struct {
		test    string
		actor   identity.Actor
		tutor   []uuid.UUID
		wantErr error
	}{
		{test: "satu-satunya tutor boleh", actor: identity.Actor{UserID: andi}, tutor: []uuid.UUID{andi}},
		{test: "owner boleh walau tutornya dua", actor: identity.Actor{UserID: uuid.New(), IsOwner: true}, tutor: []uuid.UUID{andi, budi}},
		{test: "salah satu dari dua tutor ditolak", actor: identity.Actor{UserID: andi}, tutor: []uuid.UUID{andi, budi}, wantErr: ErrTutorLebihDariSatu},
		{test: "tutor lain ditolak", actor: identity.Actor{UserID: budi}, tutor: []uuid.UUID{andi}, wantErr: ErrBukanTutorPertemuan},
	}

	for nama, a := range aksi {
		for _, p := range pelaku {
			t.Run(nama+" "+p.test, func(t *testing.T) {
				repo := &fakeUbahRepo{id: uuid.New(), status: "terjadwal", tutor: p.tutor, siswa: siswa}
				err := a.jalankan(NewService(repo, &fakeFoto{}, &fakeEmail{}, &fakeAktivitas{}), p.actor, repo.id)
				if !sameError(err, p.wantErr) {
					t.Fatalf("error = %v, seharusnya %v", err, p.wantErr)
				}
				if p.wantErr == nil {
					return
				}
				cekStatusHTTP(t, a.respons(err), http.StatusForbidden)
				if len(repo.langkah) > 0 || repo.tersimpan != nil {
					t.Errorf("data berubah padahal ditolak: %v", repo.langkah)
				}
			})
		}
	}
}

func TestTambahSiswaSetelahAbsensi(t *testing.T) {
	tutor := uuid.New()
	sekarang := time.Now()
	for _, a := range []identity.Actor{{UserID: tutor}, {UserID: uuid.New(), IsOwner: true}} {
		repo := &fakeUbahRepo{
			id:      uuid.New(),
			status:  "terjadwal",
			tutor:   []uuid.UUID{tutor},
			siswa:   []uuid.UUID{uuid.New()},
			absensi: &sekarang,
		}
		_, err := NewService(repo, nil, &fakeEmail{}, &fakeAktivitas{}).TambahSiswaPertemuan(context.Background(), a, repo.id, []uuid.UUID{uuid.New()})
		if !errors.Is(err, ErrPertemuanSudahAbsensi) {
			t.Fatalf("owner %t: error = %v, seharusnya %v", a.IsOwner, err, ErrPertemuanSudahAbsensi)
		}
		cekStatusHTTP(t, errorTambahSiswa(err), http.StatusBadRequest)
		if len(repo.langkah) > 0 {
			t.Errorf("owner %t: siswa ditambahkan padahal sudah absensi", a.IsOwner)
		}
	}
}

func bacaUbah(t *testing.T, isi string) UbahPertemuanRequest {
	t.Helper()
	var body UbahPertemuanRequest
	if err := json.Unmarshal([]byte(isi), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestValidasiUbahPertemuan(t *testing.T) {
	id := uuid.New()
	cases := []struct {
		test  string
		body  string
		pesan string
	}{
		{test: "tidak ada field", body: `{}`, pesan: "Tidak ada data yang diubah"},
		{test: "tanggal kosong", body: `{"tanggal":" "}`, pesan: "Tanggal wajib diisi"},
		{test: "tanggal null", body: `{"tanggal":null}`, pesan: "Tanggal wajib diisi"},
		{test: "tanggal salah format", body: `{"tanggal":"29-12-2026"}`, pesan: "Format tanggal harus YYYY-MM-DD"},
		{test: "jam kosong", body: `{"jam_mulai":""}`, pesan: "Jam mulai wajib diisi"},
		{test: "jam salah format", body: `{"jam_mulai":"25:00"}`, pesan: "Format jam mulai harus HH:MM"},
		{test: "durasi null", body: `{"durasi_menit":null}`, pesan: "Durasi wajib diisi"},
		{test: "durasi minus", body: `{"durasi_menit":-1}`, pesan: "Durasi minimal 1 menit"},
		{test: "lokasi null", body: `{"lokasi":null}`, pesan: "Lokasi wajib diisi"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			_, err := validasiUbahPertemuan(id, bacaUbah(t, c.body))
			var appErr *httpx.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("err = %v, seharusnya AppError", err)
			}
			cekStatusHTTP(t, err, http.StatusBadRequest)
			if appErr.Reason != c.pesan {
				t.Errorf("pesan = %q, seharusnya %q", appErr.Reason, c.pesan)
			}
		})
	}

	u, err := validasiUbahPertemuan(id, bacaUbah(t, `{"catatan":"  "}`))
	if err != nil {
		t.Fatal(err)
	}
	if !u.SetCatatan || u.Catatan != nil || u.Tanggal != nil || u.MulaiMenit != nil || u.DurasiMenit != nil || u.Lokasi != nil {
		t.Errorf("catatan kosong = %+v, seharusnya hanya catatan yang dihapus", u)
	}

	u, err = validasiUbahPertemuan(id, bacaUbah(t, `{"jam_mulai":"16:30","lokasi":" Online "}`))
	if err != nil {
		t.Fatal(err)
	}
	if u.PertemuanID != id || u.MulaiMenit == nil || *u.MulaiMenit != 990 || u.Lokasi == nil || *u.Lokasi != "Online" || u.SetCatatan {
		t.Errorf("hasil = %+v", u)
	}
}
