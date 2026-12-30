package pertemuan

import (
	"cmp"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"bimbelin/internal/platform/identity"
)

type fakeTutorRepo struct {
	repository
	id        uuid.UUID
	pertemuan PertemuanTerkunci
	calon     []CalonTutor
	bentrok   map[uuid.UUID]BentrokJadwal
	errs      map[string]error
	diproses  bool
	tutor     []DataTutor
	honor     *decimal.Decimal
}

func totalHonor(tutor []DataTutor, kecuali int) decimal.Decimal {
	total := decimal.Zero
	for i, t := range tutor {
		if i != kecuali && t.Honor != nil {
			total = total.Add(*t.Honor).Add(t.HonorTambahan)
		}
	}
	return total
}

func bagiHasil(tutor []DataTutor) *decimal.Decimal {
	if slices.ContainsFunc(tutor, func(t DataTutor) bool { return t.Honor == nil }) {
		return nil
	}
	total := totalHonor(tutor, -1)
	return &total
}

func (r *fakeTutorRepo) check(step string, id uuid.UUID) error {
	if id != r.id {
		return ErrPertemuanTidakDitemukan
	}
	return r.errs[step]
}

func (r *fakeTutorRepo) WithTx(ctx context.Context, name string, fn func(repository) error) error {
	tutor, honor := slices.Clone(r.tutor), r.honor
	err := fn(r)
	if err == nil {
		err = r.errs["Commit"]
	}
	if err != nil {
		r.tutor, r.honor = tutor, honor
	}
	return err
}

func (r *fakeTutorRepo) LockPertemuan(ctx context.Context, id uuid.UUID) (PertemuanTerkunci, error) {
	if err := r.check("LockPertemuan", id); err != nil {
		return PertemuanTerkunci{}, err
	}
	return r.pertemuan, nil
}

func (r *fakeTutorRepo) JumlahHonor(ctx context.Context, pertemuanID uuid.UUID) (decimal.Decimal, error) {
	if err := r.check("JumlahHonor", pertemuanID); err != nil {
		return decimal.Zero, err
	}
	return totalHonor(r.tutor, -1), nil
}

func (r *fakeTutorRepo) ListTutorID(ctx context.Context, pertemuanID uuid.UUID) ([]uuid.UUID, error) {
	if err := r.check("ListTutorID", pertemuanID); err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, t := range r.tutor {
		ids = append(ids, t.TutorID)
	}
	return ids, nil
}

func (r *fakeTutorRepo) LockCalonTutor(ctx context.Context, mapelID int64, ids []uuid.UUID) ([]CalonTutor, error) {
	if err := r.errs["LockCalonTutor"]; err != nil {
		return nil, err
	}
	var calon []CalonTutor
	for _, c := range r.calon {
		if mapelID == r.pertemuan.MapelID && slices.Contains(ids, c.ID) {
			calon = append(calon, c)
		}
	}
	return calon, nil
}

func (r *fakeTutorRepo) CariBentrokTutor(ctx context.Context, kecuali uuid.UUID, ids []uuid.UUID, j JadwalPertemuan) (BentrokJadwal, bool, error) {
	if err := r.errs["CariBentrokTutor"]; err != nil {
		return BentrokJadwal{}, false, err
	}
	for _, id := range ids {
		if b, ok := r.bentrok[id]; ok {
			return b, true, nil
		}
	}
	return BentrokJadwal{}, false, nil
}

func (r *fakeTutorRepo) TambahTutor(ctx context.Context, pertemuanID uuid.UUID, tutor []TutorBaru) error {
	if err := r.check("TambahTutor", pertemuanID); err != nil {
		return err
	}
	for _, t := range tutor {
		r.tutor = append(r.tutor, DataTutor{ID: t.ID, TutorID: t.TutorID, Nama: t.Nama, Honor: t.Honor})
	}
	return nil
}

