package pertemuan

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
)

func TestTutorPertemuanBaru(t *testing.T) {
	pembuat := uuid.New()
	lain := uuid.New()

	cases := []struct {
		test       string
		isOwner    bool
		tutor      []TutorInput
		want       []NewTutor
		wantStatus int
	}{
		{
			test: "tutor otomatis jadi tutornya dengan honor kosong",
			want: []NewTutor{{TutorID: pembuat}},
		},
		{
			test:  "tutor dengan daftar tutor kosong tetap jadi tutornya",
			tutor: []TutorInput{},
			want:  []NewTutor{{TutorID: pembuat}},
		},
		{
			test:       "tutor ditolak kalau memilih tutor lain",
			tutor:      []TutorInput{{TutorID: lain.String()}},
			wantStatus: http.StatusForbidden,
		},
		{
			test:       "tutor ditolak kalau mengisi honornya sendiri",
			tutor:      []TutorInput{{TutorID: pembuat.String(), Honor: honorIsi(50_000)}},
			wantStatus: http.StatusForbidden,
		},
		{
			test:    "owner bisa memilih tutor dan honor",
			isOwner: true,
			tutor:   []TutorInput{{TutorID: lain.String(), Honor: honorIsi(50_000)}},
			want:    []NewTutor{{TutorID: lain, Honor: honorIsi(50_000)}},
		},
		{
			test:       "owner wajib memilih tutor",
			isOwner:    true,
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			body := CreatePertemuanRequest{
				MapelID:     1,
				Siswa:       []SiswaInput{{SiswaID: uuid.NewString()}},
				Tutor:       c.tutor,
				Tanggal:     hariIniWIB(time.Now()).Format(formatTanggal),
				JamMulai:    "16:00",
				DurasiMenit: 90,
				Lokasi:      "Rumah siswa",
			}
			got, err := validasiPertemuanBaru(identity.Actor{UserID: pembuat, IsOwner: c.isOwner}, body)
			if c.wantStatus != 0 {
				cekStatusHTTP(t, err, c.wantStatus)
				return
			}
			if err != nil {
				t.Fatalf("err = %v, seharusnya nil", err)
			}
			if !reflect.DeepEqual(got.Tutor, c.want) {
				t.Errorf("tutor = %+v, seharusnya %+v", got.Tutor, c.want)
			}
			if got.CreatedBy != pembuat {
				t.Errorf("pembuat = %s, seharusnya %s", got.CreatedBy, pembuat)
			}
		})
	}
}

func TestErrorCreatePertemuanMapelBukanAjaran(t *testing.T) {
	id := uuid.New()
	err := &TutorTidakValid{ID: id}

	cekStatusHTTP(t, errorCreatePertemuan(identity.Actor{UserID: id}, err), http.StatusForbidden)
	cekStatusHTTP(t, errorCreatePertemuan(identity.Actor{UserID: id, IsOwner: true}, err), http.StatusBadRequest)
}

func TestSusunPertemuanSesuaiRole(t *testing.T) {
	id := uuid.New()
	dibuat := PertemuanDibuat{
		PertemuanBaru: PertemuanBaru{
			ID:             uuid.New(),
			NamaMapel:      "Matematika",
			Siswa:          []SiswaBaru{{SiswaID: uuid.New(), Nama: "Andini", Tarif: rupiah(75_000)}},
			Tutor:          []TutorBaru{{TutorID: id, Nama: "Budi"}},
			TotalPertemuan: rupiah(75_000),
		},
		PertemuanTersimpan: PertemuanTersimpan{Status: "terjadwal"},
	}

	owner := isiJSON(t, susunPertemuanSesuaiRole(identity.Actor{UserID: id, IsOwner: true}, dibuat))
	tutor := isiJSON(t, susunPertemuanSesuaiRole(identity.Actor{UserID: id}, dibuat))

	for _, kunci := range []string{"tarif", "total_pertemuan", "bagi_hasil", "honor", "75000"} {
		if !strings.Contains(owner, kunci) {
			t.Errorf("response owner seharusnya memuat %s: %s", kunci, owner)
		}
		if strings.Contains(tutor, kunci) {
			t.Errorf("response tutor tidak boleh memuat %s: %s", kunci, tutor)
		}
	}
	if !strings.Contains(tutor, "Andini") {
		t.Errorf("response tutor seharusnya memuat nama siswa: %s", tutor)
	}
}

func cekStatusHTTP(t *testing.T, err error, want int) {
	t.Helper()
	var appErr *httpx.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("err = %v, seharusnya AppError", err)
	}
	if got := appErr.Code(); got != want {
		t.Errorf("status = %d, seharusnya %d", got, want)
	}
}

func isiJSON(t *testing.T, v any) string {
	t.Helper()
	isi, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(isi)
}
