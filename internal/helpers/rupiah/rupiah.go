package rupiah

import (
	"strings"

	"github.com/shopspring/decimal"
)

func Format(n decimal.Decimal) string {
	awalan := "Rp"
	if n.IsNegative() {
		awalan = "-Rp"
	}

	bulat, pecahan, _ := strings.Cut(n.Abs().StringFixed(2), ".")
	for i := len(bulat) - 3; i > 0; i -= 3 {
		bulat = bulat[:i] + "." + bulat[i:]
	}
	if pecahan != "00" {
		bulat += "," + pecahan
	}
	return awalan + bulat
}
