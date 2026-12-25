package main

import (
	"fmt"

	"github.com/docker/docker/pkg/archive"
)

func main() {
	fmt.Println(archive.Uncompressed, archive.Gzip, archive.IsArchivePath("/nowhere"), archive.DetectCompression([]byte{0x1f, 0x8b, 8}))
}
