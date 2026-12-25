package imds

import (
	"fmt"

	awshttp "example.com/u3/aws/http"
	smithyhttp "example.com/u3/smithy/http"
)

func Get(code int) (out string, err error) {
	if code < 200 {
		return out, awshttp.Wrap(code)
	}
	if code >= 300 {
		return out, &smithyhttp.ResponseError{Code: code, Err: fmt.Errorf("failed")}
	}
	return "ok", nil
}
