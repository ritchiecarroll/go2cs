package lib

type Kind bool

const (
	Upper Kind = true
	Lower Kind = false
)

func In(k Kind, i, j int) bool { return bool((k && i > j) || (!k && i < j)) }
