package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type MyCustomClaims struct {
	Foo string `json:"foo"`
	jwt.RegisteredClaims
}

func main() {
	key := []byte("AllYourBase")
	at := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	clock := jwt.WithTimeFunc(func() time.Time { return at })
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"foo": "bar", "nbf": time.Date(2015, 10, 10, 12, 0, 0, 0, time.UTC).Unix()})
	s, err := token.SignedString(key)
	fmt.Println(s, err)
	parsed, err := jwt.Parse(s, func(token *jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if claims, ok := parsed.Claims.(jwt.MapClaims); ok {
		fmt.Println(claims["foo"], claims["nbf"], err, parsed.Valid)
	}
	claims := MyCustomClaims{"bar", jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(at.Add(24 * time.Hour)), IssuedAt: jwt.NewNumericDate(at), Issuer: "test", Subject: "somebody", ID: "1", Audience: []string{"somebody_else"}}}
	s, err = jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(key)
	fmt.Println(s, err)
	keyFn := func(*jwt.Token) (any, error) { return key, nil }
	t2, err := jwt.ParseWithClaims(s, &MyCustomClaims{}, keyFn, clock, jwt.WithIssuer("test"), jwt.WithAudience("somebody_else"))
	if c, ok := t2.Claims.(*MyCustomClaims); ok {
		fmt.Println(c.Foo, c.Issuer, c.ExpiresAt, err)
	}
	late := jwt.WithTimeFunc(func() time.Time { return at.Add(48 * time.Hour) })
	_, err = jwt.ParseWithClaims(s, &MyCustomClaims{}, keyFn, late, jwt.WithIssuer("other"))
	fmt.Println(err, errors.Is(err, jwt.ErrTokenExpired), errors.Is(err, jwt.ErrTokenInvalidIssuer), errors.Is(err, jwt.ErrTokenMalformed))
	_, err = jwt.Parse("nonsense", keyFn)
	fmt.Println(err, errors.Is(err, jwt.ErrTokenMalformed))
	_, err = jwt.Parse(s[:len(s)-3]+"abc", keyFn, clock)
	fmt.Println(err, errors.Is(err, jwt.ErrTokenSignatureInvalid))
	_, err = jwt.Parse(s, keyFn, jwt.WithValidMethods([]string{"RS256"}))
	fmt.Println(err)
	rk, _ := rsa.GenerateKey(rand.Reader, 2048)
	ek, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	pub, ed, _ := ed25519.GenerateKey(rand.Reader)
	for _, c := range []struct {
		m         jwt.SigningMethod
		priv, pub any
	}{{jwt.SigningMethodRS256, rk, &rk.PublicKey}, {jwt.SigningMethodPS384, rk, &rk.PublicKey}, {jwt.SigningMethodES256, ek, &ek.PublicKey}, {jwt.SigningMethodEdDSA, ed, pub}} {
		s, err := jwt.NewWithClaims(c.m, claims).SignedString(c.priv)
		if err != nil {
			fmt.Println(c.m.Alg(), err)
			continue
		}
		t, err := jwt.Parse(s, func(*jwt.Token) (any, error) { return c.pub, nil }, clock)
		_, bad := jwt.Parse(s, keyFn, clock)
		fmt.Println(c.m.Alg(), t.Valid, err, bad)
	}
}
