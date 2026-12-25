package lib

import "strconv"

type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

type Key[K comparable, V any] string

func (k Key[K, V]) String() string { return "key:" + string(k) }

type Small[T ~int | ~int8] uint8

func Grow[T ~int | ~int8](s Small[T], by T) Small[T] { return s + Small[T](by) }

type Code[T any] int64

func (c *Code[T]) Bump() { *c += 10 }

func (c Code[T]) String() string { return "code" + strconv.Itoa(int(c)) }
