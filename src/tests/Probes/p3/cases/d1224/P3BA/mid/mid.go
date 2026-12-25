package mid

import "P3BA/lib"

type Mid lib.Key

func (m Mid) Twice() Mid {
	for i := range m {
		m[i] *= 2
	}
	return m
}

func (m *Mid) Bump() { m[0]++ }
