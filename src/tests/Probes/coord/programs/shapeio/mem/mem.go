package mem

import (
	"context"
	"io"
	"strings"
	"time"
)

type Mem struct{ Text string }

func (m *Mem) Name() string { return "mem" }

func (m *Mem) Load(fn func(rd io.Reader) error) error { return fn(strings.NewReader(m.Text)) }

func (m *Mem) Run(ctx context.Context, fn func(ctx context.Context, d time.Duration) error) error {
	return fn(ctx, 3*time.Second)
}

func (m *Mem) All() map[string]io.Reader { return map[string]io.Reader{"a": strings.NewReader(m.Text)} }
