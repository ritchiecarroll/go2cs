package main

import (
	"fmt"

	"example/arc/pkg/archive"
)

func main() {
	o := archive.TarOptions{Compression: archive.Bzip2, WhiteoutFormat: archive.OverlayWhiteoutFormat}
	var c archive.Compression = archive.Uncompressed
	fmt.Println(o, c, archive.Detect([]byte{1}) == archive.Bzip2, archive.Is(3), archive.ImpliedDirectoryMode)
	switch o.WhiteoutFormat {
	case archive.AUFSWhiteoutFormat:
		fmt.Println("aufs")
	case archive.OverlayWhiteoutFormat:
		fmt.Println("overlay")
	}
}
