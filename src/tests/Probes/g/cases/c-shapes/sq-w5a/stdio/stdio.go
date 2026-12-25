package stdio

// modernc.org/libc/stdio's shape: FILE is an alias of another type of the same package.
type X_iobuf struct {
	F_ptr  uintptr
	F_cnt  int32
	F_flag int32
}

type FILE = X_iobuf
