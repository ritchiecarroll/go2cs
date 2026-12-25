package lim

type Backend interface{ Name() string }

func Wrap[B Backend, C any](f func(cfg C) (B, error)) func(cfg C) (Backend, error) {
	return func(cfg C) (Backend, error) {
		b, err := f(cfg)
		if err != nil {
			return nil, err
		}
		return b, nil
	}
}
