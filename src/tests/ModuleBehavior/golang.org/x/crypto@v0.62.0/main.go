package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/cryptobyte"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
	"golang.org/x/crypto/nacl/box"
	"golang.org/x/crypto/nacl/secretbox"
	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/scrypt"
	"golang.org/x/crypto/sha3"
	"golang.org/x/crypto/ssh"
)

func main() {
	word, salt := []byte("password"), []byte("some salt of 16b")
	show := func(name string, b []byte, err error) { fmt.Println(name, hex.EncodeToString(b), err) }
	show("argon2", argon2.IDKey(word, salt, 1, 1024, 2, 16), nil)
	show("pbkdf2", pbkdf2.Key(word, salt, 100, 16, sha3.New256), nil)
	k, err := scrypt.Key(word, salt, 1024, 8, 1, 16)
	show("scrypt", k, err)
	sum := blake2b.Sum256(word)
	show("blake2b", sum[:], nil)
	key := make([]byte, 32)
	_, err = io.ReadFull(hkdf.New(sha3.New256, word, salt, []byte("info")), key)
	show("hkdf", key, err)

	h, err := bcrypt.GenerateFromPassword(word, bcrypt.MinCost)
	cost, _ := bcrypt.Cost(h)
	fmt.Println(cost, err, bcrypt.CompareHashAndPassword(h, word), bcrypt.CompareHashAndPassword(h, salt))

	a, err := chacha20poly1305.New(key)
	sealed := a.Seal(nil, make([]byte, a.NonceSize()), []byte("text"), []byte("more"))
	show("chacha20poly1305", sealed, err)
	_, err = a.Open(nil, make([]byte, a.NonceSize()), sealed, []byte("other"))
	fmt.Println(err)

	var nonce [24]byte
	var secret [32]byte
	copy(secret[:], key)
	shut := secretbox.Seal(nonce[:], []byte("hidden"), &nonce, &secret)
	opened, ok := secretbox.Open(nil, shut[24:], &nonce, &secret)
	show("secretbox", shut[24:], nil)
	fmt.Println(string(opened), ok)
	pub, priv, err := box.GenerateKey(bytes.NewReader(bytes.Repeat([]byte{7}, 64)))
	show("box", pub[:], err)
	own, err := curve25519.X25519(priv[:], curve25519.Basepoint)
	fmt.Println(bytes.Equal(own, pub[:]), err)

	signer, err := ssh.NewSignerFromKey(ed25519.NewKeyFromSeed(key))
	fmt.Print(string(ssh.MarshalAuthorizedKey(signer.PublicKey())), ssh.FingerprintSHA256(signer.PublicKey()), " ", err, "\n")
	parsed, comment, _, _, err := ssh.ParseAuthorizedKey(append(bytes.TrimSpace(ssh.MarshalAuthorizedKey(signer.PublicKey())), " a@b"...))
	fmt.Println(parsed.Type(), comment, err)

	var c cryptobyte.Builder
	c.AddUint16(5)
	c.AddUint8LengthPrefixed(func(c *cryptobyte.Builder) { c.AddBytes([]byte("abc")) })
	wire, err := c.Bytes()
	s := cryptobyte.String(wire)
	var n uint16
	var inner cryptobyte.String
	fmt.Println(wire, err, s.ReadUint16(&n), s.ReadUint8LengthPrefixed(&inner), n, string(inner), s.Empty())
}
