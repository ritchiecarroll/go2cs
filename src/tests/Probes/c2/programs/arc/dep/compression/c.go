package compression

type Compression int

const (
	None  Compression = 0
	Bzip2 Compression = 1
)

func Detect(b []byte) Compression { return Compression(len(b)) }
