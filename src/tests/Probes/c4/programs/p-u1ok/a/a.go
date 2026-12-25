package a

import (
	"sync"
	"u1ok/runner"
)

var base = 40

func two() int { return base + 2 }

var R = runner.Direct(two)

func viaWG() int { var wg sync.WaitGroup; n := 0; wg.Go(func() { n = base }); wg.Wait(); return n }

var W = viaWG()

var G = func() int { c := make(chan int); go func() { c <- base }(); return <-c }()

var ready bool

func start() bool { c := make(chan bool); i := starter(real{}); i.Go(func() { c <- base == 40 }); return <-c }

type starter interface{ Go(func()) }
type real struct{}

func (real) Go(f func()) { go f() }

func init() { ready = start() }
func Ready() bool { return ready }
