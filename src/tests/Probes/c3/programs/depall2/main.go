package main

import (
	"bufio"
	"bytes"
	"cmp"
	"container/list"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"iter"
	"math/rand"
	"net/netip"
	"os"
	"sort"
	"sync/atomic"
	"text/template"
	"time"
	"unicode/utf16"
)

func main() {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, int32(1))
	j, _ := json.Marshal(1)
	var it iter.Seq[int]
	var n atomic.Int32
	_ = gob.NewEncoder(&b)
	_ = rand.Int()
	_ = bufio.NewWriter(os.Stdout)
	_ = template.New("x")
	_ = time.Now()
	sort.Ints(nil)
	fmt.Println(string(j), it == nil, cmp.Compare(1, 2), list.New().Len(), md5.Size, sha256.Size, hex.EncodeToString(nil), fnv.New32().Size(), netip.Addr{}, n.Load(), utf16.IsSurrogate(1))
}
