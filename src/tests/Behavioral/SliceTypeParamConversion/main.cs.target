namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Bytes<ΔT> {
    //  Type constraints: ~[]byte
    // Derived operators: none
}
partial struct MyByte /*num:byte*/;
partial interface Runes<ΔT> {
    //  Type constraints: ~[]rune
    // Derived operators: none
}

internal static @string toS<T>(T x)
    where T : /* Bytes */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return (@string)new slice<byte>(x); }
internal static @string toR<T>(T x)
    where T : /* Runes */ ISlice<rune>, ISupportMake<T>, ISliceWrap<T, rune>, new()
{ return (@string)new slice<rune>(x); }
internal static @string named<T>(T x)
    where T : /* []go2cs/SliceTypeParamConversion.MyByte */ ISlice<MyByte>, ISupportMake<T>, ISliceWrap<T, MyByte>, new()
{ return ((@string)builtin.widen<MyByte, byte>(new slice<MyByte>(x), elemᴛ0 => (byte)elemᴛ0)); }
internal static T from<T>(@string s)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(slice<byte>(s)); }
internal static T lit<T>()
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(slice<byte>((@string)"abc"u8)); }
internal static T clone<T>(slice<byte> b)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(appendꓸꓸꓸ(slice<byte>(default), b)); }
internal static (@string, slice<byte>) either<T>(T x)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
{ return (x.ToGoString(), x.ToSlice()); }

partial struct Text /*@string*/;
partial struct Buf /*[]byte*/;

internal static Text toText<T>(T x)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return (Text)(@string)new slice<byte>(x); }
internal static Buf toBuf<T>(T x)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return (Buf)new slice<byte>(x); }
internal static slice<byte> toCore<T>(T x)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return new slice<byte>(x); }
internal static T fromBuf<T>(Buf b)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap((slice<byte>)(b)); }
internal static T fromText<T>(Text s)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(slice<byte>((@string)s)); }
internal static T fromRunes<T>(@string s)
    where T : /* ~[]rune */ ISlice<rune>, ISupportMake<T>, ISliceWrap<T, rune>, new()
{ return T.Wrap(slice<rune>(s)); }
internal static T fromMine<T>(@string s)
    where T : /* ~[]go2cs/SliceTypeParamConversion.MyByte */ ISlice<MyByte>, ISupportMake<T>, ISliceWrap<T, MyByte>, new()
{ return T.Wrap(builtin.widen<byte, MyByte>(slice<byte>(s), elemᴛ0 => (MyByte)elemᴛ0)); }
internal static B cross<A, B>(A a)
    where A : /* ~[]int */ ISlice<nint>, ISupportMake<A>, ISliceWrap<A, nint>, new()
    where B : /* ~[]int */ ISlice<nint>, ISupportMake<B>, ISliceWrap<B, nint>, new()
{ return B.Wrap(new slice<nint>(a)); }
internal static S elems<S, E>(slice<E> s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return S.Wrap(s); }
internal static slice<E> core<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return new slice<E>(s); }
internal static T same<T>(T x)
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(new slice<byte>(x)); }

partial struct ints /*[]nint*/;

internal static nint /*n*/ Sum(this ints s) {
    nint n = default;

    foreach (var (_, v) in range<nint>(s)) {
        n += v;
    }
    return n;
}

internal static readonly @string abc = "abc"u8;

internal static T konst<T>()
    where T : /* ~[]byte */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return T.Wrap(slice<byte>((@string)abc)); }

internal static void main() {
    fmt.Println(toS(slice<byte>("hi"u8)), toR(slice<rune>((@string)"héy")), named(slice<MyByte>([65, 66])));
    fmt.Println(from<slice<byte>>("x"), lit<slice<byte>>(), clone<slice<byte>>(slice<byte>([1, 2])));
    var (ᴛ1, ᴛ2) = either((@string)"s");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = either(slice<byte>("t"u8));
    fmt.Println(ᴛ3, ᴛ4);
    var b = (Buf)slice<byte>((@string)"hello"u8);
    fmt.Println(toText(b), (@string)(slice<byte>)toBuf(slice<byte>("x"u8)), (@string)toCore(b), (@string)(slice<byte>)fromBuf<Buf>(b), (@string)(slice<byte>)fromText<Buf>((@string)"tt"));
    fmt.Println((@string)fromRunes<slice<rune>>("héy"), ((@string)builtin.widen<MyByte, byte>(fromMine<slice<MyByte>>("AB"), elemᴛ0 => (byte)elemᴛ0)), (@string)(slice<byte>)konst<Buf>());
    var s = slice<nint>([1, 2, 3]);
    var i = elems<ints, nint>(s);
    i[0] = 10;
    fmt.Println(s, i.Sum(), core<ints, nint>(i)[0]);
    var j = cross<ints, slice<nint>>(i);
    j[1] = 20;
    fmt.Printf("%v %T %v\n"u8, s, j, cap(core<ints, nint>(i[..1])));
    var c = toBuf(b);
    c[0] = (byte)'j';
    fmt.Println((@string)(slice<byte>)b, (@string)(slice<byte>)same(b));
    Text t = toText(b);
    b[0] = (byte)'c';
    fmt.Println(t, (@string)(slice<byte>)b);
    fmt.Println(core<ints, nint>((ints)default) == nil, elems<ints, nint>(default) == nil, toBuf((Buf)default) == nil, toS(slice<byte>(default)) == ""u8, len(from<Buf>("")), from<Buf>("") == nil);
    fmt.Println(((@string)toCore(append((Buf)default, (byte)'z'))) + toS(slice<byte>("!"u8)));
}

} // end main_package
