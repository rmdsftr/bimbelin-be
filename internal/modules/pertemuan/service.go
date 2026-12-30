package pertemuan

import "context"

const (
	maksSiswa = 50
	maksTutor = 10
	maksFoto  = 20

	statusSelesai = "selesai"
	statusBatal   = "batal"
)

type repository interface {
	WithTx(ctx context.Context, name string, fn func(repository) error) error
	WithSnapshot(ctx context.Context, name string, fn func(repository) error) error
	pertemuanRepository
	siswaRepository
	tutorRepository
	materiRepository
	dokumentasiRepository
}

type Service struct {
	repo      repository
	foto      PenyimpananFoto
	email     pengirimEmail
	aktivitas pencatatAktivitas
}

func NewService(repo repository, foto PenyimpananFoto, email pengirimEmail, aktivitas pencatatAktivitas) *Service {
	return &Service{
		repo:      repo,
		foto:      foto,
		email:     email,
		aktivitas: aktivitas,
	}
}
