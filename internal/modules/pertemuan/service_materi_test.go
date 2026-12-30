package pertemuan

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

type fakeMateriRepo struct {
	repository
	id        uuid.UUID
	tutorID   uuid.UUID
	status    string
	nonaktif  bool
	bahanAjar []CalonMateri
	dibuat    []MateriBaru
	terpasang []int64
	errs      map[string]error
}

func (r *fakeMateriRepo) WithTx(ctx context.Context, name string, fn func(repository) error) error {
	bahanAjar, dibuat, terpasang := slices.Clone(r.bahanAjar), slices.Clone(r.dibuat), slices.Clone(r.terpasang)
	err := fn(r)
	if err != nil {
		r.bahanAjar, r.dibuat, r.terpasang = bahanAjar, dibuat, terpasang
	}
	return err
}

func (r *fakeMateriRepo) LockPertemuanUntukMateri(ctx context.Context, id uuid.UUID) (int64, string, error) {
	if id != r.id {
		return 0, "", ErrPertemuanTidakDitemukan
	}
	return 1, r.status, nil
}

func (r *fakeMateriRepo) ListTutorID(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	return []uuid.UUID{r.tutorID}, nil
}

func (r *fakeMateriRepo) ListCalonMateri(ctx context.Context, id uuid.UUID, mapelID int64, ids []int64) ([]CalonMateri, error) {
	return r.bahanAjar, nil
}

func (r *fakeMateriRepo) CariMateriDipakaiPenilaian(ctx context.Context, id uuid.UUID, kecuali []int64) (string, bool, error) {
	return "", false, nil
}

func (r *fakeMateriRepo) GetMapel(ctx context.Context, id int64) (MapelPertemuan, error) {
	return MapelPertemuan{Nama: "Matematika", Aktif: !r.nonaktif}, nil
}

func (r *fakeMateriRepo) BuatMateri(ctx context.Context, mapelID int64, m MateriBaru) (MateriDibuat, error) {
	if err := r.errs["BuatMateri"]; err != nil {
		return MateriDibuat{}, err
	}
	id := int64(100 + len(r.dibuat))
	r.dibuat = append(r.dibuat, m)
	r.bahanAjar = append(r.bahanAjar, CalonMateri{ID: id, Topik: m.Topik, Aktif: true})
	return MateriDibuat{ID: id, Topik: m.Topik, NamaMapel: "Matematika", NamaJenjang: "SMP"}, nil
}

func (r *fakeMateriRepo) GantiMateri(ctx context.Context, id uuid.UUID, mapelID int64, ids []int64) error {
	r.terpasang = slices.Clone(ids)
	return r.errs["GantiMateri"]
}

func (r *fakeMateriRepo) ListMateri(ctx context.Context, id uuid.UUID) ([]DataMateri, error) {
	materi := make([]DataMateri, 0, len(r.terpasang))
	for i, materiID := range r.terpasang {
		materi = append(materi, DataMateri{MateriID: materiID, Urutan: int16(i + 1)})
	}
	return materi, nil
}

