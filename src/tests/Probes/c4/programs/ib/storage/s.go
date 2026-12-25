package storage

type Reader interface{ Area() int }
type Handler interface{ Err() error }
