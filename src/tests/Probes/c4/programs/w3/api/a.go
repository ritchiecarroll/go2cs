package api

type KeyManager interface {
	Get() int
	Close() error
}
