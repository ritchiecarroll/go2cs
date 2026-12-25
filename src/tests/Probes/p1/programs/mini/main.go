package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/hashicorp/go-hclog"
	"github.com/rs/zerolog"
	bolt "go.etcd.io/bbolt"
)

type color int

func (c color) String() string { return [...]string{"red", "green"}[c] }

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func boltPart() {
	dir, err := os.MkdirTemp("", "mini")
	must(err)
	defer os.RemoveAll(dir)
	db, err := bolt.Open(filepath.Join(dir, "a.db"), 0o600, &bolt.Options{Timeout: time.Second})
	must(err)
	must(db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte("b"))
		if err != nil {
			return err
		}
		for i := range 3000 {
			if err := b.Put(fmt.Appendf(nil, "k%05d", i), bytes.Repeat([]byte{byte(i)}, i%50)); err != nil {
				return err
			}
		}
		n, err := b.CreateBucket([]byte("nested"))
		if err != nil {
			return err
		}
		return n.Put([]byte("x"), []byte("y"))
	}))
	must(db.Update(func(tx *bolt.Tx) error {
		c := tx.Bucket([]byte("b")).Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			if len(v) == 7 {
				if err := c.Delete(); err != nil {
					return err
				}
			}
		}
		return nil
	}))
	fmt.Println(db.Update(func(tx *bolt.Tx) error { _ = tx.Bucket([]byte("b")).Put([]byte("no"), nil); return errors.New("rolled back") }))
	must(db.Close())
	db, err = bolt.Open(filepath.Join(dir, "a.db"), 0o600, nil)
	must(err)
	must(db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("b"))
		n, size := 0, 0
		must(b.ForEach(func(k, v []byte) error { n++; size += len(v); return nil }))
		k, v := b.Cursor().Seek([]byte("k00100"))
		fmt.Println(n, size, string(k), len(v), b.Get([]byte("no")) == nil, string(b.Bucket([]byte("nested")).Get([]byte("x"))))
		st := b.Stats()
		fmt.Println(st.KeyN, st.Depth, st.LeafPageN)
		for err := range tx.Check() {
			fmt.Println("check:", err)
		}
		return nil
	}))
	must(db.Close())
}

func logs() {
	var w bytes.Buffer
	z := zerolog.New(&w).With().Str("app", "mini").Logger()
	var nilErr error
	z.Error().Err(errors.New("bad")).Int("n", 3).Dur("d", 1500*time.Millisecond).Msg("failed")
	z.Info().Err(nilErr).Stringer("c", color(1)).Strs("s", []string{"a", "b"}).Interface("m", map[string]int{"z": 1, "a": 2}).Send()
	z.Warn().Dict("d", zerolog.Dict().Bool("t", true).Float64("f", .5)).Bytes("b", []byte("q\n")).Msgf("%d%%", 5)
	fmt.Print(w.String())
	w.Reset()
	h := hclog.New(&hclog.LoggerOptions{Name: "mini", Level: hclog.Debug, Output: &w, DisableTime: true})
	h.Info("hello", "a", 1, "e", errors.New("x y"), "c", color(0), "s", []string{"p", "q r"})
	h.Named("sub").With("k", "v").Debug("deep", "fmt", hclog.Fmt("%03d", 7), "hex", hclog.Hex(255), "multi", "a\nb")
	h.Trace("hidden")
	fmt.Print(w.String())
	w.Reset()
	j := hclog.New(&hclog.LoggerOptions{Name: "js", JSONFormat: true, Output: &w, DisableTime: true})
	j.Error("oops", "err", errors.New("e"), "n", 1.5)
	fmt.Print(w.String())
}

func main() {
	boltPart()
	logs()
	n := 0
	r, err := backoff.Retry(nil2ctx(), func() (string, error) {
		if n++; n < 4 {
			return "", fmt.Errorf("try %d", n)
		}
		return "done", nil
	}, backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)), backoff.WithNotify(func(e error, d time.Duration) { fmt.Println("notify", e, d) }))
	fmt.Println(r, err, n)
	_, err = backoff.Retry(nil2ctx(), func() (int, error) { return 0, backoff.Permanent(errors.New("stop")) })
	fmt.Println(err)
	fmt.Println(testing.Testing())
}
