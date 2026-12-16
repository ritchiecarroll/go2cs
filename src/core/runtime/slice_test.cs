// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go;

using fmt = fmt_package;
using asan = @internal.asan_package;
using goexperiment = @internal.goexperiment_package;
using msan = @internal.msan_package;
using race = @internal.race_package;
using testenv = @internal.testenv_package;
using Δruntime = runtime_package;
using testing = testing_package;
using @internal;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using static global::go.runtime_internal_test_package;

partial class runtime_test_package {

public static UntypedInt N => 20;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string mallocmoveˢ => ref mallocmoveˢᵇ;
private static readonly @string mallocmoveˢᵇ = "mallocmove"u8;
internal static ref readonly @string makecopyˢ => ref makecopyˢᵇ;
private static readonly @string makecopyˢᵇ = "makecopy"u8;
internal static ref readonly @string nilappendˢ => ref nilappendˢᵇ;
private static readonly @string nilappendˢᵇ = "nilappend"u8;

public static void BenchmarkMakeSliceCopy(ж<testing.B> b) {
    UntypedInt length = 32;
    slice<byte> bytes = new slice<byte>(8 * length);
    slice<nint> ints = new slice<nint>(length);
    slice<ж<byte>> ptrs = new slice<ж<byte>>(length);
    var bytesʗ1 = bytes;
    var intsʗ1 = ints;
    var ptrsʗ1 = ptrs;
    b.Run(mallocmoveˢ, [GoFunc("BenchmarkMakeSliceCopy.func1")] (ж<testing.B> bΔ1) => {
        var bytesʗ2 = bytesʗ1;
        bΔ1.Run(byteˢ, [GoFunc("BenchmarkMakeSliceCopy.func1.1")] (ж<testing.B> bΔ2) => {
            slice<byte> x = default;
            for (nint i = 0; i < (~bΔ2).N; i++) {
                x = new slice<byte>(len(bytesʗ2));
                copy(x, bytesʗ2);
            }
        });
        var intsʗ2 = intsʗ1;
        bΔ1.Run(intˢ, [GoFunc("BenchmarkMakeSliceCopy.func1.2")] (ж<testing.B> bΔ3) => {
            slice<nint> x = default;
            for (nint i = 0; i < (~bΔ3).N; i++) {
                x = new slice<nint>(len(intsʗ2));
                copy(x, intsʗ2);
            }
        });
        var ptrsʗ2 = ptrsʗ1;
        bΔ1.Run(ptrˢ, [GoFunc("BenchmarkMakeSliceCopy.func1.3")] (ж<testing.B> bΔ4) => {
            slice<ж<byte>> x = default;
            for (nint i = 0; i < (~bΔ4).N; i++) {
                x = new slice<ж<byte>>(len(ptrsʗ2));
                copy(x, ptrsʗ2);
            }
        });
    });
    var bytesʗ3 = bytes;
    var intsʗ3 = ints;
    var ptrsʗ3 = ptrs;
    b.Run(makecopyˢ, [GoFunc("BenchmarkMakeSliceCopy.func2")] (ж<testing.B> bΔ5) => {
        var bytesʗ4 = bytesʗ3;
        bΔ5.Run(byteˢ, [GoFunc("BenchmarkMakeSliceCopy.func2.1")] (ж<testing.B> bΔ6) => {
            slice<byte> x = default;
            for (nint i = 0; i < (~bΔ6).N; i++) {
                x = new slice<byte>(8 * length);
                copy(x, bytesʗ4);
            }
        });
        var intsʗ4 = intsʗ3;
        bΔ5.Run(intˢ, [GoFunc("BenchmarkMakeSliceCopy.func2.2")] (ж<testing.B> bΔ7) => {
            slice<nint> x = default;
            for (nint i = 0; i < (~bΔ7).N; i++) {
                x = new slice<nint>(length);
                copy(x, intsʗ4);
            }
        });
        var ptrsʗ4 = ptrsʗ3;
        bΔ5.Run(ptrˢ, [GoFunc("BenchmarkMakeSliceCopy.func2.3")] (ж<testing.B> bΔ8) => {
            slice<ж<byte>> x = default;
            for (nint i = 0; i < (~bΔ8).N; i++) {
                x = new slice<ж<byte>>(length);
                copy(x, ptrsʗ4);
            }
        });
    });
    var bytesʗ5 = bytes;
    var intsʗ5 = ints;
    var ptrsʗ5 = ptrs;
    b.Run(nilappendˢ, [GoFunc("BenchmarkMakeSliceCopy.func3")] (ж<testing.B> bΔ9) => {
        var bytesʗ6 = bytesʗ5;
        bΔ9.Run(byteˢ, [GoFunc("BenchmarkMakeSliceCopy.func3.1")] (ж<testing.B> bΔ10) => {
            slice<byte> x = default;
            for (nint i = 0; i < (~bΔ10).N; i++) {
                x = appendꓸꓸꓸ(slice<byte>(default), bytesʗ6);
                _ = x;
            }
        });
        var intsʗ6 = intsʗ5;
        bΔ9.Run(intˢ, [GoFunc("BenchmarkMakeSliceCopy.func3.2")] (ж<testing.B> bΔ11) => {
            slice<nint> x = default;
            for (nint i = 0; i < (~bΔ11).N; i++) {
                x = appendꓸꓸꓸ(slice<nint>(default), intsʗ6);
                _ = x;
            }
        });
        var ptrsʗ6 = ptrsʗ5;
        bΔ9.Run(ptrˢ, [GoFunc("BenchmarkMakeSliceCopy.func3.3")] (ж<testing.B> bΔ12) => {
            slice<ж<byte>> x = default;
            for (nint i = 0; i < (~bΔ12).N; i++) {
                x = appendꓸꓸꓸ(slice<ж<byte>>(default), ptrsʗ6);
                _ = x;
            }
        });
    });
}

partial struct struct24 {
    internal int64 a, b, c;
}

partial struct struct32 {
    internal int64 a, b, c, d;
}

partial struct struct40 {
    internal int64 a, b, c, d, e;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string int16ˢ => ref int16ˢᵇ;
private static readonly @string int16ˢᵇ = "Int16"u8;

public static void BenchmarkMakeSlice(ж<testing.B> b) {
    UntypedInt length = 2;
    b.Run(byteˢ, [GoFunc("BenchmarkMakeSlice.func1")] (ж<testing.B> bΔ1) => {
        slice<byte> x = default;
        for (nint i = 0; i < (~bΔ1).N; i++) {
            x = new slice<byte>(length, 2 * length);
            _ = x;
        }
    });
    b.Run(int16ˢ, [GoFunc("BenchmarkMakeSlice.func2")] (ж<testing.B> bΔ2) => {
        slice<int16> x = default;
        for (nint i = 0; i < (~bΔ2).N; i++) {
            x = new slice<int16>(length, 2 * length);
            _ = x;
        }
    });
    b.Run(intˢ, [GoFunc("BenchmarkMakeSlice.func3")] (ж<testing.B> bΔ3) => {
        slice<nint> x = default;
        for (nint i = 0; i < (~bΔ3).N; i++) {
            x = new slice<nint>(length, 2 * length);
            _ = x;
        }
    });
    b.Run(ptrˢ, [GoFunc("BenchmarkMakeSlice.func4")] (ж<testing.B> bΔ4) => {
        slice<ж<byte>> x = default;
        for (nint i = 0; i < (~bΔ4).N; i++) {
            x = new slice<ж<byte>>(length, 2 * length);
            _ = x;
        }
    });
    b.Run(structˢ3, [GoFunc("BenchmarkMakeSlice.func5")] (ж<testing.B> bΔ5) => {
        bΔ5.Run("24", [GoFunc("BenchmarkMakeSlice.func5.1")] (ж<testing.B> bΔ6) => {
            slice<struct24> x = default;
            for (nint i = 0; i < (~bΔ6).N; i++) {
                x = new slice<struct24>(length, 2 * length);
                _ = x;
            }
        });
        bΔ5.Run("32", [GoFunc("BenchmarkMakeSlice.func5.2")] (ж<testing.B> bΔ7) => {
            slice<struct32> x = default;
            for (nint i = 0; i < (~bΔ7).N; i++) {
                x = new slice<struct32>(length, 2 * length);
                _ = x;
            }
        });
        bΔ5.Run("40", [GoFunc("BenchmarkMakeSlice.func5.3")] (ж<testing.B> bΔ8) => {
            slice<struct40> x = default;
            for (nint i = 0; i < (~bΔ8).N; i++) {
                x = new slice<struct40>(length, 2 * length);
                _ = x;
            }
        });
    });
}

public static void BenchmarkGrowSlice(ж<testing.B> b) {
    b.Run(byteˢ, [GoFunc("BenchmarkGrowSlice.func1")] (ж<testing.B> bΔ1) => {
        var x = new slice<byte>(9);
        for (nint i = 0; i < (~bΔ1).N; i++) {
            _ = appendꓸꓸꓸ(slice<byte>(default), x);
        }
    });
    b.Run(int16ˢ, [GoFunc("BenchmarkGrowSlice.func2")] (ж<testing.B> bΔ2) => {
        var x = new slice<int16>(9);
        for (nint i = 0; i < (~bΔ2).N; i++) {
            _ = appendꓸꓸꓸ(slice<int16>(default), x);
        }
    });
    b.Run(intˢ, [GoFunc("BenchmarkGrowSlice.func3")] (ж<testing.B> bΔ3) => {
        var x = new slice<nint>(9);
        for (nint i = 0; i < (~bΔ3).N; i++) {
            _ = appendꓸꓸꓸ(slice<nint>(default), x);
        }
    });
    b.Run(ptrˢ, [GoFunc("BenchmarkGrowSlice.func4")] (ж<testing.B> bΔ4) => {
        var x = new slice<ж<byte>>(9);
        for (nint i = 0; i < (~bΔ4).N; i++) {
            _ = appendꓸꓸꓸ(slice<ж<byte>>(default), x);
        }
    });
    b.Run(structˢ3, [GoFunc("BenchmarkGrowSlice.func5")] (ж<testing.B> bΔ5) => {
        bΔ5.Run("24", [GoFunc("BenchmarkGrowSlice.func5.1")] (ж<testing.B> bΔ6) => {
            var x = new slice<struct24>(9);
            for (nint i = 0; i < (~bΔ6).N; i++) {
                _ = appendꓸꓸꓸ(slice<struct24>(default), x);
            }
        });
        bΔ5.Run("32", [GoFunc("BenchmarkGrowSlice.func5.2")] (ж<testing.B> bΔ7) => {
            var x = new slice<struct32>(9);
            for (nint i = 0; i < (~bΔ7).N; i++) {
                _ = appendꓸꓸꓸ(slice<struct32>(default), x);
            }
        });
        bΔ5.Run("40", [GoFunc("BenchmarkGrowSlice.func5.3")] (ж<testing.B> bΔ8) => {
            var x = new slice<struct40>(9);
            for (nint i = 0; i < (~bΔ8).N; i++) {
                _ = appendꓸꓸꓸ(slice<struct40>(default), x);
            }
        });
    });
}

public static readonly ж<slice<nint>> ᏑSinkIntSlice = new StaticBox<slice<nint>>(default(slice<nint>));
public static ref slice<nint> SinkIntSlice => ref ((StaticBox<slice<nint>>)ᏑSinkIntSlice).ValueSlot;
public static readonly ж<slice<ж<nint>>> ᏑSinkIntPointerSlice = new StaticBox<slice<ж<nint>>>(default(slice<ж<nint>>));
public static ref slice<ж<nint>> SinkIntPointerSlice => ref ((StaticBox<slice<ж<nint>>>)ᏑSinkIntPointerSlice).ValueSlot;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string intSliceˢ => ref intSliceˢᵇ;
private static readonly @string intSliceˢᵇ = "IntSlice"u8;
internal static ref readonly @string pointerSliceˢ => ref pointerSliceˢᵇ;
private static readonly @string pointerSliceˢᵇ = "PointerSlice"u8;
internal static ref readonly @string noGrowˢ => ref noGrowˢᵇ;
private static readonly @string noGrowˢᵇ = "NoGrow"u8;

public static void BenchmarkExtendSlice(ж<testing.B> b) {
    nint length = 4; // Use a variable to prevent stack allocation of slices.
    b.Run(intSliceˢ, [GoFunc("BenchmarkExtendSlice.func1")] (ж<testing.B> bΔ1) => {
        var s = new slice<nint>(0, length);
        for (nint i = 0; i < (~bΔ1).N; i++) {
            s = appendꓸꓸꓸ(s.slice(0, 0, length / 2), makeꓸꓸꓸ<nint>(length));
        }
        SinkIntSlice = s;
    });
    b.Run(pointerSliceˢ, [GoFunc("BenchmarkExtendSlice.func2")] (ж<testing.B> bΔ2) => {
        var s = new slice<ж<nint>>(0, length);
        for (nint i = 0; i < (~bΔ2).N; i++) {
            s = appendꓸꓸꓸ(s.slice(0, 0, length / 2), makeꓸꓸꓸ<ж<nint>>(length));
        }
        SinkIntPointerSlice = s;
    });
    b.Run(noGrowˢ, [GoFunc("BenchmarkExtendSlice.func3")] (ж<testing.B> bΔ3) => {
        var s = new slice<nint>(0, length);
        for (nint i = 0; i < (~bΔ3).N; i++) {
            s = appendꓸꓸꓸ(s.slice(0, 0, length), makeꓸꓸꓸ<nint>(length));
        }
        SinkIntSlice = s;
    });
}

public static void BenchmarkAppend(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    var xᴷ = new stackAppend<nint>();

    b.StopTimer();
    var x = new slice<nint>(0, N);
    b.StartTimer();
    for (nint i = 0; i < b.N; i++) {
        x = x[0..0];
        for (nint j = 0; j < N; j++) {
            x = append(xᴷ, x, j);
        }
    }
}

public static void BenchmarkAppendGrowByte(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    var xᴷ = new stackAppend<byte>();

    for (nint i = 0; i < b.N; i++) {
        slice<byte> x = default;
        for (nint j = 0; j < 1 << 20; j++) {
            x = append(xᴷ, x, (byte)j);
        }
    }
}

public static void BenchmarkAppendGrowString(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    var xᴷ = new stackAppend<@string>();

    @string s = default;
    for (nint i = 0; i < b.N; i++) {
        slice<@string> x = default;
        for (nint j = 0; j < 1 << 20; j++) {
            x = append(xᴷ, x, s);
        }
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object bytesˢ = (@string)"Bytes"u8;

public static void BenchmarkAppendSlice(ж<testing.B> b) {
    foreach (var (_, length) in range(slice<nint>([1, 4, 7, 8, 15, 16, 32]))) {
        b.Run(fmt.Sprint(length, bytesˢ), [GoFunc("BenchmarkAppendSlice.func1")] (ж<testing.B> bΔ1) => {
            var x = new slice<byte>(0, N);
            var y = new slice<byte>(length);
            for (nint i = 0; i < (~bΔ1).N; i++) {
                x = x[0..0];
                x = appendꓸꓸꓸ(x, y);
            }
        });
    }
}

internal static slice<byte> blackhole;

public static void BenchmarkAppendSliceLarge(ж<testing.B> b) {
    foreach (var (_, length) in range(slice<nint>([1 << 10, 4 << 10, 16 << 10, 64 << 10, 256 << 10, 1024 << 10]))) {
        var y = new slice<byte>(length);
        var yʗ1 = y;
        b.Run(fmt.Sprint(length, bytesˢ), [GoFunc("BenchmarkAppendSliceLarge.func1")] (ж<testing.B> bΔ1) => {
            for (nint i = 0; i < (~bΔ1).N; i++) {
                blackhole = default;
                blackhole = appendꓸꓸꓸ(blackhole, yʗ1);
            }
        });
    }
}

public static void BenchmarkAppendStr(ж<testing.B> b) {
    foreach (var (_, str) in range(slice<@string>([
        "1",
        "1234",
        "12345678",
        "1234567890123456",
        "12345678901234567890123456789012"
    ]))) {
        b.Run(fmt.Sprint(len(str), bytesˢ), [GoFunc("BenchmarkAppendStr.func1")] (ж<testing.B> bΔ1) => {
            var x = new slice<byte>(0, N);
            for (nint i = 0; i < (~bΔ1).N; i++) {
                x = x[0..0];
                x = append(x, str.ꓸꓸꓸ);
            }
        });
    }
}

public static void BenchmarkAppendSpecialCase(ж<testing.B> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();
    var xᴷ = new stackAppend<nint>();

    b.StopTimer();
    var x = new slice<nint>(0, N);
    b.StartTimer();
    for (nint i = 0; i < b.N; i++) {
        x = x[0..0];
        for (nint j = 0; j < N; j++) {
            if (len(x) < cap(x)) {
                x = x.slice(0, len(x) + 1);
                x[len(x) - 1] = j;
            } else {
                x = append(xᴷ, x, j);
            }
        }
    }
}

internal static slice<nint> x;

internal static nint f() {
    x[..1][0] = 3;
    return 2;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object appendFailedˢ = (@string)"append failed: "u8;

public static void TestSideEffectOrder(ж<testing.T> t) {
    x = new slice<nint>(0, 10);
    var evalᴛ1 = f();
    x = append(x, (nint)1, evalᴛ1);
    if (x[0] != 1 || x[1] != 2) {
        t.Error(appendFailedˢ, x[0], x[1]);
    }
}

public static void TestAppendOverlap(ж<testing.T> t) {
    var x = slice<byte>("1234"u8);
    x = appendꓸꓸꓸ(x[1..], x); // p > q in runtime·appendslice.
    @string got = (@string)x;
    @string want = "2341234";
    if (got != want) {
        t.Errorf("overlap failed: got %q want %q", got, want);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object stringˢ = (@string)"String"u8;

public static void BenchmarkCopy(ж<testing.B> b) {
    foreach (var (_, l) in range(slice<nint>([1, 2, 4, 8, 12, 16, 32, 128, 1024]))) {
        var buf = new slice<byte>(4096);
        var bufʗ1 = buf;
        b.Run(fmt.Sprint(l, byteˢ), [GoFunc("BenchmarkCopy.func1")] (ж<testing.B> bΔ1) => {
            var s = new slice<byte>(l);
            nint n = default;
            for (nint i = 0; i < (~bΔ1).N; i++) {
                n = copy(bufʗ1, s);
            }
            bΔ1.SetBytes((int64)n);
        });
        var bufʗ2 = buf;
        b.Run(fmt.Sprint(l, stringˢ), [GoFunc("BenchmarkCopy.func2")] (ж<testing.B> bΔ2) => {
            @string s = (@string)new slice<byte>(l);
            nint n = default;
            for (nint i = 0; i < (~bΔ2).N; i++) {
                n = copy(bufʗ2, s);
            }
            bΔ2.SetBytes((int64)n);
        });
    }
}

internal static slice<byte> sByte;
internal static slice<uintptr> s1Ptr;
internal static slice<array<uintptr>> s2Ptr;
internal static slice<array<uintptr>> s3Ptr;
internal static slice<array<uintptr>> s4Ptr;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string growˢ => ref growˢᵇ;
private static readonly @string growˢᵇ = "Grow"u8;

// BenchmarkAppendInPlace tests the performance of append
// when the result is being written back to the same slice.
// In order for the in-place optimization to occur,
// the slice must be referred to by address;
// using a global is an easy way to trigger that.
// We test the "grow" and "no grow" paths separately,
// but not the "normal" (occasionally grow) path,
// because it is a blend of the other two.
// We use small numbers and small sizes in an attempt
// to avoid benchmarking memory allocation and copying.
// We use scalars instead of pointers in an attempt
// to avoid benchmarking the write barriers.
// We benchmark four common sizes (byte, pointer, string/interface, slice),
// and one larger size.
public static void BenchmarkAppendInPlace(ж<testing.B> b) {
    b.Run(noGrowˢ, [GoFunc("BenchmarkAppendInPlace.func1")] (ж<testing.B> bΔ1) => {
        const nint C = 128;

        bΔ1.Run(byteˢ, [GoFunc("BenchmarkAppendInPlace.func1.1")] (ж<testing.B> bΔ2) => {
            for (nint i = 0; i < (~bΔ2).N; i++) {
                sByte = new slice<byte>(C);
                for (nint j = 0; j < C; j++) {
                    sByte = append(sByte, (byte)0x77);
                }
            }
        });

        bΔ1.Run("1Ptr", [GoFunc("BenchmarkAppendInPlace.func1.2")] (ж<testing.B> bΔ3) => {
            for (nint i = 0; i < (~bΔ3).N; i++) {
                s1Ptr = new slice<uintptr>(C);
                for (nint j = 0; j < C; j++) {
                    s1Ptr = append(s1Ptr, (uintptr)0x77);
                }
            }
        });

        bΔ1.Run("2Ptr", [GoFunc("BenchmarkAppendInPlace.func1.3")] (ж<testing.B> bΔ4) => {
            for (nint i = 0; i < (~bΔ4).N; i++) {
                s2Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(C, () => new(2)), 2);
                for (nint j = 0; j < C; j++) {
                    s2Ptr = append(s2Ptr, array<uintptr>([0x77, 0x88]));
                }
            }
        });

        bΔ1.Run("3Ptr", [GoFunc("BenchmarkAppendInPlace.func1.4")] (ж<testing.B> bΔ5) => {
            for (nint i = 0; i < (~bΔ5).N; i++) {
                s3Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(C, () => new(3)), 3);
                for (nint j = 0; j < C; j++) {
                    s3Ptr = append(s3Ptr, array<uintptr>([0x77, 0x88, 0x99]));
                }
            }
        });

        bΔ1.Run("4Ptr", [GoFunc("BenchmarkAppendInPlace.func1.5")] (ж<testing.B> bΔ6) => {
            for (nint i = 0; i < (~bΔ6).N; i++) {
                s4Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(C, () => new(4)), 4);
                for (nint j = 0; j < C; j++) {
                    s4Ptr = append(s4Ptr, array<uintptr>([0x77, 0x88, 0x99, 0xAA]));
                }
            }
        });
    });

    b.Run(growˢ, [GoFunc("BenchmarkAppendInPlace.func2")] (ж<testing.B> bΔ7) => {
        const nint C = 5;

        bΔ7.Run(byteˢ, [GoFunc("BenchmarkAppendInPlace.func2.1")] (ж<testing.B> bΔ8) => {
            for (nint i = 0; i < (~bΔ8).N; i++) {
                sByte = new slice<byte>(0);
                for (nint j = 0; j < C; j++) {
                    sByte = append(sByte, (byte)0x77);
                    sByte = sByte.slice(0, cap(sByte));
                }
            }
        });

        bΔ7.Run("1Ptr", [GoFunc("BenchmarkAppendInPlace.func2.2")] (ж<testing.B> bΔ9) => {
            for (nint i = 0; i < (~bΔ9).N; i++) {
                s1Ptr = new slice<uintptr>(0);
                for (nint j = 0; j < C; j++) {
                    s1Ptr = append(s1Ptr, (uintptr)0x77);
                    s1Ptr = s1Ptr.slice(0, cap(s1Ptr));
                }
            }
        });

        bΔ7.Run("2Ptr", [GoFunc("BenchmarkAppendInPlace.func2.3")] (ж<testing.B> bΔ10) => {
            for (nint i = 0; i < (~bΔ10).N; i++) {
                s2Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(0, () => new(2)), 2);
                for (nint j = 0; j < C; j++) {
                    s2Ptr = append(s2Ptr, array<uintptr>([0x77, 0x88]));
                    s2Ptr = GoReflect.WithElemDims(s2Ptr.slice(0, cap(s2Ptr)), 2);
                }
            }
        });

        bΔ7.Run("3Ptr", [GoFunc("BenchmarkAppendInPlace.func2.4")] (ж<testing.B> bΔ11) => {
            for (nint i = 0; i < (~bΔ11).N; i++) {
                s3Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(0, () => new(3)), 3);
                for (nint j = 0; j < C; j++) {
                    s3Ptr = append(s3Ptr, array<uintptr>([0x77, 0x88, 0x99]));
                    s3Ptr = GoReflect.WithElemDims(s3Ptr.slice(0, cap(s3Ptr)), 3);
                }
            }
        });

        bΔ7.Run("4Ptr", [GoFunc("BenchmarkAppendInPlace.func2.5")] (ж<testing.B> bΔ12) => {
            for (nint i = 0; i < (~bΔ12).N; i++) {
                s4Ptr = GoReflect.WithElemDims(new slice<array<uintptr>>(0, () => new(4)), 4);
                for (nint j = 0; j < C; j++) {
                    s4Ptr = append(s4Ptr, array<uintptr>([0x77, 0x88, 0x99, 0xAA]));
                    s4Ptr = GoReflect.WithElemDims(s4Ptr.slice(0, cap(s4Ptr)), 4);
                }
            }
        });
    });
}

//go:noinline
internal static partial slice<byte> byteSlice(nint n) {
    var rᴷ = new stackAppend<byte>(moves: true);

    slice<byte> r = default;
    foreach (var i in range(n)) {
        r = append(rᴷ, r, (byte)i);
    }
    r = builtin.move2heap(rᴷ, r);
    return r;
}
// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object skippingInSanitizerModeˢ = (@string)"skipping in sanitizer mode"u8;

public static void TestAppendByteInLoop(ж<testing.T> t) {
    testenv.SkipIfOptimizationOff(new runtime_test_package.testing_TжTB(t));
    if (race.Enabled) {
        t.Skip(skippingInRaceModeˢ);
    }
    if (asan.Enabled || msan.Enabled) {
        t.Skip(skippingInSanitizerModeˢ);
    }
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{
        array<nint>([0, 0, 0]),
        array<nint>([1, 1, 8]),
        array<nint>([2, 1, 8]),
        array<nint>([8, 1, 8]),
        array<nint>([9, 1, 16]),
        array<nint>([16, 1, 16]),
        array<nint>([17, 1, 24]),
        array<nint>([24, 1, 24]),
        array<nint>([25, 1, 32]),
        array<nint>([32, 1, 32]),
        array<nint>([33, 1, 64]), // If we up the stack buffer size from 32->64, this line and the next would become 48.
        array<nint>([48, 1, 64]),
        array<nint>([49, 1, 64]),
        array<nint>([64, 1, 64]),
        array<nint>([65, 2, 128])
    }.slice(), 3))) {
        var test = vᴛ1.Clone();

        nint n = test[0];
        nint want = test[1];
        nint wantCap = test[2];

        if (goexperiment.RuntimeFreegc && n > 64) {
            // Only 1 allocation is expected to be reported.
            //
            // TODO(thepudds): consider a test export or similar that lets us more directly see
            // the count of freed objects, reused objects, and allocated objects. This could
            // be in advance of any future runtime/metrics or user-visible API, or perhaps
            // we could introduce the concept of build tag or debug flag controlled runtime/metrics
            // targeting people working on the runtime and compiler (but not formally supported).
            want = 1;
        }

        ref var r = ref heap<slice<byte>>(out var Ꮡr);
        var got = testing.AllocsPerRun(10, [GoFunc("TestAppendByteInLoop.func1")] () => {
            Ꮡr.ValueSlot = byteSlice(n);
        });
        if (got != (float64)want) {
            t.Errorf("for size %d, got %f allocs want %d", n, got, want);
        }
        if (cap(r) != wantCap) {
            t.Errorf("for size %d, got capacity %d want %d", n, cap(r), wantCap);
        }
    }
}