func (r *fakeTutorRepo) GetTutorUntukUbah(ctx context.Context, pertemuanID, tutorID uuid.UUID) (TutorUntukUbah, error) {
	if err := r.check("GetTutorUntukUbah", pertemuanID); err != nil {
		return TutorUntukUbah{}, err
	}
	i := slices.IndexFunc(r.tutor, func(t DataTutor) bool { return t.TutorID == tutorID })
	if i < 0 {
		return TutorUntukUbah{}, ErrTutorTidakTerdaftar
	}
	t := r.tutor[i]
	return TutorUntukUbah{
		ID:             t.ID,
		Nama:           t.Nama,
		Honor:          t.Honor,
		HonorTambahan:  t.HonorTambahan,
		TotalHonorLain: totalHonor(r.tutor, i),
		TotalPertemuan: r.pertemuan.TotalPertemuan,
		SudahDiproses:  r.diproses,
	}, nil
}

func (r *fakeTutorRepo) UbahTutor(ctx context.Context, t TutorUntukUbah, u UbahTutor) error {
	if err := r.errs["UbahTutor"]; err != nil {
		return err
	}
	for i := range r.tutor {
		if r.tutor[i].ID != t.ID {
			continue
		}
		if u.SetHonor {
			r.tutor[i].Honor = u.Honor
		}
		if u.SetHonorTambahan {
			r.tutor[i].HonorTambahan = u.HonorTambahan
		}
	}
	return nil
}

func (r *fakeTutorRepo) HitungRingkasan(ctx context.Context, id uuid.UUID) error {
	if err := r.check("HitungRingkasan", id); err != nil {
		return err
	}
	r.honor = bagiHasil(r.tutor)
	return nil
}

func (r *fakeTutorRepo) GetDetailPertemuan(ctx context.Context, id uuid.UUID) (DataDetail, error) {
	if err := r.check("GetDetailPertemuan", id); err != nil {
		return DataDetail{}, err
	}
	return DataDetail{
		Pertemuan: DataPertemuan{ID: id, BagiHasilTutor: r.honor},
		Tutor:     r.tutor,
	}, nil
}

func (r *fakeTutorRepo) GetPertemuanEmail(ctx context.Context, id uuid.UUID) (PertemuanEmail, error) {
	return PertemuanEmail{JadwalPertemuan: r.pertemuan.JadwalPertemuan, ID: id}, nil
}

