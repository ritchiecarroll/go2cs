package lib

import (
	"encoding/json"
	"reflect"
)

func Decode[T any](s string) (T, error) {
	var v T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

func DecodeMap[T any](s string) (map[string]T, error) {
	var v map[string]T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

func DecodeGroups[T any](s string) (map[string][]T, error) {
	var v map[string][]T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

type Page[T any] struct {
	Items map[string][]T
	Next  *[]T
}

func DecodePage[T any](s string) (Page[T], error) {
	var v Page[T]
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

func NewSlice[T any]() int { return reflect.New(reflect.TypeOf([]T{})).Elem().Len() }

func CountGroups[T any](s string) (int, error) {
	var v map[string][]T
	err := json.Unmarshal([]byte(s), &v)
	return len(v), err
}
