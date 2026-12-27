package pertemuan

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/identity"
	"bimbelin/internal/platform/middleware/auth"
)

const (
	batasWaktuUpload       = 2 * time.Minute
	memoriMultipart        = 32 << 20
	maksRequestDokumentasi = maksFoto*maksUkuranFoto + 1<<20
)

type dokumentasiService interface {
	UploadDokumentasi(ctx context.Context, a identity.Actor, id uuid.UUID, baru []NewFoto) ([]DataDokumentasi, error)
	HapusDokumentasi(ctx context.Context, a identity.Actor, id, dokumentasiID uuid.UUID) ([]DataDokumentasi, error)
}

func (h *Handler) UploadDokumentasi(w http.ResponseWriter, r *http.Request) {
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

	in, err := bacaFormDokumentasi(w, r)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	foto, tutup, err := validasiUploadDokumentasi(in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	defer tutup()

	list, err := h.svc.UploadDokumentasi(r.Context(), actor, id, foto)
	if err != nil {
		httpx.WriteError(w, r, errorUploadDokumentasi(err))
		return
	}

	httpx.WriteResponse(w, http.StatusCreated, "Dokumentasi berhasil diupload", susunDokumentasi(list))
}

func (h *Handler) HapusDokumentasi(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	dokumentasiID, err := httpx.PathUUID(r, "dokumentasi_id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	actor, err := auth.CurrentUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	list, err := h.svc.HapusDokumentasi(r.Context(), actor, id, dokumentasiID)
	if err != nil {
		httpx.WriteError(w, r, errorHapusDokumentasi(err))
		return
	}

	httpx.WriteResponse(w, http.StatusOK, "Dokumentasi berhasil dihapus", susunDokumentasi(list))
}

func bacaFormDokumentasi(w http.ResponseWriter, r *http.Request) (UploadDokumentasiInput, error) {
	rc := http.NewResponseController(w)
	batas := time.Now().Add(batasWaktuUpload)
	_ = rc.SetReadDeadline(batas)
	_ = rc.SetWriteDeadline(batas)

	r.Body = http.MaxBytesReader(w, r.Body, maksRequestDokumentasi)
	if err := r.ParseMultipartForm(memoriMultipart); err != nil {
		var sizeErr *http.MaxBytesError
		switch {
		case errors.As(err, &sizeErr):
			return UploadDokumentasiInput{}, httpx.BadRequest("Ukuran request terlalu besar", err)
		case errors.Is(err, http.ErrNotMultipart):
			return UploadDokumentasiInput{}, httpx.BadRequest("Request harus berupa multipart/form-data", err)
		}
		return UploadDokumentasiInput{}, httpx.BadRequest("Form tidak valid", err)
	}

	form := r.MultipartForm
	for _, k := range slices.Sorted(maps.Keys(form.Value)) {
		if k != "keterangan" {
			return UploadDokumentasiInput{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", k), nil)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(form.File)) {
		if k != "foto" {
			return UploadDokumentasiInput{}, httpx.BadRequest(fmt.Sprintf("Field %s tidak dikenal", k), nil)
		}
	}

	return UploadDokumentasiInput{Foto: form.File["foto"], Keterangan: form.Value["keterangan"]}, nil
}
