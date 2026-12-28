namespace go;

using errors = errors_package;
using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct set /*map[uint64, nint]*/;
partial struct color /*num:uint8*/;
partial struct name /*@string*/;
partial struct ratio /*num:float32*/;
partial struct level /*num:nint*/;
partial struct byColor /*map[color, @string]*/;

internal static UntypedInt untyped => 2;
internal const uint64 typed = 3;
internal static UntypedInt big => /* 1 << 40 */ 1099511627776;
internal static UntypedInt letter => /* 'b' */ 98;
internal static readonly @string label = "l"u8;
internal static color green => 2;
internal static UntypedFloat half => 0.5;

partial struct point {
    internal nint x, y;
}

partial interface stringer {
    @string String();
}

internal static @string String(this level l) { return "level"; }

internal static error errGone = errors.New("gone");

internal static nint drop<K, V>(map<K, V> m, K k) {
    k = k.ΔCopy();

    delete(m, k);
    return len(m);
}

internal static nint dropOne<K, V>(map<K, V> m)
    where K : /* ~uint8 | ~uint64 */ IAdditionOperators<K, K, K>, ISubtractionOperators<K, K, K>, IMultiplyOperators<K, K, K>, IDivisionOperators<K, K, K>, IIncrementOperators<K>, IDecrementOperators<K>, IUnaryNegationOperators<K, K>, IModulusOperators<K, K, K>, IBitwiseOperators<K, K, K>, IShiftOperators<K, int, K>, IEqualityOperators<K, K, bool>, IComparisonOperators<K, K, bool>, new()
{
    delete(m, builtin.ConvertToType<K>(1));
    return len(m);
}

internal static void main() { GoFrame ᒐ = default; try {
    var u = new map<uint64, nint>{[1] = 1, [2] = 2, [3] = 3, [big] = 4, [98] = 5, [9] = 6};
    delete(u, (uint64)1);
    delete(u, untyped);
    delete(u, typed);
    delete(u, big);
    delete(u, letter);
    delete(u, (uint64)(3 * 3));
    fmt.Println(u);
    var s = new set(new map<uint64, nint>{[1] = 1, [7] = 7});
    delete(s, (uint64)7);
    var c = new byColor(new map<color, @string>{[1] = "a", [2] = "b", [3] = "c"});
    delete(c, (color)1);
    delete(c, green);
    delete(c, (color)(untyped + 1));
    fmt.Println(s, c);
    var (i8, u8, i16, u32, up) = (new map<int8, bool>{[-1] = true}, new map<byte, bool>{[(byte)'a'] = true, [7] = true}, new map<int16, bool>{[-5] = true}, new map<uint32, bool>{[0xffffffffU] = true}, new map<uintptr, bool>{[0] = true});
    delete(i8, (int8)(-1));
    delete(u8, (byte)((rune)'a'));
    delete(u8, (byte)7);
    delete(i16, (int16)(-5));
    delete(u32, (uint32)0xffffffffU);
    delete(up, (uintptr)0);
    fmt.Println(len(i8), len(u8), len(i16), len(u32), len(up));
    var (i, i32, i64, r) = (new map<nint, bool>{[1] = true, [2] = true, [big] = true}, new map<int32, bool>{[1] = true, [2] = true}, new map<int64, bool>{[1] = true, [2] = true, [big] = true}, new map<rune, bool>{['a'] = true, ['b'] = true});
    delete(i, 1);
    delete(i, untyped);
    delete(i, big);
    delete(i32, 1);
    delete(i32, untyped);
    delete(i64, 1);
    delete(i64, untyped);
    delete(i64, big);
    delete(r, (rune)'a');
    delete(r, letter);
    fmt.Println(len(i), len(i32), len(i64), len(r));
    var (l, d, w) = (new map<level, bool>{[1] = true, [2] = true}, new map<time.Duration, bool>{[1] = true, [time.Second] = true}, new map<time.Weekday, bool>{[0] = true, [time.Monday] = true});
    delete(l, 1);
    delete(l, untyped);
    delete(d, 1);
    delete(d, time.Second);
    delete(w, 0);
    delete(w, time.Monday);
    fmt.Println(len(l), len(d), len(w));
    var (f32, f64, ra, cx) = (new map<float32, bool>{[1F] = true, [0.5F] = true}, new map<float64, bool>{[1D] = true, [0.5D] = true, [2D] = true}, new map<ratio, bool>{[1F] = true, [0.5F] = true}, new map<complex128, bool>{[1D] = true, [2D.i()] = true});
    delete(f32, 1F);
    delete(f32, half);
    delete(f64, 1D);
    delete(f64, half);
    delete(f64, untyped);
    delete(ra, 1F);
    delete(ra, half);
    delete(cx, 1D);
    delete(cx, 2D.i());
    fmt.Println(len(f32), len(f64), len(ra), len(cx));
    var (st, nm, b) = (new map<@string, bool>{["a"] = true, ["l"] = true, ["al"] = true}, new map<name, bool>{[(@string)"a"] = true, [(@string)"l"] = true, [(@string)"al"] = true}, new map<bool, bool>{[true] = true, [false] = true});
    delete(st, "a"u8);
    delete(st, label);
    delete(st, "a" + label);
    delete(nm, "a"u8);
    delete(nm, label);
    delete(nm, "a" + label);
    delete(b, true);
    delete(b, 1 > 2);
    fmt.Println(len(st), len(nm), len(b));
    var a = new map<any, nint>{[(nint)1] = 1, [(nint)2] = 2, [(rune)'b'] = 3, [0.5D] = 4, [(@string)"l"] = 5, [(uint64)3] = 6, [true] = 7, [default] = 8, [(nint)(big)] = 9, [((color)1)] = 10};
    delete(a, (nint)1);
    delete(a, (nint)(untyped));
    delete(a, (int32)(letter));
    delete(a, (float64)(half));
    delete(a, label);
    delete(a, typed);
    delete(a, true);
    delete(a, default);
    delete(a, (nint)(big));
    delete(a, (color)1);
    fmt.Println(a);
    var (p, q) = (Ꮡ(new point(1, 2)), new map<ж<point>, bool>{[default] = true});
    q[p] = true;
    delete(q, nil);
    delete(q, p);
    var (e, sr, pt, ar) = (new map<error, bool>{[errGone] = true, [default] = true}, new map<stringer, bool>{[((level)1)] = true, [default] = true}, new map<point, bool>{[new(1, 2)] = true}, GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2));
    delete(e, errGone);
    delete(e, default);
    delete(sr, (level)1);
    delete(sr, default);
    delete(pt, new point(1, 2));
    delete(ar, array<nint>([1, 2]));
    fmt.Println(len(q), len(e), len(sr), len(pt), len(ar));
    fmt.Println(drop(new map<uint64, nint>{[1] = 1}, (uint64)1), drop(new map<color, nint>{[1] = 1}, (color)1), dropOne(new map<uint64, nint>{[1] = 1}), dropOne(new map<color, nint>{[1] = 1}));
    foreach (var (k, _) in u) {
        delete(u, k);
    }
    var i64ʗ1 = i64;
    defer([GoFunc("main.func1")] () => {
        fmt.Println(len(i64ʗ1));
    }, ref ᒐ);
    i64[5] = true;
    defer((ᴛ1, ᴛ2) => delete(ᴛ1, ᴛ2), i64, (int64)5, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