//go:noinline
internal static partial void ptrSlice(nint n, ж<slice<ж<byte>>> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();
    var rᴷ = new stackAppend<ж<byte>>(moves: true);

    slice<ж<byte>> r = default;
    foreach (var _ᴛ1 in range(n)) {
        r = append(rᴷ, r, (ж<byte>)(nil));
    }
    r = builtin.move2heap(rᴷ, r);
    p = r;
}
public static void TestAppendPtrInLoop(ж<testing.T> t) {
    testenv.SkipIfOptimizationOff(new runtime_test_package.testing_TжTB(t));
    if (race.Enabled) {
        t.Skip(skippingInRaceModeˢ);
    }
    if (asan.Enabled || msan.Enabled) {
        t.Skip(skippingInSanitizerModeˢ);
    }
    slice<array<nint>> tests = default;
    if (runtime_internal_test_package.PtrSize == 8) {
        tests = GoReflect.WithElemDims(new array<nint>[]{
            array<nint>([0, 0, 0]),
            array<nint>([1, 1, 1]),
            array<nint>([2, 1, 2]),
            array<nint>([3, 1, 3]), // This is the interesting case, allocates 24 bytes when before it was 32.
            array<nint>([4, 1, 4]),
            array<nint>([5, 1, 8]),
            array<nint>([6, 1, 8]),
            array<nint>([7, 1, 8]),
            array<nint>([8, 1, 8]),
            array<nint>([9, 2, 16])
        }.slice(), 3);
    } else {
        tests = GoReflect.WithElemDims(new array<nint>[]{
            array<nint>([0, 0, 0]),
            array<nint>([1, 1, 2]),
            array<nint>([2, 1, 2]),
            array<nint>([3, 1, 4]),
            array<nint>([4, 1, 4]),
            array<nint>([5, 1, 6]), // These two are also 24 bytes instead of 32.
            array<nint>([6, 1, 6]), //
            array<nint>([7, 1, 8]),
            array<nint>([8, 1, 8]),
            array<nint>([9, 1, 16]),
            array<nint>([10, 1, 16]),
            array<nint>([11, 1, 16]),
            array<nint>([12, 1, 16]),
            array<nint>([13, 1, 16]),
            array<nint>([14, 1, 16]),
            array<nint>([15, 1, 16]),
            array<nint>([16, 1, 16]),
            array<nint>([17, 2, 32])
        }.slice(), 3);
    }
    foreach (var (_, vᴛ1) in range(tests)) {
        var test = vᴛ1.Clone();

        nint n = test[0];
        nint want = test[1];
        nint wantCap = test[2];
        ref var r = ref heap<slice<ж<byte>>>(out var Ꮡr);
        var got = testing.AllocsPerRun(10, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("TestAppendPtrInLoop.func1")] () => {
            ptrSlice(n, Ꮡr);
        });
        if (got != (float64)want) {
            t.Errorf("for size %d, got %f allocs want %d", n, got, want);
        }
        if (cap(r) != wantCap) {
            t.Errorf("for size %d, got capacity %d want %d", n, cap(r), wantCap);
        }
    }
}

