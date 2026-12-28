package api

type Object interface{ Version() int }

func Own[T Object](x T) int { return x.Version() }
