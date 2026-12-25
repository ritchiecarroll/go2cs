package lib

import "time"

type (
	PlainDate time.Time
	Unix      time.Time
	RFC3339   time.Time
)

func (p PlainDate) MarshalText() ([]byte, error) { return []byte(time.Time(p).Format("2006-01-02")), nil }

func (u Unix) MarshalText() ([]byte, error) { return []byte(time.Time(u).Format("05")), nil }

func (p *PlainDate) UnmarshalText(b []byte) error {
	t, err := time.Parse("2006-01-02", string(b))
	*p = PlainDate(t)
	return err
}

func (u *Unix) UnmarshalText(b []byte) error {
	t, err := time.Parse("05", string(b))
	*u = Unix(t)
	return err
}

type Pt struct{ X, Y int }
