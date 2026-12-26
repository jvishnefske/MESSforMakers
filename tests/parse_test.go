package tests

import (
	"strconv"
	"testing"
	"time"

	"github.com/makeict/MESSforMakers/util"
)

func TestParsePage(t *testing.T) {
	cases := map[string]int{
		"":                             1,
		"1":                            1,
		"7":                            7,
		"0":                            1,
		"-3":                           1,
		"2.9":                          1,
		"1e9":                          1,
		"NaN":                          1,
		"abc":                          1,
		strconv.Itoa(util.MaxPage):     util.MaxPage,
		strconv.Itoa(util.MaxPage + 1): 1,
		"99999999999999999999999":      1,
	}
	for in, want := range cases {
		if got := util.ParsePage(in); got != want {
			t.Errorf("ParsePage(%q) = %d, want %d", in, got, want)
		}
	}
}

var fixedNow = time.Date(2026, time.December, 26, 12, 0, 0, 0, time.UTC)

func TestParseDOB(t *testing.T) {
	cases := []struct {
		mm, dd, yyyy string
		want         time.Time
	}{
		{"06", "09", "1985", time.Date(1985, 6, 9, 0, 0, 0, 0, time.UTC)},
		{"6", "9", "1985", time.Date(1985, 6, 9, 0, 0, 0, 0, time.UTC)},
		{"02", "29", "2000", time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC)},
		{"01", "01", "1900", time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"12", "26", "2026", time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		got, err := util.ParseDOB(tc.mm, tc.dd, tc.yyyy, fixedNow)
		if err != nil || !got.Equal(tc.want) {
			t.Errorf("ParseDOB(%q, %q, %q) = %v, %v; want %v", tc.mm, tc.dd, tc.yyyy, got, err, tc.want)
		}
	}
}

func TestParseDOBRejects(t *testing.T) {
	bad := [][3]string{
		{"13", "01", "1985"}, {"0", "01", "1985"}, {"04", "31", "1985"}, {"02", "29", "2001"},
		{"001", "01", "1985"}, {"+1", "01", "1985"}, {"01", "01", "85"}, {"01", "01", "1899"},
		{"12", "27", "2026"}, {"01", "01", "2027"}, {"", "", ""}, {"٠١", "01", "1985"},
	}
	for _, in := range bad {
		if d, err := util.ParseDOB(in[0], in[1], in[2], fixedNow); err != util.ErrBadDate {
			t.Errorf("ParseDOB(%q) = %v, %v; want ErrBadDate", in, d, err)
		}
	}
}

func TestIntOK(t *testing.T) {
	if n, ok := util.IntOK("42", 1, 100); !ok || n != 42 {
		t.Errorf("IntOK(42) = %d, %v", n, ok)
	}
	for _, in := range []string{"0", "101", "x", ""} {
		if _, ok := util.IntOK(in, 1, 100); ok {
			t.Errorf("IntOK(%q) accepted", in)
		}
	}
}