//go:noinline
internal static partial (slice<byte>, nint) byteCapSlice(nint n) {
    var rᴷ = new stackAppend<byte>(moves: true, capacityUsed: true);

    slice<byte> r = default;
    foreach (var i in range(n)) {
        r = append(rᴷ, r, (byte)i);
    }
    r = builtin.move2heap(rᴷ, r);
    return (r, cap(r));
}
public static void TestAppendByteCapInLoop(ж<testing.T> t) {
    testenv.SkipIfOptimizationOff(new runtime_test_package.testing_TжTB(t));
    if (race.Enabled) {
        t.Skip(skippingInRaceModeˢ);
    }
    if (asan.Enabled || msan.Enabled) {
        t.Skip(skippingInSanitizerModeˢ);
    }
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{
        array<nint>([0, 0, 0]),
        array<nint>([1, 1, 8]),
        array<nint>([2, 1, 8]),
        array<nint>([8, 1, 8]),
        array<nint>([9, 1, 16]),
        array<nint>([16, 1, 16]),
        array<nint>([17, 1, 24]),
        array<nint>([24, 1, 24]),
        array<nint>([25, 1, 32]),
        array<nint>([32, 1, 32]),
        array<nint>([33, 1, 64]),
        array<nint>([48, 1, 64]),
        array<nint>([49, 1, 64]),
        array<nint>([64, 1, 64]),
        array<nint>([65, 2, 128])
    }.slice(), 3))) {
        var test = vᴛ1.Clone();

        nint n = test[0];
        nint want = test[1];
        nint wantCap = test[2];

        if (goexperiment.RuntimeFreegc && n > 64) {
            // Only 1 allocation is expected to be reported.
            want = 1;
        }

        ref var r = ref heap<slice<byte>>(out var Ꮡr);
        var got = testing.AllocsPerRun(10, [GoFunc("TestAppendByteCapInLoop.func1")] () => {
            (Ꮡr.ValueSlot, _) = byteCapSlice(n);
        });
        if (got != (float64)want) {
            t.Errorf("for size %d, got %f allocs want %d", n, got, want);
        }
        if (cap(r) != wantCap) {
            t.Errorf("for size %d, got capacity %d want %d", n, cap(r), wantCap);
        }
    }
}

