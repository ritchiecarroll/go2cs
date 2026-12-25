package tty

type Tty interface {
	Start() error
	Stop() error
}

type Plain struct{ N int }

func (p *Plain) Start() error { p.N++; return nil }
func (p *Plain) Stop() error  { p.N--; return nil }
