package dep

// modernc.org/libc/sys/types' shape: the same anonymous struct, lifted in THIS package first.
type TagLC_ID = struct {
	FwLanguage uint16
	FwCountry  uint16
}

func Make() TagLC_ID { return TagLC_ID{FwLanguage: 1} }
