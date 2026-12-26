package util

import (
	"errors"
	"time"
)

// MaxPage is the highest list page a client may ask for.
const MaxPage = 1000000

// MinDOBYear is the earliest birth year the signup form accepts.
const MinDOBYear = 1900

// ErrBadDate is returned by ParseDOB for anything that is not a real past date.
var ErrBadDate = errors.New("not a valid date of birth")

// ParsePage reads a 1-based page number from a query value. Anything that is not a
// whole number between 1 and MaxPage gives page 1.
func ParsePage(s string) int {
	n, ok := IntOK(s, 1, MaxPage)
	if !ok {
		return 1
	}
	return n
}

// ParseDOB reads the signup form's month and day (one or two digits) and year
// (four digits) as a calendar date between MinDOBYear and now, in UTC.
func ParseDOB(mm, dd, yyyy string, now time.Time) (time.Time, error) {
	m, okM := digits(mm, 1, 2, 1, 12)
	d, okD := digits(dd, 1, 2, 1, 31)
	y, okY := digits(yyyy, 4, 4, MinDOBYear, now.Year())
	if !okM || !okD || !okY {
		return time.Time{}, ErrBadDate
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	// time.Date normalises 31 April to 1 May; such dates do not exist.
	if t.Day() != d || t.After(now) {
		return time.Time{}, ErrBadDate
	}
	return t, nil
}

// digits parses s as an unsigned decimal of minLen to maxLen ASCII digits whose
// value lies in [lo, hi].
func digits(s string, minLen, maxLen, lo, hi int) (int, bool) {
	if len(s) < minLen || len(s) > maxLen {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, n >= lo && n <= hi
}