func TestTambahTutorPertemuan(t *testing.T) {
	var calon []CalonTutor
	var semua []NewTutor
	nama := make(map[uuid.UUID]string)
	for _, n := range []string{"Andi", "Budi", "Citra", "Dewi", "Eka", "Fajar", "Gita", "Hadi", "Indah", "Joko", "Kiki"} {
		c := CalonTutor{ID: uuid.New(), Nama: n}
		calon = append(calon, c)
		semua = append(semua, NewTutor{TutorID: c.ID, Honor: honorIsi(10_000)})
		nama[c.ID] = n
	}
	andi, budi, citra := calon[0].ID, calon[1].ID, calon[2].ID
	asing := uuid.New()
	errDatabase := errors.New("database gagal")

	cases := []struct {
		test      string
		status    string
		terdaftar []NewTutor
		baru      []NewTutor
		bentrok   map[uuid.UUID]BentrokJadwal
		repoErr   map[string]error
		wantErr   error
		wantHonor *decimal.Decimal
	}{
		{
			test:      "berhasil tambah satu tutor",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			wantHonor: honorIsi(90_000),
		},
		{
			test:      "berhasil tambah beberapa tutor sekaligus",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru: []NewTutor{
				{TutorID: citra, Honor: honorIsi(40_000)},
				{TutorID: budi, Honor: honorIsi(30_000)},
			},
			wantHonor: honorIsi(120_000),
		},
		{
			test:      "berhasil kalau total honor pas sama dengan total pertemuan",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(100_000)}},
			baru: []NewTutor{
				{TutorID: budi, Honor: honorIsi(60_000)},
				{TutorID: citra, Honor: honorIsi(40_000)},
			},
			wantHonor: honorIsi(200_000),
		},
		{
			test:      "berhasil kalau jumlah tutor pas 10",
			terdaftar: semua[:8],
			baru:      semua[8:10],
			wantHonor: honorIsi(100_000),
		},
		{
			test:      "berhasil tambah tutor tanpa honor",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi}},
		},
		{
			test:      "berhasil kalau honor tutor lama masih kosong",
			terdaftar: []NewTutor{{TutorID: andi}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
		},
		{
			test:      "berhasil tambah tutor tanpa honor walau total honor sudah melebihi total pertemuan",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(250_000)}},
			baru:      []NewTutor{{TutorID: budi}},
		},
		{
			test:      "berhasil tambah tutor dengan honor nol",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(0)}},
			wantHonor: honorIsi(50_000),
		},
		{
			test: "ditolak kalau honor yang terisi melebihi total walau ada honor kosong",
			terdaftar: []NewTutor{
				{TutorID: andi, Honor: honorIsi(150_000)},
				{TutorID: citra},
			},
			baru:    []NewTutor{{TutorID: budi, Honor: honorIsi(50_001)}},
			wantErr: &HonorMelebihiTotal{TotalHonor: uang(200_001), TotalPertemuan: uang(200_000)},
		},
		{
			test:    "ditolak kalau pertemuan tidak ditemukan",
			baru:    []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr: map[string]error{"LockPertemuan": ErrPertemuanTidakDitemukan},
			wantErr: ErrPertemuanTidakDitemukan,
		},
		{
			test:      "ditolak kalau pertemuan sudah selesai",
			status:    statusSelesai,
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			wantErr:   ErrPertemuanSelesai,
		},
		{
			test:      "ditolak kalau pertemuan sudah batal",
			status:    statusBatal,
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			wantErr:   ErrPertemuanBatal,
		},
		{
			test:      "ditolak kalau tutor tidak ada di mapel atau nonaktif",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru: []NewTutor{
				{TutorID: budi, Honor: honorIsi(40_000)},
				{TutorID: asing, Honor: honorIsi(30_000)},
			},
			wantErr: &TutorTidakValid{ID: asing},
		},
		{
			test:      "ditolak kalau tutor sudah ada di pertemuan",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru: []NewTutor{
				{TutorID: budi, Honor: honorIsi(40_000)},
				{TutorID: andi, Honor: honorIsi(30_000)},
			},
			wantErr: &TutorSudahAda{Nama: "Andi"},
		},
		{
			test:      "ditolak kalau jumlah tutor lebih dari 10",
			terdaftar: semua[:9],
			baru:      semua[9:11],
			wantErr:   ErrTutorMelebihiBatas,
		},
		{
			test:      "ditolak kalau total honor melebihi total pertemuan",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(100_000)}},
			baru: []NewTutor{
				{TutorID: budi, Honor: honorIsi(60_000)},
				{TutorID: citra, Honor: honorIsi(40_001)},
			},
			wantErr: &HonorMelebihiTotal{TotalHonor: uang(200_001), TotalPertemuan: uang(200_000)},
		},
		{
			test:      "ditolak kalau jadwal tutor bentrok",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru: []NewTutor{
				{TutorID: citra, Honor: honorIsi(40_000)},
				{TutorID: budi, Honor: honorIsi(30_000)},
			},
			bentrok: map[uuid.UUID]BentrokJadwal{
				budi: {Nama: "Budi", MulaiMenit: 10 * 60, DurasiMenit: 90},
			},
			wantErr: &JadwalBentrok{Jenis: "tutor", Nama: "Budi", Mulai: "10:00", Selesai: "11:30"},
		},
		{
			test:      "gagal ambil tutor yang sudah terdaftar",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"ListTutorID": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal ambil calon tutor",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"LockCalonTutor": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal ambil jumlah honor",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"JumlahHonor": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal cek jadwal bentrok",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"CariBentrokTutor": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal simpan tutor",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"TambahTutor": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal hitung ringkasan",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"HitungRingkasan": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal ambil detail",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"GetDetailPertemuan": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal commit",
			terdaftar: []NewTutor{{TutorID: andi, Honor: honorIsi(50_000)}},
			baru:      []NewTutor{{TutorID: budi, Honor: honorIsi(40_000)}},
			repoErr:   map[string]error{"Commit": errDatabase},
			wantErr:   errDatabase,
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			repo := &fakeTutorRepo{
				id: uuid.New(),
				pertemuan: PertemuanTerkunci{
					MapelID:        7,
					Status:         cmp.Or(c.status, "terjadwal"),
					TotalPertemuan: uang(200_000),
				},
				calon:   calon,
				bentrok: c.bentrok,
				errs:    c.repoErr,
			}
			for _, n := range c.terdaftar {
				repo.tutor = append(repo.tutor, DataTutor{ID: uuid.New(), TutorID: n.TutorID, Nama: nama[n.TutorID], Honor: n.Honor})
			}
			honorAwal := bagiHasil(repo.tutor)
			repo.honor = honorAwal

			detail, err := NewService(repo, nil, &fakeEmail{}, &fakeAktivitas{}).TambahTutorPertemuan(context.Background(), identity.Actor{IsOwner: true}, repo.id, c.baru)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if c.wantErr != nil {
				if !reflect.DeepEqual(detail, DataDetail{}) {
					t.Errorf("detail = %+v, seharusnya kosong", detail)
				}
				if len(repo.tutor) != len(c.terdaftar) || !honorSama(repo.honor, honorAwal) {
					t.Errorf("data berubah padahal gagal: %d tutor, honor %v", len(repo.tutor), repo.honor)
				}
				return
			}

			if detail.Pertemuan.ID != repo.id {
				t.Errorf("id pertemuan = %s, seharusnya %s", detail.Pertemuan.ID, repo.id)
			}
			if !honorSama(detail.Pertemuan.BagiHasilTutor, c.wantHonor) {
				t.Errorf("total honor = %v, seharusnya %v", detail.Pertemuan.BagiHasilTutor, c.wantHonor)
			}
			want := slices.Concat(c.terdaftar, c.baru)
			if len(detail.Tutor) != len(want) {
				t.Fatalf("jumlah tutor = %d, seharusnya %d", len(detail.Tutor), len(want))
			}
			seen := map[uuid.UUID]bool{uuid.Nil: true}
			for i, got := range detail.Tutor {
				if got.TutorID != want[i].TutorID || got.Nama != nama[want[i].TutorID] || !honorSama(got.Honor, want[i].Honor) {
					t.Errorf("tutor ke-%d = %s honor %v, seharusnya %s honor %v", i+1, got.Nama, got.Honor, nama[want[i].TutorID], want[i].Honor)
				}
				if seen[got.ID] {
					t.Errorf("id tutor ke-%d kosong atau dobel: %s", i+1, got.ID)
				}
				seen[got.ID] = true
			}
		})
	}
}

