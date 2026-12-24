// Package httpsig stands in a directory whose name starts with a digit, as github.com/42wim/httpsig does.
package httpsig

type Signer interface{ Sign(text string) string }

type Algorithm string

type signer struct{ algorithm Algorithm }

func (s *signer) Sign(text string) string { return string(s.algorithm) + ":" + text }

func New(algorithm Algorithm) Signer { return &signer{algorithm} }
