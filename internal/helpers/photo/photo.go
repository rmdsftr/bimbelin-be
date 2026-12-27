package photo

import (
	"errors"
	"io"
	"net/http"
	"slices"
)

type Format struct {
	ContentType string
	Extension   string
}

var (
	JPEG = Format{ContentType: "image/jpeg", Extension: "jpg"}
	PNG  = Format{ContentType: "image/png", Extension: "png"}
	WEBP = Format{ContentType: "image/webp", Extension: "webp"}
	HEIC = Format{ContentType: "image/heic", Extension: "heic"}
)

var heicBrands = []string{"heic", "heix", "heim", "heis", "hevc", "hevx", "mif1", "msf1"}

func Detect(f io.ReadSeeker) (Format, bool, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return Format{}, false, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Format{}, false, err
	}
	head = head[:n]

	switch http.DetectContentType(head) {
	case JPEG.ContentType:
		return JPEG, true, nil
	case PNG.ContentType:
		return PNG, true, nil
	case WEBP.ContentType:
		return WEBP, true, nil
	}
	if len(head) >= 12 && string(head[4:8]) == "ftyp" && slices.Contains(heicBrands, string(head[8:12])) {
		return HEIC, true, nil
	}
	return Format{}, false, nil
}
