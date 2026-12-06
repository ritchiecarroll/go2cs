// PointerEmbedQualified guards a POINTER embed of a type from a sub-package import (`*fs.PathError`, from
// `io/fs`) where the import's leading segment is captured. Its type name renders `ж<io.fs_package.PathError>`,
// and the converter's capture guards read only the leading segment, which for a pointer is `ж<io`:
//   - io/fsx sits in namespace `go.PointerEmbedQualified.io`, so `io.` binds to that enclosing namespace (CS0234;
//     x/crypto/sha3's `*sha3.SHAKE` inside `go.golang.org.x.crypto`).
//   - wrap imports io as well as io/fs, so `io.` binds to `using io = io_package;` (CS0426; x/crypto/ssh's
//     `*dsa.PrivateKey` under `using crypto = crypto_package;`).
//
// The value embed beside each was always rooted (`go.io.fs_package`); the pointer embed is now rooted the same way.
package main

import (
	"fmt"
	"io"

	"PointerEmbedQualified/io/fsx"
	"PointerEmbedQualified/wrap"
)

func main() {
	a := fsx.New("read")
	b := wrap.New("write")
	fmt.Println(a.Op, a.Path, a.N)
	fmt.Println(b.Op, b.Path, b.Err == io.EOF, b.N)
	fmt.Println(a.Error())
	fmt.Println(b.Error())
}