func TestUbahTutorPertemuan(t *testing.T) {
	andi, budi, asing := uuid.New(), uuid.New(), uuid.New()
	errDatabase := errors.New("database gagal")
	naik := UbahTutor{SetHonor: true, Honor: honorIsi(70_000)}

	cases := []struct {
		test         string
		status       string
		total        int64
		honor        int64
		tambahan     int64
		honorLain    int64
		diproses     bool
		ubah         UbahTutor
		repoErr      map[string]error
		wantErr      error
		wantHonor    int64
		wantTambahan int64
	}{
		{
			test:         "berhasil ubah honor saja",
			total:        200_000,
			honor:        50_000,
			tambahan:     10_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(70_000)},
			wantHonor:    70_000,
			wantTambahan: 10_000,
		},
		{
			test:         "berhasil ubah honor tambahan saja",
			total:        200_000,
			honor:        50_000,
			tambahan:     10_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(25_000)},
			wantHonor:    50_000,
			wantTambahan: 25_000,
		},
		{
			test:         "berhasil ubah honor dan honor tambahan sekaligus",
			total:        200_000,
			honor:        50_000,
			tambahan:     10_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(80_000), SetHonorTambahan: true, HonorTambahan: uang(5_000)},
			wantHonor:    80_000,
			wantTambahan: 5_000,
		},
		{
			test:         "berhasil kalau pertemuan sudah selesai",
			status:       statusSelesai,
			total:        200_000,
			honor:        50_000,
			tambahan:     10_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(70_000)},
			wantHonor:    70_000,
			wantTambahan: 10_000,
		},
		{
			test:         "berhasil kalau potongan membuat total honor tutor pas nol",
			total:        200_000,
			honor:        50_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(-50_000)},
			wantHonor:    50_000,
			wantTambahan: -50_000,
		},
		{
			test:         "berhasil naik sampai pas sama dengan total pertemuan",
			total:        200_000,
			honor:        50_000,
			tambahan:     10_000,
			honorLain:    40_000,
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(150_000)},
			wantHonor:    150_000,
			wantTambahan: 10_000,
		},
		{
			test:      "berhasil turun walau total honor masih melebihi total pertemuan",
			total:     50_000,
			honor:     70_000,
			honorLain: 70_000,
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(20_000)},
			wantHonor: 20_000,
		},
		{
			test:      "berhasil turun ke nol kalau semua siswa tidak hadir",
			total:     0,
			honor:     70_000,
			honorLain: 70_000,
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(0)},
			wantHonor: 0,
		},
		{
			test:         "berhasil pindah honor ke honor tambahan walau total honor melebihi total pertemuan",
			total:        50_000,
			honor:        70_000,
			honorLain:    70_000,
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(60_000), SetHonorTambahan: true, HonorTambahan: uang(10_000)},
			wantHonor:    60_000,
			wantTambahan: 10_000,
		},
		{
			test:      "ditolak kalau pertemuan tidak ditemukan",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"LockPertemuan": ErrPertemuanTidakDitemukan},
			wantErr:   ErrPertemuanTidakDitemukan,
		},
		{
			test:      "ditolak kalau pertemuan sudah batal",
			status:    statusBatal,
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			wantErr:   ErrPertemuanBatal,
		},
		{
			test:      "ditolak kalau tutor tidak terdaftar di pertemuan",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      UbahTutor{TutorID: asing, SetHonor: true, Honor: honorIsi(70_000)},
			wantErr:   ErrTutorTidakTerdaftar,
		},
		{
			test:      "ditolak kalau honor tutor sudah diproses",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			diproses:  true,
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(30_000)},
			wantErr:   &HonorTutorSudahDiproses{Nama: "Andi"},
		},
		{
			test:      "ditolak kalau potongan membuat total honor tutor minus",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(-50_001)},
			wantErr:   &TotalHonorMinus{Nama: "Andi"},
		},
		{
			test:      "ditolak kalau honor naik melebihi total pertemuan",
			total:     200_000,
			honor:     50_000,
			tambahan:  10_000,
			honorLain: 40_000,
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(150_001)},
			wantErr:   &HonorMelebihiTotal{TotalHonor: uang(200_001), TotalPertemuan: uang(200_000)},
		},
		{
			test:      "ditolak kalau honor tambahan naik melebihi total pertemuan",
			total:     200_000,
			honor:     50_000,
			tambahan:  10_000,
			honorLain: 40_000,
			ubah:      UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(110_001)},
			wantErr:   &HonorMelebihiTotal{TotalHonor: uang(200_001), TotalPertemuan: uang(200_000)},
		},
		{
			test:      "ditolak kalau honor naik padahal total honor sudah melebihi total pertemuan",
			total:     50_000,
			honor:     70_000,
			honorLain: 70_000,
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(70_001)},
			wantErr:   &HonorMelebihiTotal{TotalHonor: uang(140_001), TotalPertemuan: uang(50_000)},
		},
		{
			test:      "gagal ambil tutor",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"GetTutorUntukUbah": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal simpan honor",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"UbahTutor": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal hitung ringkasan",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"HitungRingkasan": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal ambil detail",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"GetDetailPertemuan": errDatabase},
			wantErr:   errDatabase,
		},
		{
			test:      "gagal commit",
			total:     200_000,
			honor:     50_000,
			honorLain: 40_000,
			ubah:      naik,
			repoErr:   map[string]error{"Commit": errDatabase},
			wantErr:   errDatabase,
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			tutorAwal := []DataTutor{
				{ID: uuid.New(), TutorID: andi, Nama: "Andi", Honor: honorIsi(c.honor), HonorTambahan: uang(c.tambahan)},
				{ID: uuid.New(), TutorID: budi, Nama: "Budi", Honor: honorIsi(c.honorLain)},
			}
			honorAwal := honorIsi(c.honor + c.tambahan + c.honorLain)
			repo := &fakeTutorRepo{
				id: uuid.New(),
				pertemuan: PertemuanTerkunci{
					Status:         cmp.Or(c.status, "terjadwal"),
					TotalPertemuan: uang(c.total),
				},
				errs:     c.repoErr,
				diproses: c.diproses,
				tutor:    slices.Clone(tutorAwal),
				honor:    honorAwal,
			}
			ubah := c.ubah
			ubah.PertemuanID = repo.id
			ubah.TutorID = cmp.Or(ubah.TutorID, andi)

			detail, err := NewService(repo, nil, nil, &fakeAktivitas{}).UbahTutorPertemuan(context.Background(), identity.Actor{IsOwner: true}, ubah)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if c.wantErr != nil {
				if !reflect.DeepEqual(detail, DataDetail{}) {
					t.Errorf("detail = %+v, seharusnya kosong", detail)
				}
				if !reflect.DeepEqual(repo.tutor, tutorAwal) || !honorSama(repo.honor, honorAwal) {
					t.Errorf("data berubah padahal gagal: tutor %+v, honor %v", repo.tutor, repo.honor)
				}
				return
			}

			if len(detail.Tutor) != 2 {
				t.Fatalf("jumlah tutor = %d, seharusnya 2", len(detail.Tutor))
			}
			diubah, lain := detail.Tutor[0], detail.Tutor[1]
			if !honorSama(diubah.Honor, honorIsi(c.wantHonor)) || !diubah.HonorTambahan.Equal(uang(c.wantTambahan)) {
				t.Errorf("honor = %v dan tambahan %s, seharusnya %d dan %d", diubah.Honor, diubah.HonorTambahan, c.wantHonor, c.wantTambahan)
			}
			if !reflect.DeepEqual(lain, tutorAwal[1]) {
				t.Errorf("tutor lain ikut berubah: %+v", lain)
			}
			if want := honorIsi(c.wantHonor + c.wantTambahan + c.honorLain); !honorSama(detail.Pertemuan.BagiHasilTutor, want) {
				t.Errorf("total honor = %v, seharusnya %v", detail.Pertemuan.BagiHasilTutor, want)
			}
		})
	}
}

