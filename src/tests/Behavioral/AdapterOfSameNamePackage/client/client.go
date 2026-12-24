// Package client imports both packages named http and converts the types of both.
package client

import (
	stdcrypto "crypto"
	"crypto/mlkem"
	"errors"

	awshttp "AdapterOfSameNamePackage/aws/http"
	"AdapterOfSameNamePackage/kem/crypto"
	smithyhttp "AdapterOfSameNamePackage/smithy/http"
)

// Get converts a pointer of each package: aws/http publishes the adapter of its own, smithy/http publishes none.
func Get(status int) (body string, err error) {
	switch {
	case status < 200:
		return body, &awshttp.ResponseError{
			ResponseError: &smithyhttp.ResponseError{Status: status, Err: errors.New("early")},
			RequestID:     "1",
		}
	case status >= 300:
		return body, &smithyhttp.ResponseError{Status: status, Err: errors.New("late")}
	}
	return "ok", nil
}

// Codes converts a value of each.
func Codes(n int) []error { return []error{awshttp.Code{N: n}, smithyhttp.Code{N: n}} }

// Coders converts a pointer of each to an interface of aws/http.
func Coders(status int) []awshttp.Coder {
	s := &smithyhttp.ResponseError{Status: status}
	return []awshttp.Coder{&awshttp.ResponseError{ResponseError: s}, s}
}

// Keys converts one key to the library's interface and to the one of its name.
func Keys(k *mlkem.EncapsulationKey768) (stdcrypto.Encapsulator, crypto.Encapsulator) { return k, k }