func TestSimpanMateriPertemuan(t *testing.T) {
	tutorID := uuid.New()
	owner := identity.Actor{UserID: uuid.New(), IsOwner: true}
	tutor := identity.Actor{UserID: tutorID}
	baru := &MateriBaru{JenjangID: 1, Topik: "Pecahan campuran"}
	errDB := errors.New("db putus")

	cases := []struct {
		test       string
		actor      identity.Actor
		status     string
		nonaktif   bool
		errs       map[string]error
		ids        []int64
		baru       *MateriBaru
		wantStatus int
		wantErr    error
		want       []int64
		wantDibuat int
	}{
		{test: "owner membuat materi baru", actor: owner, ids: []int64{1}, baru: baru, want: []int64{1, 100}, wantDibuat: 1},
		{test: "tutor membuat materi baru", actor: tutor, ids: []int64{2, 1}, baru: baru, want: []int64{2, 1, 100}, wantDibuat: 1},
		{test: "materi baru tanpa materi lain", actor: tutor, ids: []int64{}, baru: baru, want: []int64{100}, wantDibuat: 1},
		{test: "tanpa materi baru", actor: tutor, ids: []int64{2}, want: []int64{2}},
		{test: "tanpa materi baru saat mapel nonaktif", actor: tutor, nonaktif: true, ids: []int64{2}, want: []int64{2}},
		{test: "ditolak kalau bukan tutornya", actor: identity.Actor{UserID: uuid.New()}, ids: []int64{1}, baru: baru, wantStatus: http.StatusForbidden},
		{test: "ditolak kalau sudah selesai", actor: owner, status: statusSelesai, ids: []int64{1}, baru: baru, wantStatus: http.StatusBadRequest},
		{test: "ditolak kalau sudah batal", actor: owner, status: statusBatal, ids: []int64{1}, baru: baru, wantStatus: http.StatusBadRequest},
		{test: "ditolak kalau mapel nonaktif", actor: owner, nonaktif: true, ids: []int64{1}, baru: baru, wantStatus: http.StatusBadRequest},
		{test: "ditolak kalau topik sudah ada", actor: owner, errs: map[string]error{"BuatMateri": &MateriSudahAda{Topik: "Pecahan campuran"}}, ids: []int64{1}, baru: baru, wantStatus: http.StatusConflict},
		{test: "ditolak kalau jenjang tidak ada", actor: owner, errs: map[string]error{"BuatMateri": ErrJenjangTidakDitemukan}, ids: []int64{1}, baru: baru, wantStatus: http.StatusBadRequest},
		{test: "ditolak kalau materi lain tidak valid", actor: owner, ids: []int64{9}, baru: baru, wantStatus: http.StatusBadRequest},
		{test: "materi baru batal dibuat kalau gagal dipasang", actor: owner, errs: map[string]error{"GantiMateri": errDB}, ids: []int64{1}, baru: baru, wantErr: errDB},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			status := c.status
			if status == "" {
				status = "terjadwal"
			}
			repo := &fakeMateriRepo{
				id:        uuid.New(),
				tutorID:   tutorID,
				status:    status,
				nonaktif:  c.nonaktif,
				bahanAjar: []CalonMateri{{ID: 1, Topik: "Pecahan", Aktif: true}, {ID: 2, Topik: "Perkalian", Aktif: !c.nonaktif, SudahTerpasang: true}},
				terpasang: []int64{2},
				errs:      c.errs,
			}
			ids := slices.Clone(c.ids)

			aktivitas := &fakeAktivitas{}
			materi, err := NewService(repo, nil, nil, aktivitas).SimpanMateriPertemuan(context.Background(), c.actor, repo.id, ids, c.baru)

			if c.wantStatus != 0 || c.wantErr != nil {
				if err == nil {
					t.Fatal("seharusnya ditolak")
				}
				if c.wantErr != nil && !errors.Is(err, c.wantErr) {
					t.Errorf("error = %v, seharusnya %v", err, c.wantErr)
				}
				var appErr *httpx.AppError
				if c.wantStatus != 0 && (!errors.As(errorSimpanMateri(err), &appErr) || appErr.Code() != c.wantStatus) {
					t.Errorf("error = %v, seharusnya status %d", errorSimpanMateri(err), c.wantStatus)
				}
				if len(repo.dibuat) != 0 || !slices.Equal(repo.terpasang, []int64{2}) {
					t.Errorf("data berubah: dibuat %v, terpasang %v", repo.dibuat, repo.terpasang)
				}
				if len(aktivitas.tercatat) != 0 {
					t.Errorf("tercatat %v padahal ditolak", aktivitas.tercatat)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}
			got := make([]int64, 0, len(materi))
			for _, m := range materi {
				got = append(got, m.MateriID)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("materi = %v, seharusnya %v", got, c.want)
			}
			if len(repo.dibuat) != c.wantDibuat {
				t.Errorf("materi dibuat = %d, seharusnya %d", len(repo.dibuat), c.wantDibuat)
			}
			if len(aktivitas.tercatat) != c.wantDibuat || slices.ContainsFunc(aktivitas.tercatat, func(a string) bool { return a != "Menambah materi "+c.baru.Topik+" di Matematika SMP" }) {
				t.Errorf("tercatat = %v, seharusnya %d materi baru", aktivitas.tercatat, c.wantDibuat)
			}
			if !slices.Equal(ids, c.ids) {
				t.Errorf("materi_ids berubah jadi %v", ids)
			}
		})
	}
}

