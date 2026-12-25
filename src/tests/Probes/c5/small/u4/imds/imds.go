package imds

import (
	"fmt"

	"example.com/u4/mw"
	smithyhttp "example.com/u4/smithy/http"
)

func Get(code int) (out string, err error) {
	if code < 200 {
		return out, mw.Wrap(code)
	}
	if code >= 300 {
		return out, &smithyhttp.ResponseError{Code: code, Err: fmt.Errorf("failed")}
	}
	return "ok", nil
}
