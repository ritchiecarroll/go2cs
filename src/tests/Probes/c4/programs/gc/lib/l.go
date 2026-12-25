package lib

import (
	"encoding/json"
	"encoding/xml"
)

type store struct {
	json.Decoder
	X xml.Name
	N int
}
type App store
