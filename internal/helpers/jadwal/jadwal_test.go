package jadwal

import (
	"testing"
	"time"
)

func TestPertemuan(t *testing.T) {
	cases := []struct {
		tanggal time.Time
		menit   int
		want    string
	}{
		{tanggal: time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), menit: 10 * 60, want: "pertemuan Matematika 5 Jan 2027, 10.00"},
		{tanggal: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), menit: 9*60 + 5, want: "pertemuan Matematika 31 Des 2026, 09.05"},
		{tanggal: time.Date(2027, 5, 17, 0, 0, 0, 0, time.UTC), menit: 0, want: "pertemuan Matematika 17 Mei 2027, 00.00"},
	}
	for _, c := range cases {
		if got := Pertemuan("Matematika", c.tanggal, c.menit); got != c.want {
			t.Errorf("Pertemuan() = %q, seharusnya %q", got, c.want)
		}
	}
}

func TestTanggal(t *testing.T) {
	cases := []struct {
		tanggal time.Time
		want    string
	}{
		{tanggal: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), want: "28 Des 2026"},
		{tanggal: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), want: "1 Jan 2027"},
	}
	for _, c := range cases {
		if got := Tanggal(c.tanggal); got != c.want {
			t.Errorf("Tanggal() = %q, seharusnya %q", got, c.want)
		}
	}
}
