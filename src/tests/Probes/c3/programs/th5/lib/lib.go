package lib

type Both interface {
	Who() string
	Tag() string
}
type L struct{ S string }

func (l L) Who() string { return "L.Who " + l.S }
func (l L) Tag() string { return "L.Tag " + l.S }

type T struct{ S string }

func (l T) Tag() string { return "T.Tag " + l.S }

type W struct{ S string }

func (l *W) Who() string { return "W.Who " + l.S }

type PT struct{ T }
type PL struct{ L }
type PW struct{ *W }
type HB struct {
	*W
	T
	Both Both
}
type All struct{ S string }

func (a *All) Who() string { return "FIELD " + a.S }
func (a *All) Tag() string { return "FIELDTAG " + a.S }