internal partial struct TestAppendGeneric_I /*ж<nint>*/;

public static void TestAppendGeneric(ж<testing.T> t) {
    var r = testAppendGeneric<TestAppendGeneric_I>(100);
    if (len(r) != 100) {
        t.Errorf("bad length");
    }
}

//go:noinline
internal static partial slice<E> testAppendGeneric<E>(nint n) {
    slice<E> r = default;
    E z = builtin.GoZero<E>();
    foreach (var _ᴛ1 in range(n)) {
        r = append(r, z.ΔCopy());
    }
    return r;
}

internal static slice<byte> appendSomeBytes(slice<byte> r, slice<byte> s) {
    var rᴷ = new stackAppend<byte>(moves: true);

    foreach (var (_, b) in range(s)) {
        r = append(rᴷ, r, b);
    }
    r = builtin.move2heap(rᴷ, r);
    return r;
}

public static void TestAppendOfArg(ж<testing.T> t) {
    var r = new slice<byte>(24);
    for (nint i = 0; i < 24; i++) {
        r[i] = (byte)i;
    }
    appendSomeBytes(r, [25, 26, 27]);
    // Do the same thing, trying to overwrite any
    // stack-allocated buffers used above.
    var s = new slice<byte>(24);
    for (nint i = 0; i < 24; i++) {
        s[i] = 99;
    }
    appendSomeBytes(s, [99, 99, 99]);
    // Check that we still have the right data.
    foreach (var (i, b) in range(r)) {
        if (b != (byte)i) {
            t.Errorf("r[%d]=%d, want %d", i, b, (byte)i);
        }
    }
}

