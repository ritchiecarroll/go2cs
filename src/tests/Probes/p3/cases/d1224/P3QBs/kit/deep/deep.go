package deep

type Thing struct{ S string }

func (t Thing) Who() string { return "root deep " + t.S }

const Tag = "root deep tag"