func TestUbahHonorKosong(t *testing.T) {
	andi, budi := uuid.New(), uuid.New()

	cases := []struct {
		test         string
		status       string
		honor        *decimal.Decimal
		tambahan     int64
		honorLain    *decimal.Decimal
		ubah         UbahTutor
		wantErr      error
		wantHonor    *decimal.Decimal
		wantTambahan int64
		wantTotal    *decimal.Decimal
	}{
		{
			test:      "berhasil isi honor yang masih kosong",
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(70_000)},
			wantHonor: honorIsi(70_000),
			wantTotal: honorIsi(110_000),
		},
		{
			test:      "berhasil isi honor setelah pertemuan selesai",
			status:    statusSelesai,
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(70_000)},
			wantHonor: honorIsi(70_000),
			wantTotal: honorIsi(110_000),
		},
		{
			test:         "berhasil isi honor dan honor tambahan sekaligus",
			honorLain:    honorIsi(40_000),
			ubah:         UbahTutor{SetHonor: true, Honor: honorIsi(70_000), SetHonorTambahan: true, HonorTambahan: uang(5_000)},
			wantHonor:    honorIsi(70_000),
			wantTambahan: 5_000,
			wantTotal:    honorIsi(115_000),
		},
		{
			test:      "total tetap kosong kalau honor tutor lain masih kosong",
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(70_000)},
			wantHonor: honorIsi(70_000),
		},
		{
			test:      "berhasil isi nol walau total honor tutor lain melebihi total pertemuan",
			honorLain: honorIsi(250_000),
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(0)},
			wantHonor: honorIsi(0),
			wantTotal: honorIsi(250_000),
		},
		{
			test:      "berhasil kosongkan honor lagi",
			honor:     honorIsi(70_000),
			tambahan:  5_000,
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonor: true, SetHonorTambahan: true},
		},
		{
			test:      "ditolak kalau honor dikosongkan padahal honor tambahan masih ada",
			honor:     honorIsi(70_000),
			tambahan:  5_000,
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonor: true},
			wantErr:   ErrHonorBelumDiisi,
		},
		{
			test:      "ditolak kalau isi honor tambahan padahal honor masih kosong",
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonorTambahan: true, HonorTambahan: uang(5_000)},
			wantErr:   ErrHonorBelumDiisi,
		},
		{
			test:      "ditolak kalau honor yang diisi melebihi total pertemuan",
			honorLain: honorIsi(40_000),
			ubah:      UbahTutor{SetHonor: true, Honor: honorIsi(160_001)},
			wantErr:   &HonorMelebihiTotal{TotalHonor: uang(200_001), TotalPertemuan: uang(200_000)},
		},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			tutorAwal := []DataTutor{
				{ID: uuid.New(), TutorID: andi, Nama: "Andi", Honor: c.honor, HonorTambahan: uang(c.tambahan)},
				{ID: uuid.New(), TutorID: budi, Nama: "Budi", Honor: c.honorLain},
			}
			repo := &fakeTutorRepo{
				id: uuid.New(),
				pertemuan: PertemuanTerkunci{
					Status:         cmp.Or(c.status, "terjadwal"),
					TotalPertemuan: uang(200_000),
				},
				tutor: slices.Clone(tutorAwal),
				honor: bagiHasil(tutorAwal),
			}
			ubah := c.ubah
			ubah.PertemuanID = repo.id
			ubah.TutorID = andi

			detail, err := NewService(repo, nil, nil, &fakeAktivitas{}).UbahTutorPertemuan(context.Background(), identity.Actor{IsOwner: true}, ubah)

			if !sameError(err, c.wantErr) {
				t.Fatalf("error = %v, seharusnya %v", err, c.wantErr)
			}
			if c.wantErr != nil {
				if !reflect.DeepEqual(repo.tutor, tutorAwal) {
					t.Errorf("data berubah padahal gagal: %+v", repo.tutor)
				}
				return
			}
			got := detail.Tutor[0]
			if !honorSama(got.Honor, c.wantHonor) || !got.HonorTambahan.Equal(uang(c.wantTambahan)) {
				t.Errorf("honor = %v dan tambahan %s, seharusnya %v dan %d", got.Honor, got.HonorTambahan, c.wantHonor, c.wantTambahan)
			}
			if !honorSama(detail.Pertemuan.BagiHasilTutor, c.wantTotal) {
				t.Errorf("total honor = %v, seharusnya %v", detail.Pertemuan.BagiHasilTutor, c.wantTotal)
			}
		})
	}
}

