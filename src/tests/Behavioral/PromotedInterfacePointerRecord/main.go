package main

import (
	"archive/tar"
	"fmt"
	"time"

	"PromotedInterfacePointerRecord/infoalias"
)

// moby/go-archive's tarheader: a struct embedding an interface, overriding one of its methods, asserted
// through a POINTER as a wider interface that embeds the first. The embedded interface is reached through a
// type ALIAS (infoalias.FileInfo = fs.FileInfo), as moby's os.FileInfo is: the alias is what sends go2cs-gen
// down the explicitly named path, while the alias stays out of `os`, whose import alias differs by platform.
var _ tar.FileInfoNames = (*nosysFileInfo)(nil)

type nosysFileInfo struct {
	infoalias.FileInfo
}

func (fi nosysFileInfo) Uname() (string, error) { return "", nil }

func (fi nosysFileInfo) Gname() (string, error) { return "", nil }

func (fi nosysFileInfo) Sys() any { return nil }

type fakeInfo struct{}

func (fakeInfo) Name() string             { return "f.txt" }
func (fakeInfo) Size() int64              { return 3 }
func (fakeInfo) Mode() infoalias.FileMode { return 0o644 }
func (fakeInfo) ModTime() time.Time       { return time.Unix(0, 0).UTC() }
func (fakeInfo) IsDir() bool              { return false }
func (fakeInfo) Sys() any                 { return "fake sys" }

func main() {
	var fi infoalias.FileInfo = nosysFileInfo{fakeInfo{}}
	fmt.Println(fi.Name(), fi.Size(), fi.Mode(), fi.IsDir(), fi.Sys() == nil)

	h, err := tar.FileInfoHeader(fi, "")
	fmt.Println(h.Name, h.Size, h.Uname == "", err)
}
