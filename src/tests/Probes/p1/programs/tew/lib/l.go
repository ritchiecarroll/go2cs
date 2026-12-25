package lib

import "encoding/json"

type Failure interface{ error }

func Show[T error](e T) string { return e.Error() }

func ShowF[T Failure](e T) string { return e.Error() }

func Parse[T Failure](raw []byte) error {
	var e T
	if err := json.Unmarshal(raw, &e); err != nil {
		return err
	}
	return e
}
