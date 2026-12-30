package pertemuan

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/identity"
)

func TestSiswaYangDipilihTutor(t *testing.T) {
	tutor := identity.Actor{UserID: uuid.New()}
	owner := identity.Actor{UserID: uuid.New(), IsOwner: true}
	diajar, bukan := uuid.New(), uuid.New()
	besok := hariIniWIB(time.Now()).AddDate(0, 0, 1)

	aksi := map[string]struct {
		jalankan func(s *Service, a identity.Actor, id uuid.UUID, siswa []uuid.UUID) error
		respons  func(a identity.Actor, err error) error
	}{
		"buat pertemuan": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID, siswa []uuid.UUID) error {
				_, err := s.CreatePertemuan(context.Background(), a, NewPertemuan{
					MapelID:     1,
					SiswaIDs:    siswa,
					Tutor:       []NewTutor{{TutorID: tutor.UserID}},
					Tanggal:     besok,
					DurasiMenit: 90,
					CreatedBy:   a.UserID,
				})
				return err
			},
			respons: errorCreatePertemuan,
		},
		"tambah siswa": {
			jalankan: func(s *Service, a identity.Actor, id uuid.UUID, siswa []uuid.UUID) error {
				_, err := s.TambahSiswaPertemuan(context.Background(), a, id, siswa)
				return err
			},
			respons: func(a identity.Actor, err error) error { return errorTambahSiswa(err) },
		},
	}
	cases := []struct {
		test    string
		actor   identity.Actor
		siswa   []uuid.UUID
		ditolak bool
		dicek   []uuid.UUID
	}{
		{test: "tutor memilih siswa yang diajar", actor: tutor, siswa: []uuid.UUID{diajar}, dicek: []uuid.UUID{tutor.UserID}},
		{test: "tutor memilih siswa yang tidak diajar", actor: tutor, siswa: []uuid.UUID{bukan}, ditolak: true, dicek: []uuid.UUID{tutor.UserID}},
		{test: "salah satu siswa tidak diajar", actor: tutor, siswa: []uuid.UUID{diajar, bukan}, ditolak: true, dicek: []uuid.UUID{tutor.UserID}},
		{test: "owner bebas memilih", actor: owner, siswa: []uuid.UUID{diajar, bukan}},
	}

	for nama, a := range aksi {
		for _, c := range cases {
			t.Run(nama+" "+c.test, func(t *testing.T) {
				repo := &fakeUbahRepo{
					id:          uuid.New(),
					status:      "terjadwal",
					tutor:       []uuid.UUID{tutor.UserID},
					siswa:       []uuid.UUID{uuid.New()},
					bukanAjaran: []uuid.UUID{bukan},
				}
				aktivitas := &fakeAktivitas{}
				err := a.jalankan(NewService(repo, nil, &fakeEmail{}, aktivitas), c.actor, repo.id, c.siswa)
				if !slices.Equal(repo.cekDiajar, c.dicek) {
					t.Errorf("tutor yang dicek = %v, seharusnya %v", repo.cekDiajar, c.dicek)
				}
				if !c.ditolak {
					if err != nil {
						t.Fatalf("error = %v, seharusnya berhasil", err)
					}
					return
				}
				var bukanAjaran *SiswaBukanAjaran
				if !errors.As(err, &bukanAjaran) {
					t.Fatalf("error = %v, seharusnya SiswaBukanAjaran", err)
				}
				cekStatusHTTP(t, a.respons(c.actor, err), http.StatusForbidden)
				if len(repo.langkah) > 0 || len(aktivitas.tercatat) > 0 {
					t.Errorf("data berubah padahal ditolak: %v %v", repo.langkah, aktivitas.tercatat)
				}
			})
		}
	}
}
