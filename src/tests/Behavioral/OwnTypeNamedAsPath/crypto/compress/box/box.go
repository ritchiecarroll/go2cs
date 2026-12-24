// Package box embeds pointers to types of packages whose path begins with a segment of its own path (crypto, compress) or
// with an import of this file (net): those are written from the root, beside own types named as segments of its path.
package box

import (
	"compress/gzip"
	"crypto"
	"crypto/dsa"
	"crypto/sha3"
	"io"
	"math/big"
	"net"
	"net/url"
)

type box struct{ size int }

type compress struct{ level int }

type key struct {
	*dsa.PrivateKey
	hash crypto.Hash
}

type sum struct{ *sha3.SHAKE }

type address struct {
	*url.URL
	ip net.IP
}

type writer struct {
	*gzip.Writer
	*compress
	*box
}

type All struct {
	key
	sum
	address
	writer
}

func New() *All {
	k := key{&dsa.PrivateKey{X: big.NewInt(5)}, crypto.SHA256}
	a := address{&url.URL{Scheme: "https", Host: "go.dev"}, net.IPv4(1, 2, 3, 4)}

	return &All{k, sum{sha3.NewSHAKE128()}, a, writer{gzip.NewWriter(io.Discard), &compress{9}, &box{2}}}
}

func (a *All) Describe() (int64, int, string, string, int, int) {
	return a.X.Int64(), a.BlockSize(), a.Hostname(), a.ip.String(), a.level, a.size
}
