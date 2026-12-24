package meta

type Object interface{ GetName() string }

type Meta struct{ Name string }

func (m *Meta) GetName() string { return m.Name }

type GroupVersion struct{ Group, Version string }

func (gv *GroupVersion) Bump() string { gv.Version += "+"; return gv.Group + "/" + gv.Version }
