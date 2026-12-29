package mailer

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/resend/resend-go/v4"

	"bimbelin/internal/platform/config"
)

const (
	namaAplikasi  = "Bimbel.in"
	maksAntrean   = 500
	maksPercobaan = 3
	jedaPercobaan = 2 * time.Second
	batasKirim    = 10 * time.Second
)

//go:embed email.html
var isiTampilan string

var tampilan = template.Must(template.New("email").Funcs(template.FuncMap{
	"pecahNama":  func(teks string) []string { return strings.Split(teks, namaAplikasi) },
	"pecahBaris": func(teks string) []string { return strings.Split(teks, "\n") },
}).Parse(isiTampilan))

var (
	zonaWIB   = time.FixedZone("WIB", 7*60*60)
	namaHari  = [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
	hariPenuh = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	namaBulan = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
)

type Surat struct {
	Kepada     string
	Judul      string
	Cuplikan   string
	Nickname   string
	Isi        string
	Nominal    string
	Rincian    []Baris
	Tombol     string
	Tujuan     string
	Peringatan string
	Kunci      string
}

type Baris struct {
	Label    string
	Lama     string
	Nilai    string
	Tambahan string
}

type Resend struct {
	client   *resend.Client
	pengirim string
	alamat   string
	antrean  chan Surat
	berhenti chan struct{}
	selesai  chan struct{}
}

func Tanggal(t time.Time) string {
	return fmt.Sprintf("%s, %s", namaHari[t.Weekday()], TanggalTanpaHari(t))
}

func TanggalPenuh(t time.Time) string {
	return fmt.Sprintf("%s, %s", hariPenuh[t.Weekday()], TanggalTanpaHari(t))
}

func TanggalTanpaHari(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), namaBulan[t.Month()-1], t.Year())
}

func TanggalSingkat(t time.Time) string {
	return fmt.Sprintf("%s %d %s", namaHari[t.Weekday()], t.Day(), namaBulan[t.Month()-1])
}

func Waktu(t time.Time) string {
	t = t.In(zonaWIB)
	return fmt.Sprintf("%s, %02d.%02d", Tanggal(t), t.Hour(), t.Minute())
}

func NewResend(cfg config.Email) *Resend {
	r := &Resend{
		client:   resend.NewClient(cfg.APIKey),
		pengirim: cfg.From,
		alamat:   cfg.FrontendURL,
		antrean:  make(chan Surat, maksAntrean),
		berhenti: make(chan struct{}),
		selesai:  make(chan struct{}),
	}
	go r.jalankan()
	return r
}

func (r *Resend) Kirim(s Surat) {
	select {
	case r.antrean <- s:
	default:
		slog.Error("antrean email penuh", slog.String("judul", s.Judul), slog.String("kepada", s.Kepada))
	}
}

func (r *Resend) Tutup(batas time.Duration) {
	close(r.berhenti)
	select {
	case <-r.selesai:
	case <-time.After(batas):
		slog.Error("antrean email belum habis saat server berhenti", slog.Int("sisa", len(r.antrean)))
	}
}

func (r *Resend) jalankan() {
	defer close(r.selesai)
	for {
		select {
		case s := <-r.antrean:
			r.proses(s)
		case <-r.berhenti:
			r.habiskan()
			return
		}
	}
}

func (r *Resend) habiskan() {
	for {
		select {
		case s := <-r.antrean:
			r.proses(s)
		default:
			return
		}
	}
}

func (r *Resend) proses(s Surat) {
	if err := r.kirimSurat(s); err != nil {
		slog.Error("kirim email gagal", slog.String("judul", s.Judul), slog.String("kepada", s.Kepada), slog.Any("error", err))
		return
	}
	slog.Info("email terkirim", slog.String("judul", s.Judul))
}

func (r *Resend) kirimSurat(s Surat) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()

	html, err := susunHTML(s, r.alamat)
	if err != nil {
		return err
	}

	kunci := s.Kunci
	if kunci == "" {
		kunci = uuid.NewString()
	}
	permintaan := &resend.SendEmailRequest{
		From:    r.pengirim,
		To:      []string{s.Kepada},
		Subject: s.Judul,
		Html:    html,
		Headers: map[string]string{"X-Entity-Ref-ID": kunci},
	}

	for percobaan := 1; ; percobaan++ {
		err := r.panggil(permintaan, kunci)
		if err == nil || sudahPernahTerkirim(err) {
			return nil
		}
		if percobaan == maksPercobaan || !bisaDiulang(err) {
			return fmt.Errorf("percobaan ke-%d: %w", percobaan, err)
		}
		time.Sleep(time.Duration(percobaan) * jedaPercobaan)
	}
}

func (r *Resend) panggil(permintaan *resend.SendEmailRequest, kunci string) error {
	ctx, cancel := context.WithTimeout(context.Background(), batasKirim)
	defer cancel()

	_, err := r.client.Emails.SendWithOptions(ctx, permintaan, &resend.SendEmailOptions{IdempotencyKey: kunci})
	return err
}

func susunHTML(s Surat, alamat string) (string, error) {
	var html bytes.Buffer
	data := struct {
		Surat
		Alamat string
	}{s, alamat}
	if err := tampilan.Execute(&html, data); err != nil {
		return "", fmt.Errorf("susun tampilan email: %w", err)
	}
	return html.String(), nil
}

func sudahPernahTerkirim(err error) bool {
	var ditolak *resend.ResendError
	return errors.As(err, &ditolak) && ditolak.Name == "invalid_idempotent_request"
}

func bisaDiulang(err error) bool {
	var batas *resend.RateLimitError
	if errors.As(err, &batas) {
		return batas.Name == "rate_limit_exceeded"
	}
	var ditolak *resend.ResendError
	if errors.As(err, &ditolak) {
		return ditolak.StatusCode == http.StatusConflict || ditolak.StatusCode >= http.StatusInternalServerError
	}
	return true
}
