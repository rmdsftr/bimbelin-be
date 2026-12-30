package jadwal

import (
	"fmt"
	"time"
)

var bulan = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func Pertemuan(mapel string, tanggal time.Time, mulaiMenit int) string {
	return fmt.Sprintf("pertemuan %s %s", mapel, Waktu(tanggal, mulaiMenit))
}

func Waktu(tanggal time.Time, mulaiMenit int) string {
	return fmt.Sprintf("%s, %02d.%02d", Tanggal(tanggal), mulaiMenit/60, mulaiMenit%60)
}

func Tanggal(tanggal time.Time) string {
	return fmt.Sprintf("%d %s %d", tanggal.Day(), bulan[tanggal.Month()-1], tanggal.Year())
}
