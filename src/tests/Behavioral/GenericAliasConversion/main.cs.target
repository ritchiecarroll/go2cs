global using PlainRunes = go.slice<int>;
global using DefinedBytes = go.slice<go.main_package.myByte>;
global using DefinedRunes = go.slice<go.main_package.myRune>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using lib = GenericAliasConversion.lib_package;
using GenericAliasConversion;
using System.Runtime.CompilerServices;

partial class main_package {
// type Keyed[K comparable] = map[K]string
// type List[T any] = []T
// type Ptr[T any] = *T
// type Fn[T any] = func(T) T
// type Ch[T any] = chan T
// type Recv[T any] = <-chan T
// type Send[T any] = chan<- T
// type Grid[T comparable] = map[[3]T]bool
// type Nested[T any] = List[Ptr[T]]
// type Address[T any] = unsafe.Pointer
// type Num[T any] = int64
// type Pair[T any] = [2]T
// type Bytes[T any] = []byte
// type Runes[T any] = []rune
// type Str[T any] = string
// type LibBox[T any] = lib.Box[T]
// type LibKeyed[K comparable] = lib.Keyed[K]
// type LibSeq[T any] = lib.Seq[T]
// type Two[K comparable, V any] = map[K]V
// type Swapped[K comparable, V comparable] = Two[V, K]
// type Slot[T any] = map[string][3]T

partial struct quad /*[4]nint*/;

partial struct holder {
    internal map<nint, @string> m;
}

public partial struct myByte /*num:byte*/;

public partial struct myRune /*num:rune*/;
// type GenericRunes[T any] = []myRune

internal static (map<K, @string>, slice<K>) empty<K>() { return ((map<K, @string>)default, (slice<K>)default); }

internal static (V, nint) through<K, V>(map<K, V> m, K k) {
    var t = (map<K, V>)m;
    var none = (map<K, V>)default;
    return (t[k, builtin.GoZero<V>].ΔCopy(), len(none));
}

internal static /*[2]*/ array<T> pairOf<T>(T a, T b) {
    var p = (array<T>)array<T>([a.ΔCopy(), b.ΔCopy()]);
    var q = p.Clone();
    q[0] = b.ΔCopy();
    return p.Clone();
}

internal static void isNil(@string name, any v) {
    fmt.Println(name, reflect.TypeOf(v), reflect.ValueOf(v).IsNil(), v == nil);
}

internal static void value(@string name, any v) { fmt.Printf("%s %T %v\n"u8, name, v, v); }

internal static partial void nils() {
    isNil("map", (map<nint, @string>)default);
    isNil("slice", (slice<nint>)default);
    isNil("pointer", (ж<nint>)nil);
    isNil("func", (((Func<nint, nint>)default)).OrTypedNilFunc());
    isNil("chan", (channel<nint>)default);
    isNil("receive", /*<-*/channel<nint>.RecvOnly);
    isNil("send", channel/*<-*/<nint>.SendOnly);
    isNil("array key", (((map<array<nint>, bool>)default)).OrTypedNilKeyDims([3L]));
    isNil("nested", (slice<ж<nint>>)default);
    isNil("two", (map<@string, quad>)default);
    isNil("array element", (((map<@string, array<nint>>)default)).OrTypedNil(3L));
    isNil("lib map", (map<nint, @string>)default);
    isNil("lib func", (((Func<nint, (nint, error)>)default)).OrTypedNilFunc());
    isNil("alias of lib", (map<@string, @string>)default);
    fmt.Println(reflect.TypeOf((((map<@string, array<nint>>)default)).OrTypedNil(3L)).Elem(), ((@unsafe.Pointer)default) == default);
    fmt.Println(((ж<map<nint, @string>>)nil) == nil, ж<array<nint>>.NilBoxOfDims(2L) == nil, ((map<nint, nint>)default) == nil);

    var m = (map<nint, @string>)default;
    var l = (slice<@string>)default;
    l = append(l, (@string)"a");
    fmt.Println(m == nil, len(m), m[3] == "", len(l), l);

    var (a, b) = empty<@string>();
    var h = new holder(m: ((map<nint, @string>)default));
    fmt.Println(a == nil, b == nil, h.m == nil);
}

internal static partial void values() {
    fmt.Println((((map<nint, @string>)new map<nint, @string>{[1] = "x"}))[1], len((slice<nint>)slice<nint>([1, 2])));
    value("lib map", ((map<nint, @string>)new map<nint, @string>{[2] = "b"}));
    value("swapped", ((map<nint, @string>)new map<nint, @string>{[1] = "z"}));

    var f = (Func<nint, nint>)([GoFunc("values.func1")] (nint iΔ1) => iΔ1 + 1);
    var h = (Func<nint, (nint, error)>)([GoFunc("values.func2")] (nint iΔ2) => (iΔ2 * 2, default));
    fmt.Println(f(2));
    var (ᴛ1, ᴛ2) = h(4);
    fmt.Println(ᴛ1, ᴛ2);

    ref var x = ref heap<nint>(5, out var Ꮡx);
    (Ꮡx).Value = 6;
    (Ꮡx).Value++;
    fmt.Println(x);

    var b = new lib.Box<nint>(V: 3);
    fmt.Println(((lib.Box<nint>)b).V, ((lib.Box<nint>)b).Get());

    nint i = 9;
    value("number", (int64)7);
    value("number of a variable", ((int64)i) + 1);

    var a = array<nint>([1, 2]);
    var p = ((array<nint>)a).Clone();
    p[0] = 9;
    fmt.Println(a.Clone(), p.Clone(), pairOf((@string)"a", (@string)"b"));

    var s = new channel<nint>(1).AsSendOnly();
    s.ᐸꟷ(1);
    fmt.Println(len(s), reflect.TypeOf(s.AsSendOnly()));
    var (ᴛ3, ᴛ4) = through(new map<@string, nint>{["k"] = 5}, (@string)"k");
    fmt.Println(ᴛ3, ᴛ4);

    var count = new lib.Seq<nint>([MethodImpl(MethodImplOptions.NoInlining), GoFunc("values.func3")] (Func<nint, bool> yield) => {
        foreach (var iΔ3 in range(3)) {
            if (!yield(iΔ3)) {
                return;
            }
        }
    });

    // for v := range count
    var rangeᴛ1 = new golib.RangeFuncState();
    count([GoFunc("values-range1")] (nint v) => {
        rangeᴛ1.Enter();
        fmt.Print(v, " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();

    fmt.Println();
}

internal static void strings() {
    @string k = "ké";
    @string s = "héj";

    value("bytes", (slice<byte>)"abc"u8);
    value("bytes of a variable", (slice<byte>)s);
    value("runes", slice<rune>((@string)"héj"u8));
    value("runes of a variable", (slice<rune>)s);
    value("runes of a constant", (slice<rune>)(k + "é"));
    value("string", ((@string)((slice<rune>)s)) + ((@string)"lit"u8));

    value("plain", slice<rune>((@string)"héj"u8));
    value("plain, joined", slice<rune>((@string)("a"u8 + "é"u8)));
    value("plain, constant", (PlainRunes)k);
    fmt.Println((slice<rune>((@string)"é"u8))[0], len(slice<rune>((@string)"é"u8)));

    fmt.Println(builtin.widen<byte, myByte>(slice<byte>((@string)"ab"u8), elemᴛ0 => (myByte)elemᴛ0), builtin.widen<byte, myByte>(slice<byte>(s), elemᴛ0 => (myByte)elemᴛ0), builtin.widen<rune, myRune>(slice<rune>((@string)"é"u8), elemᴛ0 => (myRune)elemᴛ0), builtin.widen<rune, myRune>(slice<rune>(s), elemᴛ0 => (myRune)elemᴛ0), builtin.widen<rune, myRune>(slice<rune>((@string)"é"u8), elemᴛ0 => (myRune)elemᴛ0));

    foreach (var (i, r) in range(slice<rune>((@string)"éa"u8))) {
        fmt.Println(i, r);
    }

    var b = slice<byte>("xy"u8);
    @string c = (@string)b;
    b[0] = (byte)'z';
    fmt.Println(c);
}

internal static void main() {
    nils();
    values();
    strings();
}

} // end main_package