func TestValidasiSimpanMateri(t *testing.T) {
	deskripsi, kosong := "  Ringkasan ", "   "
	banyak := func(n int) []int64 {
		ids := make([]int64, 0, n)
		for i := range n {
			ids = append(ids, int64(i+1))
		}
		return ids
	}

	cases := []struct {
		test       string
		body       SimpanMateriRequest
		wantTopik  string
		wantDesk   string
		wantReason string
	}{
		{test: "tanpa materi baru", body: SimpanMateriRequest{MateriIDs: banyak(20)}},
		{test: "materi baru dirapikan", body: SimpanMateriRequest{MateriIDs: banyak(19), MateriBaru: &MateriBaruInput{JenjangID: 1, Topik: " Pecahan  campuran ", Deskripsi: &deskripsi}}, wantTopik: "Pecahan campuran", wantDesk: "Ringkasan"},
		{test: "deskripsi kosong dibuang", body: SimpanMateriRequest{MateriIDs: []int64{}, MateriBaru: &MateriBaruInput{JenjangID: 1, Topik: "Pecahan", Deskripsi: &kosong}}, wantTopik: "Pecahan"},
		{test: "materi_ids wajib", body: SimpanMateriRequest{MateriBaru: &MateriBaruInput{JenjangID: 1, Topik: "Pecahan"}}, wantReason: "materi_ids wajib dikirim"},
		{test: "lebih dari 20", body: SimpanMateriRequest{MateriIDs: banyak(21)}, wantReason: "Maksimal 20 materi per pertemuan"},
		{test: "lebih dari 20 bareng materi baru", body: SimpanMateriRequest{MateriIDs: banyak(20), MateriBaru: &MateriBaruInput{JenjangID: 1, Topik: "Pecahan"}}, wantReason: "Maksimal 20 materi per pertemuan"},
		{test: "jenjang wajib", body: SimpanMateriRequest{MateriIDs: []int64{}, MateriBaru: &MateriBaruInput{Topik: "Pecahan"}}, wantReason: "Jenjang materi baru wajib dipilih"},
		{test: "topik wajib", body: SimpanMateriRequest{MateriIDs: []int64{}, MateriBaru: &MateriBaruInput{JenjangID: 1, Topik: " "}}, wantReason: "Topik tidak boleh kosong"},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			baru, err := validasiSimpanMateri(c.body)

			if c.wantReason != "" {
				var appErr *httpx.AppError
				if !errors.As(err, &appErr) || appErr.Code() != http.StatusBadRequest || appErr.Reason != c.wantReason {
					t.Errorf("error = %v, seharusnya 400 %q", err, c.wantReason)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if c.wantTopik == "" {
				if baru != nil {
					t.Errorf("materi baru = %+v, seharusnya kosong", baru)
				}
				return
			}
			if baru == nil || baru.Topik != c.wantTopik || baru.JenjangID != 1 {
				t.Fatalf("materi baru = %+v, seharusnya topik %q", baru, c.wantTopik)
			}
			if (c.wantDesk == "") != (baru.Deskripsi == nil) || (baru.Deskripsi != nil && *baru.Deskripsi != c.wantDesk) {
				t.Errorf("deskripsi = %v, seharusnya %q", baru.Deskripsi, c.wantDesk)
			}
		})
	}
}
