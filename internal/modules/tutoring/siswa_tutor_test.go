package tutoring

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
)

type fakeAktivitas struct {
	pelaku   []uuid.UUID
	tercatat []string
}

func (f *fakeAktivitas) Catat(ctx context.Context, userID uuid.UUID, aktivitas string) {
	f.pelaku = append(f.pelaku, userID)
	f.tercatat = append(f.tercatat, aktivitas)
}

type fakeSiswaTutorRepo struct {
	repository
	perubahan PerubahanSiswaTutor
	err       error
	baru      *SiswaTutorBaru
}

func (r *fakeSiswaTutorRepo) TambahSiswaTutor(ctx context.Context, b SiswaTutorBaru) (PerubahanSiswaTutor, error) {
	r.baru = &b
	return r.perubahan, r.err
}

func (r *fakeSiswaTutorRepo) HapusSiswaTutor(ctx context.Context, siswaID uuid.UUID, mapelID int64, tutorID uuid.UUID) (PerubahanSiswaTutor, error) {
	return r.perubahan, r.err
}

func TestTambahSiswaTutor(t *testing.T) {
	owner, siswa, budi, rina := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	body := TambahSiswaTutorRequest{SiswaID: siswa.String(), MapelID: 3, TutorIDs: []string{budi.String(), rina.String()}}
	cases := []struct {
		test       string
		body       TambahSiswaTutorRequest
		repo       *fakeSiswaTutorRepo
		wantHasil  HasilTambahTutor
		wantStatus int
		wantPesan  string
		wantCatat  []string
	}{
		{test: "dua tutor baru", body: body, repo: &fakeSiswaTutorRepo{perubahan: PerubahanSiswaTutor{NamaSiswa: "Andini", NamaMapel: "Matematika", NamaTutor: []string{"Budi", "Rina"}}}, wantHasil: HasilTambahTutor{Ditambahkan: 2}, wantCatat: []string{"Menambah tutor Budi, Rina untuk Matematika Andini"}},
		{test: "salah satu sudah terdaftar", body: body, repo: &fakeSiswaTutorRepo{perubahan: PerubahanSiswaTutor{NamaSiswa: "Andini", NamaMapel: "Matematika", NamaTutor: []string{"Rina"}}}, wantHasil: HasilTambahTutor{Ditambahkan: 1, SudahTerdaftar: 1}, wantCatat: []string{"Menambah tutor Rina untuk Matematika Andini"}},
		{test: "semua sudah terdaftar", body: body, repo: &fakeSiswaTutorRepo{}, wantHasil: HasilTambahTutor{SudahTerdaftar: 2}},
		{test: "siswa tidak valid", body: TambahSiswaTutorRequest{SiswaID: "abc", MapelID: 3, TutorIDs: body.TutorIDs}, wantStatus: http.StatusBadRequest, wantPesan: "siswa_id tidak valid"},
		{test: "mapel kosong", body: TambahSiswaTutorRequest{SiswaID: siswa.String(), TutorIDs: body.TutorIDs}, wantStatus: http.StatusBadRequest, wantPesan: "Mapel wajib dipilih"},
		{test: "tutor kosong", body: TambahSiswaTutorRequest{SiswaID: siswa.String(), MapelID: 3}, wantStatus: http.StatusBadRequest, wantPesan: "Daftar tutor tidak boleh kosong"},
		{test: "tutor dobel", body: TambahSiswaTutorRequest{SiswaID: siswa.String(), MapelID: 3, TutorIDs: []string{budi.String(), budi.String()}}, wantStatus: http.StatusBadRequest, wantPesan: "Tutor dengan id " + budi.String() + " dikirim lebih dari sekali"},
		{test: "belum punya tarif", body: body, repo: &fakeSiswaTutorRepo{err: ErrSiswaTanpaTarif}, wantStatus: http.StatusBadRequest, wantPesan: "Siswa belum punya tarif untuk mapel ini"},
		{test: "tutor tidak mengajar mapel", body: body, repo: &fakeSiswaTutorRepo{err: &TutorBukanPengajar{ID: rina}}, wantStatus: http.StatusBadRequest, wantPesan: "Tutor dengan id " + rina.String() + " tidak terdaftar di mapel ini"},
		{test: "tutor nonaktif", body: body, repo: &fakeSiswaTutorRepo{err: &TutorNonaktif{Nama: "Rina"}}, wantStatus: http.StatusBadRequest, wantPesan: "Tutor Rina sudah nonaktif"},
		{test: "siswa nonaktif", body: body, repo: &fakeSiswaTutorRepo{err: ErrSiswaNonaktif}, wantStatus: http.StatusBadRequest, wantPesan: "Siswa sudah nonaktif"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := c.repo
			if repo == nil {
				repo = &fakeSiswaTutorRepo{}
			}
			aktivitas := &fakeAktivitas{}
			hasil, err := NewService(repo, aktivitas).TambahSiswaTutor(context.Background(), owner, c.body)
			periksaError(t, err, c.wantStatus, c.wantPesan)
			periksaCatatan(t, aktivitas, owner, c.wantCatat)
			if hasil != c.wantHasil {
				t.Errorf("hasil = %+v, seharusnya %+v", hasil, c.wantHasil)
			}
			if c.repo == nil && repo.baru != nil {
				t.Error("data disimpan padahal tidak valid")
			}
			if c.repo != nil && (repo.baru.SiswaID != siswa || repo.baru.MapelID != 3 || !slices.Equal(repo.baru.TutorIDs, []uuid.UUID{budi, rina})) {
				t.Errorf("data yang disimpan = %+v", repo.baru)
			}
		})
	}
}

