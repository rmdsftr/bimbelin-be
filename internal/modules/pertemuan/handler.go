package pertemuan

type service interface {
	pertemuanService
	siswaService
	tutorService
	materiService
	dokumentasiService
}

type Handler struct {
	svc service
}

func NewHandler(svc service) *Handler {
	return &Handler{
		svc: svc,
	}
}