public static void BenchmarkAppendInLoop(ж<testing.B> b) {
    foreach (var (_, size) in range(slice<nint>([0, 1, 8, 16, 32, 64, 128]))) {
        b.Run(fmt.Sprintf("%d"u8, size),
            [GoFunc("BenchmarkAppendInLoop.func1")] (ж<testing.B> bΔ1) => {
                bΔ1.ReportAllocs();
                while (bΔ1.Loop()) {
                    byteSlice(size);
                }
            });
    }
}

public static void TestMoveToHeapEarly(ж<testing.T> t) {
    var xᴷ = new stackAppend<nint>(moves: true);

    // Just checking that this compiles.
    slice<nint> x = default;
    x = builtin.move2heap(xᴷ, x);
    var y = x; // causes a move2heap in the entry block
    foreach (var _ᴛ1 in range(5)) {
        x = append(xᴷ, x, (nint)5);
    }
    _ = y;
}

public static void TestMoveToHeapCap(ж<testing.T> t) {
    nint c = default;
    var r = func([GoFunc("TestMoveToHeapCap.func1")] slice<byte> () => {
        slice<byte> s = default;
        foreach (var i in range(10)) {
            s = append(s, (byte)i);
        }
        c = cap(s);
        return s;
    })();
    if (c != cap(r)) {
        t.Errorf("got cap=%d, want %d", c, cap(r));
    }
    sinkSlice = r;
}

