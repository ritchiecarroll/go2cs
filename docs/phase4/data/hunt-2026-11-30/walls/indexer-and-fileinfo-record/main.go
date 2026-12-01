package main

import (
	"archive/tar"
	"encoding/binary"
	"fmt"
	"os"
	"time"
)

type Indexer interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

func Load8[I Indexer](b []byte, i I) byte { return b[i] }

func Load16[I Indexer](b []byte, i I) uint16 { return binary.LittleEndian.Uint16(b[i:]) }

var _ tar.FileInfoNames = (*nosysFileInfo)(nil)

type nosysFileInfo struct {
	os.FileInfo
}

func (fi nosysFileInfo) Uname() (string, error) { return "", nil }

func (fi nosysFileInfo) Gname() (string, error) { return "", nil }

func (fi nosysFileInfo) Sys() interface{} { return nil }

type fakeInfo struct{}

func (fakeInfo) Name() string       { return "f.txt" }
func (fakeInfo) Size() int64        { return 3 }
func (fakeInfo) Mode() os.FileMode  { return 0o644 }
func (fakeInfo) ModTime() time.Time { return time.Unix(0, 0).UTC() }
func (fakeInfo) IsDir() bool        { return false }
func (fakeInfo) Sys() any           { return nil }

func main() {
	b := []byte{1, 2, 3, 4}
	fmt.Println(Load8(b, uint8(2)), Load8(b, 1), Load16(b, int64(1)))
	h, err := tar.FileInfoHeader(nosysFileInfo{fakeInfo{}}, "")
	fmt.Println(h.Name, h.Size, h.Uname, err)
}
