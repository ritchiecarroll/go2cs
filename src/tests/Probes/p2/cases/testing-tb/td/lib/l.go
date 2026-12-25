package lib

import (
	"context"
	"io"
	"testing"
)

// All has every exported method of testing.TB and not the unexported one.
type All struct{ N string }

func (a *All) ArtifactDir() string               { return "" }
func (a *All) Attr(k, v string)                  {}
func (a *All) Cleanup(func())                    {}
func (a *All) Error(args ...any)                 {}
func (a *All) Errorf(format string, args ...any) {}
func (a *All) Fail()                             {}
func (a *All) FailNow()                          {}
func (a *All) Failed() bool                      { return false }
func (a *All) Fatal(args ...any)                 {}
func (a *All) Fatalf(format string, args ...any) {}
func (a *All) Helper()                           {}
func (a *All) Log(args ...any)                   {}
func (a *All) Logf(format string, args ...any)   {}
func (a *All) Name() string                      { return a.N }
func (a *All) Setenv(key, value string)          {}
func (a *All) Chdir(dir string)                  {}
func (a *All) Skip(args ...any)                  {}
func (a *All) SkipNow()                          {}
func (a *All) Skipf(format string, args ...any)  {}
func (a *All) Skipped() bool                     { return false }
func (a *All) TempDir() string                   { return "" }
func (a *All) Context() context.Context          { return context.Background() }
func (a *All) Output() io.Writer                 { return io.Discard }

// Own has a private method of its own package beside them.
type Own struct{ All }

func (o *Own) private() {}

// Priv is an interface with this package's private.
type Priv interface{ private() }

type Emb struct {
	testing.TB
	*All
}

type Tag struct{ testing.TB }

func (Tag) private()     {}
func (Tag) Name() string { return "tag" }

func AskPriv(v any) bool { _, ok := v.(Priv); return ok }
