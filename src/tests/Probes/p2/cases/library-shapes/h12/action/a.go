package action

import "helm.sh/helm/cfg"

type info struct{ n *int }

func Run() int {
	ts := cfg.Now()
	i := info{&ts.N}
	*i.n++
	return ts.N
}
