// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package buffer provides a pool-allocated byte buffer.
namespace go.log.slog.@internal;

using sync = sync_package;

partial class buffer_package {

// Buffer is a byte buffer.
//
// This implementation is adapted from the unexported type buffer
// in go/src/fmt/print.go.
partial struct Buffer /*[]byte*/;

// Having an initial size gives a dramatic speedup.
[GoLazy] partial class lazyᴛbufPool { internal static readonly ж<sync.Pool> ᏑbufPool = new StaticBox<sync.Pool>(new sync.Pool(
    New: [GoFunc("init.func1")] () => {
        ref var b = ref heap<slice<byte>>(new slice<byte>(0, 1024), out var Ꮡb);
        return Ꮡb.Reinterpret<slice<byte>, Buffer>();
    }
)); }
internal static ref sync.Pool bufPool => ref ((StaticBox<sync.Pool>)ᏑbufPool).ValueSlot;

public static ж<Buffer> New() {
    return ᏑbufPool.Get()._<ж<Buffer>>();
}

internal static void Free⁔(/*this*/ ж<Buffer> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    // To reduce peak allocation, return only smaller buffers to the pool.
    const nint maxBufferSize = /* 16 << 10 */ 16384;
    if (cap(b) <= maxBufferSize) {
        b = (b)[..0];
        ᏑbufPool.Put(Ꮡb.OrTypedNil());
    }
}

internal static void Reset⁔(/*this*/ ref Buffer b) {
    b.SetLen(0);
}

internal static (nint, error) Write⁔(/*this*/ ref Buffer b, slice<byte> p) {
    b = appendꓸꓸꓸ(b, p);
    return (len(p), default);
}

internal static (nint, error) WriteString⁔(/*this*/ ref Buffer b, @string s) {
    b = append(b, s.ꓸꓸꓸ);
    return (len(s), default);
}

internal static error WriteByte⁔(/*this*/ ref Buffer b, byte c) {
    b = append(b, c);
    return default;
}

internal static @string String⁔(/*this*/ ref Buffer b) {
    return (@string)(slice<byte>)b;
}

internal static nint Len⁔(/*this*/ ref Buffer b) {
    return len(b);
}

internal static void SetLen⁔(/*this*/ ref Buffer b, nint n) {
    b = (b).slice(0, n);
}

} // end buffer_package
