# The issues of 1.26.12.1: draft number, issue number, title

Opened by C2 on 2026-12-26 from [the drafts](DRAFT-issues-1-26-12-1.md), 125 of them. **The issue number is the draft number plus 43**, for all.

| Draft | Issue | Title |
|--:|--:|:--|
| 1 | [#44](https://github.com/ritchiecarroll/go2cs/issues/44) | make(S, n, -1) in a generic function does not panic |
| 2 | [#45](https://github.com/ritchiecarroll/go2cs/issues/45) | `a, a[0] = d, 10` loses the 10: a whole array or struct assigned with one of its own elements or fields |
| 3 | [#46](https://github.com/ritchiecarroll/go2cs/issues/46) | %T prints the named func type for a := local of a self-referential func type |
| 4 | [#47](https://github.com/ritchiecarroll/go2cs/issues/47) | uint32(f) of a negative float64 is 0, and a too large float, infinity or NaN converts to another integer than on amd64 |
| 5 | [#48](https://github.com/ritchiecarroll/go2cs/issues/48) | Two unnamed structs that embed local type aliases of one name are the same type |
| 6 | [#49](https://github.com/ritchiecarroll/go2cs/issues/49) | %T of a generic type over a function-local type leaves out Go's ·1 |
| 7 | [#50](https://github.com/ritchiecarroll/go2cs/issues/50) | Types declared in a generic function are one type for every instantiation (pointer types, and types with their own type parameters) |
| 8 | [#51](https://github.com/ritchiecarroll/go2cs/issues/51) | complex128 `xs[next()] /= b` in generic code gives NaN where Go gives Inf for a zero divisor |
| 9 | [#52](https://github.com/ritchiecarroll/go2cs/issues/52) | A float32 constant written with a shift rounds differently from Go |
| 10 | [#53](https://github.com/ritchiecarroll/go2cs/issues/53) | Method values of one method have different func pointers (reflect.ValueOf(t.M).Pointer()) |
| 11 | [#54](https://github.com/ritchiecarroll/go2cs/issues/54) | runtime.Caller reports the real file name after a //line comment (goyacc and other generated code) |
| 12 | [#55](https://github.com/ritchiecarroll/go2cs/issues/55) | Taking the address of a promoted field through a nil embedded pointer panics late |
| 13 | [#56](https://github.com/ritchiecarroll/go2cs/issues/56) | A blank array field prints as [] in a var declaration |
| 14 | [#57](https://github.com/ritchiecarroll/go2cs/issues/57) | A converted program started with & in a shell script ignores kill -QUIT |
| 15 | [#58](https://github.com/ritchiecarroll/go2cs/issues/58) | []interface{ mover } and []interface{ M(any) } are two types: an unnamed interface that embeds another |
| 16 | [#59](https://github.com/ritchiecarroll/go2cs/issues/59) | The stack trace of a panic that ends the program stops at the first function with a defer |
| 17 | [#60](https://github.com/ritchiecarroll/go2cs/issues/60) | A pointer to a struct that embeds type alias = over calls the embedded interface's method, not over's own |
| 18 | [#61](https://github.com/ritchiecarroll/go2cs/issues/61) | %T of an anonymous struct leaves out the name of a field that is named as its type |
| 19 | [#62](https://github.com/ritchiecarroll/go2cs/issues/62) | f[i], i = fn() stores a returned func in the element the new index names |
| 20 | [#63](https://github.com/ritchiecarroll/go2cs/issues/63) | x, err = f() with an any x loses the type of a nil pointer: x == nil is true |
| 21 | [#64](https://github.com/ritchiecarroll/go2cs/issues/64) | A portable build run on another platform keeps the build platform's constants (os.O_CREATE is 512 on Linux) |
| 22 | [#65](https://github.com/ritchiecarroll/go2cs/issues/65) | fmt.Println and %+v of a sync.Mutex, sync.Once, sync.WaitGroup, sync.Pool or sync.Map show other fields than Go |
| 23 | [#66](https://github.com/ritchiecarroll/go2cs/issues/66) | A copy of a used sync.WaitGroup shares its count |
| 24 | [#67](https://github.com/ritchiecarroll/go2cs/issues/67) | Writes through unsafe slice, string and interface headers are lost (reflect.SliceHeader, eface) |
| 25 | [#68](https://github.com/ritchiecarroll/go2cs/issues/68) | Writes through (*unsafe.Pointer)(unsafe.Pointer(&p)) are lost or panic |
| 26 | [#69](https://github.com/ritchiecarroll/go2cs/issues/69) | The address of another package's pointer or interface variable is a copy (&otherpkg.ErrX) |
| 27 | [#70](https://github.com/ritchiecarroll/go2cs/issues/70) | A uintptr of a Go variable: the pointer made from it is not equal to the original, and it is wrong after a garbage collection |
| 28 | [#71](https://github.com/ritchiecarroll/go2cs/issues/71) | Pointers to an array and to its first element are unequal as unsafe.Pointer |
| 29 | [#72](https://github.com/ritchiecarroll/go2cs/issues/72) | Field addresses minus the struct's address are not the field offsets in a struct that holds a pointer |
| 30 | [#73](https://github.com/ritchiecarroll/go2cs/issues/73) | reflect loses the direction of a channel inside a slice, map or array type (<-chan int reads as chan int) |
| 31 | [#74](https://github.com/ritchiecarroll/go2cs/issues/74) | A slice of an array keeps the old values after a generic function stores into the array (slices.SortFunc, slices.Reverse) |
| 32 | [#75](https://github.com/ritchiecarroll/go2cs/issues/75) | Statement evaluation order: a variable read beside a call that changes it has its old value |
| 33 | [#76](https://github.com/ritchiecarroll/go2cs/issues/76) | Variables have other values than in Go after an assignment that panicked and was recovered |
| 34 | [#77](https://github.com/ritchiecarroll/go2cs/issues/77) | recover() stops a panic it should not, or returns nil when it should stop it |
| 35 | [#78](https://github.com/ritchiecarroll/go2cs/issues/78) | runtime.Caller names the enclosing function inside a range-over-func loop with a defer |
| 36 | [#79](https://github.com/ritchiecarroll/go2cs/issues/79) | Anonymous structs of two packages are two types to reflect and type assertions |
| 37 | [#80](https://github.com/ritchiecarroll/go2cs/issues/80) | A generic function that takes a []*T as []N does not see writes to the slice during the call |
| 38 | [#81](https://github.com/ritchiecarroll/go2cs/issues/81) | reflect2.TypeByName returns nil for every type |
| 39 | [#82](https://github.com/ritchiecarroll/go2cs/issues/82) | reflect.Value.UnsafeAddr is not equal to uintptr(unsafe.Pointer(&x)) |
| 40 | [#83](https://github.com/ritchiecarroll/go2cs/issues/83) | A type assertion misses a method that another package's struct also has from an embedded interface |
| 41 | [#84](https://github.com/ritchiecarroll/go2cs/issues/84) | a.(*struct{ X int }) and a.([]struct{ X int }) are false for a value that another package made |
| 42 | [#85](https://github.com/ritchiecarroll/go2cs/issues/85) | list(&x).([]*T) is false: a slice, map or pointer that a generic function builds of a pointer type argument |
| 43 | [#86](https://github.com/ritchiecarroll/go2cs/issues/86) | A nil pointer dereference whose value is not used does not panic: _ = *p as an early nil check |
| 44 | [#87](https://github.com/ritchiecarroll/go2cs/issues/87) | An assertion misses a method that comes through another package's unexported embedded interface |
| 45 | [#88](https://github.com/ritchiecarroll/go2cs/issues/88) | A struct that embeds a pointer to an alias calls a deeper embed's method through an interface |
| 46 | [#89](https://github.com/ritchiecarroll/go2cs/issues/89) | Two embeds with the same method implement the interface when one is another package's func type |
| 47 | [#90](https://github.com/ritchiecarroll/go2cs/issues/90) | reflect.TypeOf(v) == reflect.TypeFor[T]() is false where one side does not know an array's length |
| 48 | [#91](https://github.com/ritchiecarroll/go2cs/issues/91) | case E: takes every type with the constraint's methods when E is given through a func's result |
| 49 | [#92](https://github.com/ritchiecarroll/go2cs/issues/92) | goleak.VerifyNone panics with "Failed to parse stack trace" |
| 50 | [#93](https://github.com/ritchiecarroll/go2cs/issues/93) | time.LoadLocation: "unknown time zone Europe/Berlin" on Windows |
| 51 | [#94](https://github.com/ritchiecarroll/go2cs/issues/94) | recvmsg / sendmsg through x/sys/unix panic: "cannot be copied to native memory independently" |
| 52 | [#95](https://github.com/ritchiecarroll/go2cs/issues/95) | (*abi.MapType)(unsafe.Pointer(&t.Size_)) panics with "invalid prefix downcast" |
| 53 | [#96](https://github.com/ritchiecarroll/go2cs/issues/96) | A nil unsafe.Pointer variable panics in a closure when its address is taken |
| 54 | [#97](https://github.com/ritchiecarroll/go2cs/issues/97) | NotImplementedException: getg from github.com/petermattis/goid (lazygit, go-deadlock) |
| 55 | [#98](https://github.com/ritchiecarroll/go2cs/issues/98) | reflect.Set: value of type int is not assignable to type main.Any, for type Any interface{} |
| 56 | [#99](https://github.com/ritchiecarroll/go2cs/issues/99) | etcd's server stops at its start: unsafe.Slice: length 10737418240 exceeds the maximum slice length |
| 57 | [#100](https://github.com/ritchiecarroll/go2cs/issues/100) | x/sys/unix Getsockname, Accept and Recvfrom panic on Linux: "field RawSockaddr.Data is a Go array held inline" |
| 58 | [#101](https://github.com/ritchiecarroll/go2cs/issues/101) | Pointer arithmetic from an array to the next field, or over a matrix, panics (unsafe.Add, unsafe.Slice) |
| 59 | [#102](https://github.com/ritchiecarroll/go2cs/issues/102) | An array pointer over bytes or C memory cannot be read: "has no array<T> to dereference" |
| 60 | [#103](https://github.com/ritchiecarroll/go2cs/issues/103) | A []*A read as []*B, or a map as another map type, through unsafe.Pointer panics |
| 61 | [#104](https://github.com/ritchiecarroll/go2cs/issues/104) | [N]T as a type argument loses its length: panics "has no length in C#" and "the length of [?]int is not known" |
| 62 | [#105](https://github.com/ritchiecarroll/go2cs/issues/105) | A package variable whose initializer starts a goroutine and waits for it hangs |
| 63 | [#106](https://github.com/ritchiecarroll/go2cs/issues/106) | A few arm64 standard-library members throw when called |
| 64 | [#107](https://github.com/ritchiecarroll/go2cs/issues/107) | Windows: var p *T filled by a system call cannot be read (AccessViolationException; wincred, go-keyring) |
| 65 | [#108](https://github.com/ritchiecarroll/go2cs/issues/108) | posix_spawn seam: SysProcAttr.Setctty is not supported (creack/pty, etcd's expect), and Credential, Chroot, Pdeathsig |
| 66 | [#109](https://github.com/ritchiecarroll/go2cs/issues/109) | Windows: fsnotify v1.9 or older panics at its first event (slice header not committed) |
| 67 | [#110](https://github.com/ritchiecarroll/go2cs/issues/110) | errors.As panics on a variable that starts as a copy of a type parameter's value |
| 68 | [#111](https://github.com/ritchiecarroll/go2cs/issues/111) | CS1501 "No overload for method": a struct that embeds two pointers and another package's type |
| 69 | [#112](https://github.com/ritchiecarroll/go2cs/issues/112) | CS0111: an interface with unexported methods of one name from two packages |
| 70 | [#113](https://github.com/ritchiecarroll/go2cs/issues/113) | A package in a folder named ..._test is left out of a -recurse conversion (CS0234 for whoever imports it) |
| 71 | [#114](https://github.com/ritchiecarroll/go2cs/issues/114) | CS0029 / CS1503: append(s, "x") in a generic function, where S is ~[]any |
| 72 | [#115](https://github.com/ritchiecarroll/go2cs/issues/115) | CS0030 / CS0029: map and channel values with type parameters ([M ~map[K]V], [C ~chan E]) |
| 73 | [#116](https://github.com/ritchiecarroll/go2cs/issues/116) | GO2CS2023: a defined type over another package's func or struct alias is refused |
| 74 | [#117](https://github.com/ritchiecarroll/go2cs/issues/117) | Two generic functions constrained by interfaces of one name from two packages do not build |
| 75 | [#118](https://github.com/ritchiecarroll/go2cs/issues/118) | CS0246 with -tests: a _test package that converts one of the package's structs to its own |
| 76 | [#119](https://github.com/ritchiecarroll/go2cs/issues/119) | CS1929 / CS1950: a composite literal A{1, 2} of a type parameter [A ~[2]T] |
| 77 | [#120](https://github.com/ritchiecarroll/go2cs/issues/120) | CS1929 on Assign: storing an array into another package's struct (unix.IPMreqn) |
| 78 | [#121](https://github.com/ritchiecarroll/go2cs/issues/121) | CS8761: p == nil on a type parameter of mixed kinds ([T ~*int \| ~[]int]) |
| 79 | [#122](https://github.com/ritchiecarroll/go2cs/issues/122) | GO2CS2018: a constant compared with a complex type parameter that also lists a string |
| 80 | [#123](https://github.com/ritchiecarroll/go2cs/issues/123) | CS0104 / CS0539: a type named like a .NET or go2cs one (List, Stack, error, string) |
| 81 | [#124](https://github.com/ritchiecarroll/go2cs/issues/124) | CS1503 / CS0030: all("x", "") for a variadic parameter of your own string type (v ...Name) |
| 82 | [#125](https://github.com/ritchiecarroll/go2cs/issues/125) | CS0102: a generic struct that promotes a field named like its type parameter (T) |
| 83 | [#126](https://github.com/ritchiecarroll/go2cs/issues/126) | CS1061 / CS1929: a method value l.Set of a type declared inside a function |
| 84 | [#127](https://github.com/ritchiecarroll/go2cs/issues/127) | CS0411: a method value (*p).Set inside a pointer-receiver method |
| 85 | [#128](https://github.com/ritchiecarroll/go2cs/issues/128) | CS1503: s[i] with a uint64 or int64 index, and s in a literal, where s is a type parameter S ~[]E |
| 86 | [#129](https://github.com/ritchiecarroll/go2cs/issues/129) | CS1061 stmtNode: a struct that embeds *ast.LabeledStmt (built with 1.26.11.1) |
| 87 | [#130](https://github.com/ritchiecarroll/go2cs/issues/130) | CS0234 'arrays' does not exist in the namespace 'go.go': inline arrays beside go.uber.org or go.opentelemetry.io |
| 88 | [#131](https://github.com/ritchiecarroll/go2cs/issues/131) | CS0311: show(&APIError{}) for func show[T error](e T) |
| 89 | [#132](https://github.com/ritchiecarroll/go2cs/issues/132) | CS1041 / CS1002: a promoted method or field of a struct from a package named params, event, base or lock (go-ethereum) |
| 90 | [#133](https://github.com/ritchiecarroll/go2cs/issues/133) | Unresolved dynamic type: two local unnamed structs that hold equal unnamed structs (gh) |
| 91 | [#134](https://github.com/ritchiecarroll/go2cs/issues/134) | CS0103 for &r[1].mid.n: a field behind an embedded pointer, in an element of a local array |
| 92 | [#135](https://github.com/ritchiecarroll/go2cs/issues/135) | CS0030 or CS1503 in package_info.cs: two packages of one name, one of them under another name or by a dot import |
| 93 | [#136](https://github.com/ritchiecarroll/go2cs/issues/136) | CS1739 'Δnil': a field named nil in a literal without its type, in another package's generic slice or map |
| 94 | [#137](https://github.com/ritchiecarroll/go2cs/issues/137) | NU1101 go.runtime.cgo: a program that imports runtime/cgo without C code (cgo.NewHandle) |
| 95 | [#138](https://github.com/ritchiecarroll/go2cs/issues/138) | GO2CS0010: go with a pointer method of another package's struct that is a field or an embed |
| 96 | [#139](https://github.com/ritchiecarroll/go2cs/issues/139) | CS0411 / CS1929 / CS1061: o.Get() on another package's struct that embeds a generic struct (type Outer struct{ Gen[string] }) |
| 97 | [#140](https://github.com/ritchiecarroll/go2cs/issues/140) | NETSDK1004 or MSB4018 on Linux and macOS: a C# project that references a local go2cs conversion |
| 98 | [#141](https://github.com/ritchiecarroll/go2cs/issues/141) | GO2CS2025: a constraint with a func type beside a method or another type is refused |
| 99 | [#142](https://github.com/ritchiecarroll/go2cs/issues/142) | GO2CS2013: pointer-method constraints ([T any, PT interface{ *T; M() }]) are refused in a few uses (antlr4-go, atlas) |
| 100 | [#143](https://github.com/ritchiecarroll/go2cs/issues/143) | CS0315 / CS0311 / CS0535: time.Duration and other packages' value types as type arguments under a method constraint |
| 101 | [#144](https://github.com/ritchiecarroll/go2cs/issues/144) | CS0695 / CS0246: a generic struct under a generic constraint whose methods do not use its type parameter |
| 102 | [#145](https://github.com/ritchiecarroll/go2cs/issues/145) | CS1003 / CS0030: T{X: 5}, and conversions of a type parameter over a struct to an unnamed struct or one with an array |
| 103 | [#146](https://github.com/ritchiecarroll/go2cs/issues/146) | Anonymous structs and local types in generic functions do not build (CS0246, CS0234, CS0029) |
| 104 | [#147](https://github.com/ritchiecarroll/go2cs/issues/147) | CS0246 / CS0266: returning a value as a generic interface from a generic function |
| 105 | [#148](https://github.com/ritchiecarroll/go2cs/issues/148) | Methods promoted through another package's unexported embed do not build or are refused (GO2CS2016, GO2CS2026, GO2CS0003, CS1061) |
| 106 | [#149](https://github.com/ritchiecarroll/go2cs/issues/149) | GO2CS2021: a struct that reaches itself through a generic type is refused |
| 107 | [#150](https://github.com/ritchiecarroll/go2cs/issues/150) | GO2CS2022: a generic named pointer type (type G[T any] *T) is refused |
| 108 | [#151](https://github.com/ritchiecarroll/go2cs/issues/151) | GO2CS2024: a generic type defined over a named interface is refused, and reflect names the interface |
| 109 | [#152](https://github.com/ritchiecarroll/go2cs/issues/152) | CS0121 / CS0019 / CS0314: constraints that mix a method with cmp.Ordered, *T or comparable |
| 110 | [#153](https://github.com/ritchiecarroll/go2cs/issues/153) | CS1503 / CS0030: [4]byte(t) and T(a) for a type parameter T ~[4]byte |
| 111 | [#154](https://github.com/ritchiecarroll/go2cs/issues/154) | CS0527: a constraint that is an array type with no tilde, interface{ [4]byte } |
| 112 | [#155](https://github.com/ritchiecarroll/go2cs/issues/155) | Modules that do not convert or build yet: the MCP go-sdk, goccy/go-json, golang-set v2, bun |
| 113 | [#156](https://github.com/ritchiecarroll/go2cs/issues/156) | Three shapes of sigs.k8s.io/controller-runtime do not build (CS0103, CS1929, CS0234) |
| 114 | [#157](https://github.com/ritchiecarroll/go2cs/issues/157) | CS1503 'method group': Wrap(Create) for func Wrap[B Backend](f func(n string) B), with a pointer (restic) |
| 115 | [#158](https://github.com/ritchiecarroll/go2cs/issues/158) | CS0029 or CS1056 '«': another package's interface method that writes an unnamed struct out |
| 116 | [#159](https://github.com/ritchiecarroll/go2cs/issues/159) | Native AOT: a type assertion panics "cannot close method Lock of main.cache[string,int]" |
| 117 | [#160](https://github.com/ritchiecarroll/go2cs/issues/160) | Native AOT: x.(lib.Sealed) panics for a pointer to a generic struct (an interface with an unexported method) |
| 118 | [#161](https://github.com/ritchiecarroll/go2cs/issues/161) | Native AOT on Windows: "compileCallback: no native code for callback type" at the start (syscall.NewCallback in an init, modernc.org/sqlite) |
| 119 | [#162](https://github.com/ritchiecarroll/go2cs/issues/162) | Native AOT: json.Unmarshal in a generic function, reflect.New and json-iterator panic for a map[string][]T of your own type |
| 120 | [#163](https://github.com/ritchiecarroll/go2cs/issues/163) | Native AOT: reflect.New, MakeSlice, MakeChan, MakeMap and MakeFunc panic for types built at run time |
| 121 | [#164](https://github.com/ritchiecarroll/go2cs/issues/164) | Native AOT publish is slow and the executable is large |
| 122 | [#165](https://github.com/ritchiecarroll/go2cs/issues/165) | Thousands of goroutines end the program: "Failed to create RW mapping for RX memory", or OutOfMemoryException on macOS |
| 123 | [#166](https://github.com/ritchiecarroll/go2cs/issues/166) | A map with interface keys gets very slow with many NaN keys |
| 124 | [#167](https://github.com/ritchiecarroll/go2cs/issues/167) | uintptr(unsafe.Pointer(&b[0])) in a hot loop gets slower with each pass (gorilla/websocket masking) |
| 125 | [#168](https://github.com/ritchiecarroll/go2cs/issues/168) | The first TLS handshake in a process is slow |
