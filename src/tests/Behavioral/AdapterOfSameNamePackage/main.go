// AdapterOfSameNamePackage guards the search for an adapter that another package publishes. A key of that search spells
// packages by name, so aws/http's record for its own ResponseError answered for smithy/http's, and crypto/mlkem's for
// the library's crypto.Encapsulator answered for the one kem/crypto declares: the cast named an adapter that nothing
// declares, or one of another interface, and the project did not build.
package main

import (
	"crypto/mlkem"
	"errors"
	"fmt"

	awshttp "AdapterOfSameNamePackage/aws/http"
	"AdapterOfSameNamePackage/client"
	"AdapterOfSameNamePackage/kem/crypto"
	smithyhttp "AdapterOfSameNamePackage/smithy/http"
)

func main() {
	for _, status := range []int{100, 200, 404} {
		body, err := client.Get(status)

		var s *smithyhttp.ResponseError
		var a *awshttp.ResponseError

		fmt.Printf("%d %q %v aws=%t smithy=%t\n", status, body, err, errors.As(err, &a), errors.As(err, &s))
	}

	fmt.Println(awshttp.Wrap(500), "|", awshttp.Fail(3))

	for _, err := range client.Codes(4) {
		_, isAws := err.(awshttp.Code)
		_, isSmithy := err.(smithyhttp.Code)
		fmt.Printf("%v %T aws=%t smithy=%t\n", err, err, isAws, isSmithy)
	}

	for _, c := range append(client.Coders(418), awshttp.AsCoder(&awshttp.ResponseError{ResponseError: &smithyhttp.ResponseError{Status: 9}})) {
		_, isSmithy := c.(*smithyhttp.ResponseError)
		fmt.Println(c.StatusCode(), isSmithy)
	}

	// The same two conversions in the package that shares neither name.
	var err error = &smithyhttp.ResponseError{Status: 1, Err: errors.New("main")}
	fmt.Println(err)
	err = &awshttp.ResponseError{ResponseError: &smithyhttp.ResponseError{Status: 2, Err: errors.New("main")}, RequestID: "m"}
	fmt.Println(err)

	d, kerr := mlkem.GenerateKey768()
	if kerr != nil {
		panic(kerr)
	}

	std, own := client.Keys(d.EncapsulationKey())
	shared, sealed := own.Encapsulate()
	opened, derr := d.Decapsulate(sealed)
	fmt.Println(len(std.Bytes()), len(own.Bytes()), len(shared), string(shared) == string(opened), derr)

	_, isKey := own.(*mlkem.EncapsulationKey768)
	fmt.Println(isKey, any(std) == any(own), crypto.New(d.EncapsulationKey()) == own)
}
