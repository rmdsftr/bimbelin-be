package pertemuan

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

type fakePertemuanRepo struct {
	repository
	id       uuid.UUID
	status   string
	absensi  *time.Time
	keuangan KeuanganPertemuan
	dinilai  string
	errs     map[string]error
	ada      bool
	foto     []string
	progres  DataProgres
	jadwal   JadwalPertemuan
}

func (r *fakePertemuanRepo) WithTx(ctx context.Context, name string, fn func(repository) error) error {
	ada, foto := r.ada, slices.Clone(r.foto)
	err := fn(r)
	if err == nil {
		err = r.errs["Commit"]
	}
	if err != nil {
		r.ada, r.foto = ada, foto
	}
	return err
}

func (r *fakePertemuanRepo) LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error) {
	if id != r.id || !r.ada {
		return PertemuanTerkunci{}, ErrPertemuanTidakDitemukan
	}
	return PertemuanTerkunci{JadwalPertemuan: r.jadwal, Status: r.status}, r.errs["LockPertemuan"]
}

func (r *fakePertemuanRepo) GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error) {
	progres := r.progres
	progres.AbsensiAt = r.absensi
	return progres, r.errs["GetProgres"]
}

func (r *fakePertemuanRepo) UbahStatus(ctx context.Context, id uuid.UUID, status string) error {
	r.status = status
	return nil
}

func (r *fakePertemuanRepo) FinalkanPenilaian(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (r *fakePertemuanRepo) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error) {
	return DataDetail{Pertemuan: DataPertemuan{ID: id}}, nil
}

func (r *fakePertemuanRepo) GetPertemuanEmail(ctx context.Context, id uuid.UUID) (PertemuanEmail, error) {
	return PertemuanEmail{JadwalPertemuan: r.jadwal, ID: id}, nil
}

func (r *fakePertemuanRepo) HitungDokumentasi(ctx context.Context, id uuid.UUID) (int64, error) {
	return int64(len(r.foto)), nil
}

func (r *fakePertemuanRepo) CariKeuangan(ctx context.Context, id uuid.UUID) (KeuanganPertemuan, error) {
	return r.keuangan, r.errs["CariKeuangan"]
}

func (r *fakePertemuanRepo) CariSiswaDinilai(ctx context.Context, id uuid.UUID) (string, error) {
	return r.dinilai, r.errs["CariSiswaDinilai"]
}

func (r *fakePertemuanRepo) HapusSemuaDokumentasi(ctx context.Context, id uuid.UUID) ([]string, error) {
	if err := r.errs["HapusSemuaDokumentasi"]; err != nil {
		return nil, err
	}
	foto := r.foto
	r.foto = nil
	return foto, nil
}

func (r *fakePertemuanRepo) HapusPertemuan(ctx context.Context, id uuid.UUID) error {
	if err := r.errs["HapusPertemuan"]; err != nil {
		return err
	}
	r.ada = false
	return nil
}

type fakeFoto struct {
	PenyimpananFoto
	err     error
	dihapus []string
}

func (f *fakeFoto) HapusBanyak(ctx context.Context, keys []string) error {
	f.dihapus = append(f.dihapus, keys...)
	return f.err
}

