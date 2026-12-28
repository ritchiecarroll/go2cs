// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using abi = @internal.abi_package;
using byteorder = @internal.byteorder_package;
using cpu = @internal.cpu_package;
using goarch = @internal.goarch_package;
using sys = @internal.runtime.sys_package;
using @unsafe = unsafe_package;
using @internal;
using @internal.runtime;

partial class runtime_package {

// We use 32-bit hash on Wasm, see hash32.go.
internal static UntypedInt hashSize => /* (1-goarch.IsWasm)*goarch.PtrSize + goarch.IsWasm*4 */ 8;
internal static uintptr c0 => /* uintptr((8-hashSize)/4*2860486313 + (hashSize-4)/4*33054211828000289) */ unchecked((uintptr)33054211828000289);
internal static uintptr c1 => /* uintptr((8-hashSize)/4*3267000013 + (hashSize-4)/4*23344194077549503) */ unchecked((uintptr)23344194077549503);

internal static uintptr trimHash(uintptr h) {
    if (goarch.IsWasm != 0) {
        // On Wasm, we use 32-bit hash, despite that uintptr is 64-bit.
        // memhash* always returns a uintptr with high 32-bit being 0
        // (see hash32.go). We trim the hash in other places where we
        // compute the hash manually, e.g. in interhash.
        return (uintptr)(uint32)h;
    }
    return h;
}

internal static uintptr memhash0(@unsafe.Pointer p, uintptr h) {
    return h;
}

internal static uintptr memhash8(@unsafe.Pointer p, uintptr h) {
    return memhash(p, h, 1);
}

internal static uintptr memhash16(@unsafe.Pointer p, uintptr h) {
    return memhash(p, h, 2);
}

internal static uintptr memhash128(@unsafe.Pointer p, uintptr h) {
    return memhash(p, h, 16);
}

//go:nosplit
internal static uintptr memhash_varlen(@unsafe.Pointer p, uintptr h) {
    var ptr = sys.GetClosurePtr();
    var size = ~@unsafe.Pointer.To<uintptr>((@unsafe.Pointer)(ptr + /* unsafe.Sizeof(h) */ (uintptr)8));
    return memhash(p, h, size);
}

// runtime variable to check if the processor we're running on
// actually supports the instructions used by the AES-based
// hash implementation.
internal static readonly ж<bool> ᏑuseAeshash = new StaticBox<bool>(default(bool));
internal static ref bool useAeshash => ref ((StaticBox<bool>)ᏑuseAeshash).ValueSlot;

// in asm_*.s

// memhash should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/aacfactory/fns
//   - github.com/dgraph-io/ristretto
//   - github.com/minio/simdjson-go
//   - github.com/nbd-wtf/go-nostr
//   - github.com/outcaste-io/ristretto
//   - github.com/puzpuzpuz/xsync/v2
//   - github.com/puzpuzpuz/xsync/v3
//   - github.com/authzed/spicedb
//   - github.com/pingcap/badger
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname memhash
internal static partial uintptr memhash(@unsafe.Pointer p, uintptr h, uintptr s);

internal static partial uintptr memhash32(@unsafe.Pointer p, uintptr h);

internal static partial uintptr memhash64(@unsafe.Pointer p, uintptr h);

// strhash should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/aristanetworks/goarista
//   - github.com/bytedance/sonic
//   - github.com/bytedance/go-tagexpr/v2
//   - github.com/cloudwego/dynamicgo
//   - github.com/v2fly/v2ray-core/v5
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname strhash
internal static partial uintptr strhash(@unsafe.Pointer p, uintptr h);

internal static uintptr strhashFallback(@unsafe.Pointer a, uintptr h) {
    var x = @unsafe.Pointer.To<stringStruct>(a);
    return memhashFallback(x.str, h, (uintptr)x.len);
}

// NOTE: Because NaN != NaN, a map can contain any
// number of (mostly useless) entries keyed with NaNs.
// To avoid long hash chains, we assign a random number
// as the hash value for a NaN.
internal static uintptr f32hash(@unsafe.Pointer p, uintptr h) {
    var f = ~@unsafe.Pointer.To<float32>(p);
    switch (ᐧ) {
    case {} when f is 0F: {
        return trimHash(c1 * ((uintptr)(c0 ^ h))); // +0, -0
    }
    case {} when f != f: {
        return trimHash(c1 * ((uintptr)((uintptr)(c0 ^ h) ^ (uintptr)rand()))); // any kind of NaN
    }
    default: {
        return memhash(p, h, 4);
    }}
}

internal static uintptr f64hash(@unsafe.Pointer p, uintptr h) {
    var f = ~@unsafe.Pointer.To<float64>(p);
    switch (ᐧ) {
    case {} when f is 0D: {
        return trimHash(c1 * ((uintptr)(c0 ^ h))); // +0, -0
    }
    case {} when f != f: {
        return trimHash(c1 * ((uintptr)((uintptr)(c0 ^ h) ^ (uintptr)rand()))); // any kind of NaN
    }
    default: {
        return memhash(p, h, 8);
    }}
}

internal static uintptr c64hash(@unsafe.Pointer p, uintptr h) {
    var x = @unsafe.Pointer.ToArray<float32>(p, 2);
    var evalᴛ1 = f32hash(@unsafe.Pointer.FromPinnedBox(x.at<float32>(0)), h);
    return f32hash(@unsafe.Pointer.FromPinnedBox(x.at<float32>(1)), evalᴛ1);
}

internal static uintptr c128hash(@unsafe.Pointer p, uintptr h) {
    var x = @unsafe.Pointer.ToArray<float64>(p, 2);
    var evalᴛ1 = f64hash(@unsafe.Pointer.FromPinnedBox(x.at<float64>(0)), h);
    return f64hash(@unsafe.Pointer.FromPinnedBox(x.at<float64>(1)), evalᴛ1);
}

internal static uintptr interhash(@unsafe.Pointer p, uintptr h) {
    var a = @unsafe.Pointer.To<iface>(p);
    var tab = a.of(iface.Ꮡtab).Value;
    if (tab == nil) {
        return h;
    }
    var t = tab.Type;
    if (t.Equal == nil) {
        // Check hashability here. We could do this check inside
        // typehash, but we want to report the topmost type in
        // the error text (e.g. in a struct with a field of slice type
        // we want to report the struct, not the slice).
        throw panic(((errorString)("hash of unhashable type "u8 + toRType(t).@string())));
    }
    if (t.IsDirectIface()) {
        return trimHash(c1 * typehash(t, @unsafe.Pointer.FromBox(a.of(iface.Ꮡdata)), (uintptr)(h ^ c0)));
    } else {
        return trimHash(c1 * typehash(t, a.of(iface.Ꮡdata).Value, (uintptr)(h ^ c0)));
    }
}

// nilinterhash should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/anacrolix/stm
//   - github.com/aristanetworks/goarista
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname nilinterhash
internal static uintptr nilinterhash(@unsafe.Pointer p, uintptr h) {
    var a = @unsafe.Pointer.To<eface>(p);
    var t = a.of(eface.Ꮡ_type).Value;
    if (t == nil) {
        return h;
    }
    if (t.Equal == nil) {
        // See comment in interhash above.
        throw panic(((errorString)("hash of unhashable type "u8 + toRType(t).@string())));
    }
    if (t.IsDirectIface()) {
        return trimHash(c1 * typehash(t, @unsafe.Pointer.FromBox(a.of(eface.Ꮡdata)), (uintptr)(h ^ c0)));
    } else {
        return trimHash(c1 * typehash(t, a.of(eface.Ꮡdata).Value, (uintptr)(h ^ c0)));
    }
}

// typehash computes the hash of the object of type t at address p.
// h is the seed.
// This function is seldom used. Most maps use for hashing either
// fixed functions (e.g. f32hash) or compiler-generated functions
// (e.g. for a type like struct { x, y string }). This implementation
// is slower but more general and is used for hashing interface types
// (called from interhash or nilinterhash, above) or for hashing in
// maps generated by reflect.MapOf (reflect_typehash, below).
// Note: this function must match the compiler generated
// functions exactly. See issue 37716.
//
// typehash should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/puzpuzpuz/xsync/v2
//   - github.com/puzpuzpuz/xsync/v3
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname typehash
internal static uintptr typehash(ж<_type> Ꮡt, @unsafe.Pointer p, uintptr h) {
    ref var t = ref Ꮡt.DerefOrNull();

    if ((abi.TFlag)(t.TFlag & abi.TFlagRegularMemory) != 0) {
        // Handle ptr sizes specially, see issue 37086.
        switch (t.Size_) {
        case var ᴛ when ᴛ == 4: {
            return memhash32(p, h);
        }
        case var ᴛ when ᴛ == 8: {
            return memhash64(p, h);
        }
        default: {
            return memhash(p, h, t.Size_);
        }}
    }
    switch (t.Kind()) {
    case var ᴛ when ᴛ == abi.Float32: {
        return f32hash(p, h);
    }
    case var ᴛ when ᴛ == abi.Float64: {
        return f64hash(p, h);
    }
    case var ᴛ when ᴛ == abi.Complex64: {
        return c64hash(p, h);
    }
    case var ᴛ when ᴛ == abi.Complex128: {
        return c128hash(p, h);
    }
    case var ᴛ when ᴛ == abi.String: {
        return strhash(p, h);
    }
    case var ᴛ when ᴛ == abi.Interface: {
        var i = Ꮡt.Reinterpret<_type, interfacetype>();
        if (len(i.Methods) == 0) {
            return nilinterhash(p, h);
        }
        return interhash(p, h);
    }
    case var ᴛ when ᴛ == abi.Array: {
        var a = Ꮡt.Reinterpret<_type, arraytype>();
        for (var i = (uintptr)0; i < a.of(arraytype.ᏑLen).Value; i++) {
            var evalᴛ1 = add(p, i * a.of(arraytype.ᏑElem).Value.Size_);
            h = typehash(a.of(arraytype.ᏑElem).Value, evalᴛ1, h);
        }
        return h;
    }
    case var ᴛ when ᴛ == abi.Struct: {
        var s = Ꮡt.Reinterpret<_type, structtype>();
        foreach (var (_, f) in range(s.Fields)) {
            if (f.Name.IsBlank()) {
                continue;
            }
            h = typehash(f.Typ, add(p, f.Offset), h);
        }
        return h;
    }
    default: {
        // Should never happen, as typehash should only be called
        // with comparable types.
        throw panic(((errorString)("hash of unhashable type "u8 + toRType(Ꮡt).@string())));
        break;
    }}
}

//go:linkname reflect_typehash reflect.typehash
internal static uintptr reflect_typehash(ж<_type> t, @unsafe.Pointer p, uintptr h) {
    return typehash(t, p, h);
}

internal static bool memequal0(@unsafe.Pointer p, @unsafe.Pointer q) {
    return true;
}
internal static bool memequal8(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<int8>(p) == ~@unsafe.Pointer.To<int8>(q);
}
internal static bool memequal16(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<int16>(p) == ~@unsafe.Pointer.To<int16>(q);
}
internal static bool memequal32(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<int32>(p) == ~@unsafe.Pointer.To<int32>(q);
}
internal static bool memequal64(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<int64>(p) == ~@unsafe.Pointer.To<int64>(q);
}
internal static bool memequal128(@unsafe.Pointer p, @unsafe.Pointer q) {
    return @unsafe.Pointer.LoadArray<int64>(p, 2) == @unsafe.Pointer.LoadArray<int64>(q, 2);
}
internal static bool f32equal(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<float32>(p) == ~@unsafe.Pointer.To<float32>(q);
}
internal static bool f64equal(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<float64>(p) == ~@unsafe.Pointer.To<float64>(q);
}
internal static bool c64equal(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<complex64>(p) == ~@unsafe.Pointer.To<complex64>(q);
}
internal static bool c128equal(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<complex128>(p) == ~@unsafe.Pointer.To<complex128>(q);
}
internal static bool strequal(@unsafe.Pointer p, @unsafe.Pointer q) {
    return ~@unsafe.Pointer.To<@string>(p) == ~@unsafe.Pointer.To<@string>(q);
}
internal static bool interequal(@unsafe.Pointer p, @unsafe.Pointer q) {
    var x = ~@unsafe.Pointer.To<iface>(p);
    var y = ~@unsafe.Pointer.To<iface>(q);
    return x.tab == y.tab && ifaceeq(x.tab, x.data, y.data);
}
internal static bool nilinterequal(@unsafe.Pointer p, @unsafe.Pointer q) {
    var x = ~@unsafe.Pointer.To<eface>(p);
    var y = ~@unsafe.Pointer.To<eface>(q);
    return x._type == y._type && efaceeq(x._type, x.data, y.data);
}
internal static bool efaceeq(ж<_type> Ꮡt, @unsafe.Pointer x, @unsafe.Pointer y) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (Ꮡt == nil) {
        return true;
    }
    var eq = t.Equal;
    if (eq == nil) {
        throw panic(((errorString)("comparing uncomparable type "u8 + toRType(Ꮡt).@string())));
    }
    if (t.IsDirectIface()) {
        // Direct interface types are ptr, chan, map, func, and single-element structs/arrays thereof.
        // Maps and funcs are not comparable, so they can't reach here.
        // Ptrs, chans, and single-element items can be compared directly using ==.
        return x == y;
    }
    return eq(x, y);
}
internal static bool ifaceeq(ж<itab> Ꮡtab, @unsafe.Pointer x, @unsafe.Pointer y) {
    ref var tab = ref Ꮡtab.DerefOrNull();

    if (Ꮡtab == nil) {
        return true;
    }
    var t = tab.Type;
    var eq = t.Equal;
    if (eq == nil) {
        throw panic(((errorString)("comparing uncomparable type "u8 + toRType(t).@string())));
    }
    if (t.IsDirectIface()) {
        // See comment in efaceeq.
        return x == y;
    }
    return eq(x, y);
}

