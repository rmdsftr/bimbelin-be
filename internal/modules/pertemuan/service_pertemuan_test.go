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
	return PertemuanTerkunci{Status: r.status}, r.errs["LockPertemuan"]
}

func (r *fakePertemuanRepo) GetProgres(ctx context.Context, id uuid.UUID) (DataProgres, error) {
	return DataProgres{AbsensiAt: r.absensi}, r.errs["GetProgres"]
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

			err := NewService(repo, penyimpanan).HapusPertemuan(context.Background(), id)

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