func TestHapusPertemuan(t *testing.T) {
	sekarang := time.Now()
	errDatabase := errors.New("database gagal")
	foto := []string{"dokumentasi/a.jpg", "dokumentasi/b.jpg"}

	cases := []struct {
		test       string
		idLain     bool
		status     string
		absensi    *time.Time
		keuangan   KeuanganPertemuan
		dinilai    string
		foto       []string
		repoErr    map[string]error
		fotoErr    error
		wantErr    error
		wantStatus int
	}{
		{
			test: "berhasil hapus pertemuan terjadwal beserta fotonya",
			foto: foto,
		},
		{
			test: "berhasil hapus pertemuan terjadwal tanpa foto",
		},
		{
			test:   "berhasil hapus pertemuan batal",
			status: statusBatal,
		},
		{
			test:    "berhasil walau foto gagal dihapus dari penyimpanan",
			foto:    foto,
			fotoErr: errors.New("r2 gagal"),
		},
		{
			test:       "ditolak kalau pertemuan tidak ditemukan",
			idLain:     true,
			foto:       foto,
			wantErr:    ErrPertemuanTidakDitemukan,
			wantStatus: http.StatusNotFound,
		},
		{
			test:       "ditolak kalau pertemuan sudah selesai",
			status:     statusSelesai,
			foto:       foto,
			wantErr:    ErrPertemuanSelesai,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau pertemuan sudah diabsen",
			absensi:    &sekarang,
			foto:       foto,
			wantErr:    ErrPertemuanSudahAbsensi,
			wantStatus: http.StatusBadRequest,
		},
		{
			test:       "ditolak kalau ada siswa yang sudah dinilai walau absensi kosong",
			dinilai:    "Budi",
			foto:       foto,
			wantErr:    &SiswaSudahDinilai{Nama: "Budi"},
			wantStatus: http.StatusConflict,
		},
		{
			test:       "ditolak kalau pertemuan batal punya siswa yang sudah dinilai",
			status:     statusBatal,
			dinilai:    "Budi",
			wantErr:    &SiswaSudahDinilai{Nama: "Budi"},
			wantStatus: http.StatusConflict,
		},
		{
			test:       "ditolak kalau ada siswa yang sudah ditagih",
			keuangan:   KeuanganPertemuan{SiswaDitagih: "Budi"},
			foto:       foto,
			wantErr:    &SiswaSudahDitagih{Nama: "Budi"},
			wantStatus: http.StatusConflict,
		},
		{
			test:       "ditolak kalau ada honor tutor yang sudah diproses",
			keuangan:   KeuanganPertemuan{TutorHonorDiproses: "Andi"},
			foto:       foto,
			wantErr:    &HonorTutorSudahDiproses{Nama: "Andi"},
			wantStatus: http.StatusConflict,
		},
		{
			test:    "gagal kunci pertemuan",
			foto:    foto,
			repoErr: map[string]error{"LockPertemuan": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal ambil progres",
			foto:    foto,
			repoErr: map[string]error{"GetProgres": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal cek keuangan",
			foto:    foto,
			repoErr: map[string]error{"CariKeuangan": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal cek penilaian",
			foto:    foto,
			repoErr: map[string]error{"CariSiswaDinilai": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal hapus dokumentasi",
			foto:    foto,
			repoErr: map[string]error{"HapusSemuaDokumentasi": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal hapus pertemuan",
			foto:    foto,
			repoErr: map[string]error{"HapusPertemuan": errDatabase},
			wantErr: errDatabase,
		},
		{
			test:    "gagal commit",
			foto:    foto,
			repoErr: map[string]error{"Commit": errDatabase},
			wantErr: errDatabase,
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := &fakePertemuanRepo{
				id:       uuid.New(),
				status:   cmp.Or(c.status, "terjadwal"),
				absensi:  c.absensi,
				keuangan: c.keuangan,
				dinilai:  c.dinilai,
				errs:     c.repoErr,
				ada:      true,
				foto:     slices.Clone(c.foto),
			}
			penyimpanan := &fakeFoto{err: c.fotoErr}
			id := repo.id
			if c.idLain {
				id = uuid.New()
			}

			err := NewService(repo, penyimpanan, &fakeEmail{}, &fakeAktivitas{}).HapusPertemuan(context.Background(), identity.Actor{IsOwner: true}, id)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if c.wantErr != nil {
				if !repo.ada || !slices.Equal(repo.foto, c.foto) {
					t.Errorf("data berubah padahal gagal: ada %t, foto %v", repo.ada, repo.foto)
				}
				if len(penyimpanan.dihapus) > 0 {
					t.Errorf("foto %v terhapus dari penyimpanan padahal gagal", penyimpanan.dihapus)
				}
				var appErr *httpx.AppError
				if c.wantStatus != 0 && (!errors.As(errorHapusPertemuan(err), &appErr) || appErr.Code() != c.wantStatus) {
					t.Errorf("respons = %+v, seharusnya status %d", appErr, c.wantStatus)
				}
				return
			}

			if repo.ada {
				t.Error("pertemuan masih ada")
			}
			if !slices.Equal(penyimpanan.dihapus, c.foto) {
				t.Errorf("foto dihapus dari penyimpanan = %v, seharusnya %v", penyimpanan.dihapus, c.foto)
			}
		})
	}
}

func TestUbahStatusPertemuan(t *testing.T) {
	sekarang := time.Now()
	lengkap := DataProgres{AdaMateri: true, TotalPenilaian: 2, SudahKomponen: 2, SudahDinilai: 2, JumlahDokumentasi: 1}
	foto := []string{"dokumentasi/a.jpg"}

	cases := []struct {
		test       string
		status     string
		absensi    *time.Time
		progres    DataProgres
		keuangan   KeuanganPertemuan
		dinilai    string
		wantErr    error
		wantStatus int
		dihapus    []string
	}{
		{test: "batal sebelum absensi", status: statusBatal, dihapus: foto},
		{test: "batal setelah absensi selama belum dinilai", status: statusBatal, absensi: &sekarang, dihapus: foto},
		{
			test:       "batal ditolak kalau sudah ada yang dinilai",
			status:     statusBatal,
			absensi:    &sekarang,
			dinilai:    "Budi",
			wantErr:    &SiswaSudahDinilai{Nama: "Budi"},
			wantStatus: http.StatusConflict,
		},
		{
			test:       "batal ditolak kalau sudah ada yang ditagih",
			status:     statusBatal,
			absensi:    &sekarang,
			keuangan:   KeuanganPertemuan{SiswaDitagih: "Budi"},
			wantErr:    &SiswaSudahDitagih{Nama: "Budi"},
			wantStatus: http.StatusConflict,
		},
		{test: "selesai kalau semua progres terisi", status: statusSelesai, absensi: &sekarang, progres: lengkap},
		{
			test:   "selesai ditolak dan kekurangannya disebut sesuai urutan progres",
			status: statusSelesai,
			progres: DataProgres{
				TotalPenilaian: 2,
				SudahKomponen:  1,
			},
			wantErr: &ProgresBelumLengkap{Kurang: []string{
				"materi belum diisi",
				"komponen penilaian baru 1 dari 2",
				"dokumentasi belum ada",
				"absensi belum diisi",
				"penilaian siswa baru 0 dari 2",
			}},
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := &fakePertemuanRepo{
				id:       uuid.New(),
				status:   "terjadwal",
				absensi:  c.absensi,
				progres:  c.progres,
				keuangan: c.keuangan,
				dinilai:  c.dinilai,
				ada:      true,
				foto:     slices.Clone(foto),
			}
			penyimpanan := &fakeFoto{}

			_, err := NewService(repo, penyimpanan, &fakeEmail{}, &fakeAktivitas{}).UbahStatusPertemuan(context.Background(), identity.Actor{IsOwner: true}, repo.id, c.status)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if !slices.Equal(penyimpanan.dihapus, c.dihapus) {
				t.Errorf("foto dihapus = %v, seharusnya %v", penyimpanan.dihapus, c.dihapus)
			}
			if c.wantErr != nil {
				cekStatusHTTP(t, errorUbahStatus(err), c.wantStatus)
				if repo.status != "terjadwal" {
					t.Errorf("status berubah jadi %s padahal ditolak", repo.status)
				}
				return
			}
			if repo.status != c.status {
				t.Errorf("status = %s, seharusnya %s", repo.status, c.status)
			}
		})
	}
}

func TestCekSudahMulai(t *testing.T) {
	jadwal := JadwalPertemuan{Tanggal: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), MulaiMenit: 14 * 60, DurasiMenit: 60}
	belum := &SesiBelumMulai{Tanggal: "2026-12-28", JamMulai: "14:00"}
	cases := []struct {
		test     string
		sekarang time.Time
		wantErr  error
	}{
		{test: "setengah jam sebelum mulai", sekarang: time.Date(2026, 12, 28, 13, 30, 0, 0, zonaWIB), wantErr: belum},
		{test: "satu detik sebelum mulai", sekarang: time.Date(2026, 12, 28, 13, 59, 59, 0, zonaWIB), wantErr: belum},
		{test: "jam yang sama sehari sebelumnya", sekarang: time.Date(2026, 12, 27, 15, 0, 0, 0, zonaWIB), wantErr: belum},
		{test: "tepat jam mulai", sekarang: time.Date(2026, 12, 28, 14, 0, 0, 0, zonaWIB)},
		{test: "tepat jam mulai walau server memakai UTC", sekarang: time.Date(2026, 12, 28, 7, 0, 0, 0, time.UTC)},
		{test: "setelah jam selesai", sekarang: time.Date(2026, 12, 28, 18, 0, 0, 0, zonaWIB)},
		{test: "besoknya", sekarang: time.Date(2026, 12, 29, 8, 0, 0, 0, zonaWIB)},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if err := cekSudahMulai(jadwal, c.sekarang); !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
		})
	}
}

func TestUploadDokumentasiSebelumMulai(t *testing.T) {
	besok := hariIniWIB(time.Now()).AddDate(0, 0, 1)
	repo := &fakePertemuanRepo{
		id:     uuid.New(),
		status: "terjadwal",
		ada:    true,
		jadwal: JadwalPertemuan{Tanggal: besok, MulaiMenit: 8 * 60, DurasiMenit: 60},
	}
	owner := identity.Actor{IsOwner: true}

	err := cekUploadDokumentasi(context.Background(), repo, owner, repo.id, 1)
	if !sameError(err, &SesiBelumMulai{Tanggal: besok.Format("2006-01-02"), JamMulai: "08:00"}) {
		t.Fatalf("error = %v, seharusnya ditolak karena belum mulai", err)
	}
	cekStatusHTTP(t, errorUploadDokumentasi(err), http.StatusBadRequest)

	repo.jadwal.Tanggal = besok.AddDate(0, 0, -2)
	if err := cekUploadDokumentasi(context.Background(), repo, owner, repo.id, 1); err != nil {
		t.Fatalf("error = %v, seharusnya boleh setelah sesi mulai", err)
	}
}