func TestBagiHasilTutorPertemuanBaru(t *testing.T) {
	cases := []struct {
		test  string
		tutor []TutorBaru
		want  *decimal.Decimal
	}{
		{test: "semua honor terisi", tutor: []TutorBaru{{Honor: honorIsi(50_000)}, {Honor: honorIsi(40_000)}}, want: honorIsi(90_000)},
		{test: "honor nol dihitung terisi", tutor: []TutorBaru{{Honor: honorIsi(0)}}, want: honorIsi(0)},
		{test: "ada honor kosong", tutor: []TutorBaru{{Honor: honorIsi(50_000)}, {}}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := bagiHasilTutor(c.tutor); !honorSama(got, c.want) {
				t.Errorf("bagi hasil = %v, seharusnya %v", got, c.want)
			}
		})
	}
}

func honorIsi(n int64) *decimal.Decimal {
	honor := uang(n)
	return &honor
}

func honorSama(a, b *decimal.Decimal) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func uang(n int64) decimal.Decimal {
	return decimal.NewFromInt(n)
}

func sameError(got, want error) bool {
	if got == nil || want == nil {
		return got == want
	}
	return errors.Is(got, want) || (reflect.TypeOf(got) == reflect.TypeOf(want) && got.Error() == want.Error())
}
