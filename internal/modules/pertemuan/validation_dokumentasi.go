package pertemuan

import (
	"fmt"
	"mime/multipart"
	"strings"
	"unicode/utf8"

	"bimbelin/internal/platform/httpx"
	"bimbelin/internal/platform/photo"
)

const (
	maksUkuranFoto     = 10 << 20
	maksKeteranganFoto = 255
)

func validasiUploadDokumentasi(in UploadDokumentasiInput) ([]NewFoto, func(), error) {
	if len(in.Foto) == 0 {
		return nil, nil, httpx.BadRequest("Foto dokumentasi wajib diisi", nil)
	}
	if len(in.Foto) > maksFoto {
		return nil, nil, httpx.BadRequest(fmt.Sprintf("Foto dokumentasi maksimal %d", maksFoto), nil)
	}
	if len(in.Keterangan) > len(in.Foto) {
		return nil, nil, httpx.BadRequest("Jumlah keterangan tidak boleh melebihi jumlah foto", nil)
	}

	keterangan := make([]string, len(in.Foto))
	for i, k := range in.Keterangan {
		k = strings.TrimSpace(k)
		if utf8.RuneCountInString(k) > maksKeteranganFoto {
			return nil, nil, httpx.BadRequest(fmt.Sprintf("Keterangan foto ke-%d maksimal %d karakter", i+1, maksKeteranganFoto), nil)
		}
		keterangan[i] = k
	}
	for i, fh := range in.Foto {
		if fh.Size > maksUkuranFoto {
			return nil, nil, httpx.BadRequest(fmt.Sprintf("Foto ke-%d maksimal %d MB", i+1, maksUkuranFoto>>20), nil)
		}
	}
	return bukaFoto(in.Foto, keterangan)
}

func bukaFoto(headers []*multipart.FileHeader, keterangan []string) ([]NewFoto, func(), error) {
	var files []multipart.File
	tutup := func() {
		for _, f := range files {
			f.Close()
		}
	}

	foto := make([]NewFoto, 0, len(headers))
	for i, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			tutup()
			return nil, nil, fmt.Errorf("buka foto ke-%d: %w", i+1, err)
		}
		files = append(files, f)

		format, ok, err := photo.Detect(f)
		if err != nil {
			tutup()
			return nil, nil, fmt.Errorf("baca foto ke-%d: %w", i+1, err)
		}
		if !ok {
			tutup()
			return nil, nil, httpx.BadRequest(fmt.Sprintf("Foto ke-%d harus berformat JPG, PNG, WEBP, atau HEIC", i+1), nil)
		}

		foto = append(foto, NewFoto{
			Isi:         f,
			Ukuran:      fh.Size,
			ContentType: format.ContentType,
			Ekstensi:    format.Extension,
			Keterangan:  keterangan[i],
		})
	}
	return foto, tutup, nil
}