// Testing adapters for hash quality tests (see hash_test.go)
//
// stringHash should be an internal detail,
// but widely used packages access it using linkname.
// Notable members of the hall of shame include:
//   - github.com/k14s/starlark-go
//
// Do not remove or change the type signature.
// See go.dev/issue/67401.
//
//go:linkname stringHash
internal static uintptr stringHash(@string sʗp, uintptr seed) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    var ᴛ1 = strhash(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡs)), seed);
    System.GC.KeepAlive(Ꮡs);
    return ᴛ1;
}

internal static uintptr bytesHash(slice<byte> bʗp, uintptr seed) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var s = Ꮡb.Reinterpret<slice<byte>, Δslice>();
    return memhash(s.Δarray, seed, (uintptr)s.len);
}

internal static uintptr int32Hash(uint32 iʗp, uintptr seed) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    var ᴛ2 = memhash32(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡi)), seed);
    System.GC.KeepAlive(Ꮡi);
    return ᴛ2;
}

internal static uintptr int64Hash(uint64 iʗp, uintptr seed) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    var ᴛ3 = memhash64(noescape(@unsafe.Pointer.FromPinnedBox(Ꮡi)), seed);
    System.GC.KeepAlive(Ꮡi);
    return ᴛ3;
}

// go2cs generated this placeholder — func efaceHash is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

