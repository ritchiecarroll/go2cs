package slog

import "log/slog"

type Levels map[string]slog.Level

func (l Levels) Max() slog.Level {
	m := slog.LevelDebug
	for _, v := range l {
		if v > m {
			m = v
		}
	}
	return m
}
