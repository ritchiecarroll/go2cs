// Package stclib is the shape of azcore's datetime package: defined types over one struct of another package.
package stclib

import "time"

type (
	PlainDate time.Time
	Seconds   time.Time
)

func (p PlainDate) MarshalText() ([]byte, error) {
	return []byte(time.Time(p).Format("2006-01-02")), nil
}

func (s Seconds) MarshalText() ([]byte, error) { return []byte(time.Time(s).Format("05")), nil }

func (p *PlainDate) UnmarshalText(b []byte) error {
	t, err := time.Parse("2006-01-02", string(b))
	*p = PlainDate(t)

	return err
}

func (s *Seconds) UnmarshalText(b []byte) error {
	t, err := time.Parse("05", string(b))
	*s = Seconds(t)

	return err
}

type Pt struct{ X, Y int }

type Grid struct {
	Cells [3]int
	In    Pt
	Name  string
}
