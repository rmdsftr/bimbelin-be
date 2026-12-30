package pertemuan

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

type siswaService interface {
	TambahSiswaPertemuan(ctx context.Context, a identity.Actor, id uuid.UUID, siswaIDs []uuid.UUID) (DataDetail, error)
	UbahSiswaPertemuan(ctx context.Context, a identity.Actor, u UbahSiswa) (DataDetail, error)
	HapusSiswaPertemuan(ctx context.Context, a identity.Actor, id, siswaID uuid.UUID) (DataDetail, error)
}

func (h *Handler) TambahSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body TambahSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	siswaIDs, err := validasiSiswa(body.Siswa)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.TambahSiswaPertemuan(r.Context(), actor, id, siswaIDs)
	if err != nil {
		httpx.WriteError(w, r, errorTambahSiswa(err))
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Siswa berhasil ditambahkan ke pertemuan", susunDetailSesuaiRole(actor, detail))
}

func (h *Handler) UbahSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	siswaID, err := httpx.PathUUID(r, "siswa_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	var body UbahSiswaRequest
	if err := httpx.BindBody(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	ubah, err := validasiUbahSiswa(id, siswaID, body)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.UbahSiswaPertemuan(r.Context(), actor, ubah)
	if err != nil {
		httpx.WriteError(w, r, errorUbahSiswa(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Data siswa pertemuan berhasil diubah", susunDetail(detail))
}

func (h *Handler) HapusSiswaPertemuan(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	siswaID, err := httpx.PathUUID(r, "siswa_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	detail, err := h.svc.HapusSiswaPertemuan(r.Context(), actor, id, siswaID)
	if err != nil {
		httpx.WriteError(w, r, errorHapusSiswa(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Siswa berhasil dihapus dari pertemuan", susunDetailSesuaiRole(actor, detail))
}
