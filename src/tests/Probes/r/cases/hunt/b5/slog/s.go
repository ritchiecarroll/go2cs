// Package slog republishes log/slog, as golang.org/x/exp/slog did.
package slog

import (
	"io"
	"log/slog"
)

type Handler = slog.Handler
type Level = slog.Level
type Attr = slog.Attr

func NewText(w io.Writer) Handler {
	return slog.NewTextHandler(w, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a Attr) Attr {
		if a.Key == "time" {
			return Attr{}
		}
		return a
	}})
}
