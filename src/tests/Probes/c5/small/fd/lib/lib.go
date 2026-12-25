package lib

import "example.com/fd/lib2"

type chainHolder struct{ lib2.Inner }
type Chain struct{ chainHolder }

func New() Chain { return Chain{chainHolder{lib2.New()}} }
