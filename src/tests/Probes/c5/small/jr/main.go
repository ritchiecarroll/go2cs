package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"net/http"

	"github.com/42wim/httpsig"
)

func main() {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	signer, algo, err := httpsig.NewSigner([]httpsig.Algorithm{httpsig.RSA_SHA256}, httpsig.DigestSha256, []string{httpsig.RequestTarget, "date", "digest"}, httpsig.Signature, 60)
	fmt.Println(algo, err)
	r, _ := http.NewRequest("POST", "http://example.com/in", nil)
	r.Header.Set("Date", "Thu, 24 Dec 2026 08:00:00 GMT")
	fmt.Println(signer.SignRequest(key, "key-1", r, []byte("body")))
	fmt.Println(r.Header.Get("Digest"))
	v, err := httpsig.NewVerifier(r)
	fmt.Println(v.KeyId(), err)
	fmt.Println(v.Verify(crypto.PublicKey(&key.PublicKey), algo))
	r.Header.Set("Date", "Fri, 25 Dec 2026 08:00:00 GMT")
	v, _ = httpsig.NewVerifier(r)
	fmt.Println(v.Verify(&key.PublicKey, algo))
}