//go:noinline
internal static partial void runit(Action f) {
    f();
}

public static void TestMoveToHeapClosure1(ж<testing.T> t) {
    nint c = default;
    var r = func([GoFunc("TestMoveToHeapClosure1.func1")] slice<byte> () => {
        slice<byte> s = default;
        foreach (var i in range(10)) {
            s = append(s, (byte)i);
        }
        var sʗ1 = s;
        runit([GoFunc("TestMoveToHeapClosure1.func1.1")] () => {
            c = cap(sʗ1);
        });
        return s;
    })();
    if (c != cap(r)) {
        t.Errorf("got cap=%d, want %d", c, cap(r));
    }
    sinkSlice = r;
}
public static void TestMoveToHeapClosure2(ж<testing.T> t) {
    nint c = default;
    var r = func([GoFunc("TestMoveToHeapClosure2.func1")] slice<byte> () => {
        slice<byte> s = default;
        foreach (var i in range(10)) {
            s = append(s, (byte)i);
        }
        var sʗ1 = s;
        c = func([GoFunc("TestMoveToHeapClosure2.func1.1")] nint () => {
            return cap(sʗ1);
        })();
        return s;
    })();
    if (c != cap(r)) {
        t.Errorf("got cap=%d, want %d", c, cap(r));
    }
    sinkSlice = r;
}

//go:noinline
internal static partial (slice<byte>, Action) buildClosure(ж<testing.T> t) {
    slice<byte> s = default;
    foreach (var i in range(20)) {
        s = append(s, (byte)i);
    }
    var sʗ1 = s;
    var c = [GoFunc("buildClosure.func1")] () => {
        foreach (var (i, b) in range(sʗ1)) {
            if (b != (byte)i) {
                t.Errorf("s[%d]=%d, want %d", i, b, i);
            }
        }
    };
    return (s, c);
}

public static void TestMoveToHeapClosure3(ж<testing.T> t) {
    var (_, f) = buildClosure(t);
    overwriteStack(0);
    f();
}

//go:noinline
internal static partial uint64 overwriteStack(nint n) {
    array<uint64> x = new(100);
    foreach (var i in range(len(x))) {
        x[i] = 0xabcdabcdabcdabcdUL;
    }
    return x[n];
}

internal static slice<byte> sinkSlice;

} // end runtime_test_package
