package reminder

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

type fakeService struct {
	hasil    []func() error
	panggil  []string
	bertanda bool
}

func (f *fakeService) KirimReminder(ctx context.Context, tanggal time.Time) error {
	f.panggil = append(f.panggil, time.Now().In(zonaWIB).Format("02 15:04")+" untuk "+tanggal.Format("02"))
	_, f.bertanda = ctx.Deadline()
	if len(f.hasil) == 0 {
		return nil
	}
	hasil := f.hasil[0]
	f.hasil = f.hasil[1:]
	return hasil()
}

func TestScheduler(t *testing.T) {
	gagal := func() error { return errors.New("database mati") }
	panik := func() error { panic("rusak") }
	berhasil := func() error { return nil }
	cases := []struct {
		test  string
		nyala time.Duration
		lama  time.Duration
		hasil []func() error
		want  []string
	}{
		{test: "nyala jam 15.00", nyala: 15 * time.Hour, lama: 6 * time.Hour, want: []string{"02 20:00 untuk 03"}},
		{test: "nyala tepat jam 20.00", nyala: 20 * time.Hour, lama: time.Hour, want: []string{"02 20:00 untuk 03"}},
		{test: "nyala jam 21.00", nyala: 21 * time.Hour, lama: time.Hour, want: []string{"02 21:00 untuk 03"}},
		{test: "nyala jam 23.59", nyala: 23*time.Hour + 59*time.Minute, lama: 2 * time.Hour, want: []string{"02 23:59 untuk 03"}},
		{test: "nyala jam 00.30", nyala: 30 * time.Minute, lama: 19 * time.Hour},
		{test: "jalan tiga hari", nyala: 15 * time.Hour, lama: 72 * time.Hour, want: []string{"02 20:00 untuk 03", "03 20:00 untuk 04", "04 20:00 untuk 05"}},
		{test: "gagal dua kali lalu berhasil", nyala: 15 * time.Hour, lama: 30 * time.Hour, hasil: []func() error{gagal, gagal, berhasil}, want: []string{"02 20:00 untuk 03", "02 20:05 untuk 03", "02 20:10 untuk 03", "03 20:00 untuk 04"}},
		{test: "panic lalu berhasil", nyala: 15 * time.Hour, lama: 6 * time.Hour, hasil: []func() error{panik, berhasil}, want: []string{"02 20:00 untuk 03", "02 20:05 untuk 03"}},
		{test: "gagal sampai ganti hari", nyala: 23*time.Hour + 57*time.Minute, lama: 21 * time.Hour, hasil: []func() error{gagal, berhasil}, want: []string{"02 23:57 untuk 03", "03 20:00 untuk 04"}},
	}
	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				time.Sleep(time.Until(time.Date(2000, 1, 2, 0, 0, 0, 0, zonaWIB).Add(c.nyala)))
				svc := &fakeService{hasil: c.hasil}
				ctx, stop := context.WithCancel(t.Context())
				selesai := NewScheduler(svc).Mulai(ctx)

				time.Sleep(c.lama)
				stop()
				<-selesai

				if !slices.Equal(svc.panggil, c.want) {
					t.Errorf("dipanggil %v, seharusnya %v", svc.panggil, c.want)
				}
				if len(c.want) > 0 && !svc.bertanda {
					t.Error("proses reminder tidak punya batas waktu")
				}
			})
		})
	}
}

func TestSchedulerBerhenti(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		selesai := NewScheduler(&fakeService{}).Mulai(ctx)
		time.Sleep(time.Hour)

		mulai := time.Now()
		stop()
		<-selesai
		if lama := time.Since(mulai); lama > 0 {
			t.Errorf("baru berhenti setelah %s", lama)
		}
	})
}
