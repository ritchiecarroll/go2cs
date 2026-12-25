package httpsig

type Signer interface{ Sign(s string) string }
type Alg string

type signer struct{ alg Alg }

func (s *signer) Sign(x string) string { return string(s.alg) + ":" + x }

func New(a Alg) Signer { return &signer{a} }
