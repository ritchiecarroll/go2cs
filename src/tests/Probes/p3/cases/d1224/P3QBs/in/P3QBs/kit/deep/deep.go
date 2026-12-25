package deep

type Thing struct{ S string }

func (t Thing) Who() string { return "near deep " + t.S }

const Tag = "near deep tag"