func TestHapusSiswaTutor(t *testing.T) {
	owner := uuid.New()
	cases := []struct {
		test       string
		repo       *fakeSiswaTutorRepo
		wantStatus int
		wantPesan  string
		wantCatat  []string
	}{
		{test: "berhasil", repo: &fakeSiswaTutorRepo{perubahan: PerubahanSiswaTutor{NamaSiswa: "Andini", NamaMapel: "Matematika", NamaTutor: []string{"Budi"}}}, wantCatat: []string{"Menghapus tutor Budi dari Matematika Andini"}},
		{test: "tidak terdaftar", repo: &fakeSiswaTutorRepo{err: ErrBukanTutorSiswa}, wantStatus: http.StatusNotFound, wantPesan: "Tutor tidak mengajar siswa ini di mapel tersebut"},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			aktivitas := &fakeAktivitas{}
			err := NewService(c.repo, aktivitas).HapusSiswaTutor(context.Background(), owner, uuid.New(), 3, uuid.New())
			periksaError(t, err, c.wantStatus, c.wantPesan)
			periksaCatatan(t, aktivitas, owner, c.wantCatat)
		})
	}
}

func periksaError(t *testing.T, err error, status int, pesan string) {
	t.Helper()
	if status == 0 {
		if err != nil {
			t.Fatalf("error = %v, seharusnya berhasil", err)
		}
		return
	}
	var appErr *httpx.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, seharusnya AppError", err)
	}
	if appErr.Code() != status || appErr.Reason != pesan {
		t.Errorf("respons = %d %q, seharusnya %d %q", appErr.Code(), appErr.Reason, status, pesan)
	}
}

func periksaCatatan(t *testing.T, aktivitas *fakeAktivitas, pelaku uuid.UUID, want []string) {
	t.Helper()
	if !slices.Equal(aktivitas.tercatat, want) {
		t.Errorf("tercatat = %q, seharusnya %q", aktivitas.tercatat, want)
	}
	for _, id := range aktivitas.pelaku {
		if id != pelaku {
			t.Errorf("pelaku = %v, seharusnya %v", id, pelaku)
		}
	}
}