internal partial interface ifaceHash_i /*dyn*/ {
    void F();
}

// go2cs generated this placeholder — func ifaceHash is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

internal static UntypedInt hashRandomBytes => /* goarch.PtrSize / 4 * 64 */ 128;

// used in asm_{386,amd64,arm64}.s to seed the hash function
internal static readonly ж<array<byte>> Ꮡaeskeysched = new StaticBox<array<byte>>(new array<byte>(128));
internal static ref array<byte> aeskeysched => ref ((StaticBox<array<byte>>)Ꮡaeskeysched).ValueSlot;

// used in hash{32,64}.go to seed the hash function
internal static array<uintptr> hashkey = new(4);

internal static void alginit() {
    // Install AES hash algorithms if the instructions needed are present.
    if ((GOARCH == "386"u8 || GOARCH == "amd64"u8) && cpu.X86.HasAES && // AESENC
        cpu.X86.HasSSSE3 && // PSHUFB
        cpu.X86.HasSSE41) { // PINSR{D,Q}
        initAlgAES();
        return;
    }
    if (GOARCH == "arm64"u8 && cpu.ARM64.HasAES) {
        initAlgAES();
        return;
    }
    foreach (var i in range(len(hashkey))) {
        hashkey[i] = (uintptr)bootstrapRand();
    }
}

internal static void initAlgAES() {
    useAeshash = true;
    // Initialize with random data so hash collisions will be hard to engineer.
    var key = @unsafe.Pointer.ToArray<uint64>(@unsafe.Pointer.FromPinnedBox(Ꮡaeskeysched), 16);
    foreach (var i in range(key, 16)) {
        key.ElementRef(i) = bootstrapRand();
    }
}

// Note: These routines perform the read with a native endianness.
internal static uint32 readUnaligned32(@unsafe.Pointer p) {
    var q = @unsafe.Pointer.ToArray<byte>(p, 4);
    if (goarch.BigEndian) {
        return byteorder.BEUint32(q.slice());
    }
    return byteorder.LEUint32(q.slice());
}

internal static uint64 readUnaligned64(@unsafe.Pointer p) {
    var q = @unsafe.Pointer.ToArray<byte>(p, 8);
    if (goarch.BigEndian) {
        return byteorder.BEUint64(q.slice());
    }
    return byteorder.LEUint64(q.slice());
}

} // end runtime_package
