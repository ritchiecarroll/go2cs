package lim

import "context"

type Backend interface{ Name() string }

func Wrap[B Backend, C any](f func(ctx context.Context, cfg C, log func(string, ...any)) (B, error)) func(ctx context.Context, cfg C) (Backend, error) {
	return func(ctx context.Context, cfg C) (Backend, error) {
		b, err := f(ctx, cfg, func(string, ...any) {})
		if err != nil {
			return nil, err
		}
		return b, nil
	}
}
