package rupiah

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestFormat(t *testing.T) {
	cases := []struct {
		nilai string
		want  string
	}{
		{nilai: "0.5", want: "Rp0,50"},
		{nilai: "500", want: "Rp500"},
		{nilai: "1000", want: "Rp1.000"},
		{nilai: "75000.25", want: "Rp75.000,25"},
		{nilai: "150000", want: "Rp150.000"},
		{nilai: "12500000", want: "Rp12.500.000"},
		{nilai: "0", want: "Rp0"},
		{nilai: "-500", want: "-Rp500"},
		{nilai: "-100000", want: "-Rp100.000"},
		{nilai: "-75000.25", want: "-Rp75.000,25"},
	}
	for _, c := range cases {
		if got := Format(decimal.RequireFromString(c.nilai)); got != c.want {
			t.Errorf("Format(%s) = %q, seharusnya %q", c.nilai, got, c.want)
		}
	}
}
