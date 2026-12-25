package store

type Store struct{ N int }

type K string

type AL = Store

type E interface{ Err() string }
