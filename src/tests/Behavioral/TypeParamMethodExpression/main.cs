namespace go;

using fmt = fmt_package;
using strconv = strconv_package;

partial class main_package {

partial interface Stringer {
    @string String();
}

partial struct ID /*num:nint*/;

public static @string String(this ID i) { return "id"u8 + strconv.Itoa((nint)i); }

partial struct Name {
    internal @string s;
}

public static @string String(this Name n) { return "name:"u8 + n.s; }

partial struct Ref {
    internal nint n;
}

public static @string String(this ref Ref r) { return "ref"u8 + strconv.Itoa(r.n); }

partial interface Sizer {
    nint Size(nint scale);
}

partial struct Box {
    internal nint w;
}

public static nint Size(this Box b, nint scale) { return b.w * scale; }

public static partial slice<@string> Names<T, TΔStringer>(slice<T> xs)
    where TΔStringer : struct, StringerΔshape<T>
{
    var f = ((Func<T, @string>)([GoWrapper("Names[...].T.String")] (p0) => TΔStringer.String(p0)));
    var @out = new slice<@string>(0, len(xs));
    foreach (var (_, x) in range(xs)) {
        @out = append(@out, f(x));
    }
    return @out;
}

public static partial @string Apply<T>(T x)
    where T : fmt.Stringer
{ return ((Func<T, @string>)([GoWrapper("Apply[...].T.String")] (p0) => p0.String()))(x); }

public static partial nint Total<T>(slice<T> xs, nint scale)
    where T : Sizer
{
    var size = ((Func<T, nint, nint>)([GoWrapper("Total[...].T.Size")] (p0, p1) => p0.Size(p1)));
    nint sum = 0;
    foreach (var (_, x) in range(xs)) {
        sum += size(x, scale);
    }
    return sum;
}

partial struct Bag<T, TΔStringer>
    where TΔStringer : struct, StringerΔshape<T>
{
    internal slice<T> xs;
}

internal static partial slice<@string> Names⁔<T, TΔStringer>(/*this*/ Bag<T, TΔStringer> b)
    where TΔStringer : struct, StringerΔshape<T>
{
    var f = ((Func<T, @string>)([GoWrapper("Bag[...].Names.T.String")] (p0) => TΔStringer.String(p0)));
    var @out = new slice<@string>(0, len(b.xs));
    foreach (var (_, x) in range(b.xs)) {
        @out = append(@out, f(x));
    }
    return @out;
}

internal static partial @string First⁔<T, TΔStringer>(/*this*/ Bag<T, TΔStringer> b)
    where TΔStringer : struct, StringerΔshape<T>
{ return ((Func<T, @string>)([GoWrapper("Bag[...].First.T.String")] (p0) => TΔStringer.String(p0)))(b.xs[0]); }

internal static void main() {
    fmt.Println(Names<ID, StringerΔshapeOf<ID>>(slice<ID>([1, 2])), Names<Name, StringerΔshapeOf<Name>>(slice<Name>([new("a")])), Names<ж<Ref>, RefжStringerΔshape>(slice<ж<Ref>>([Ꮡ(new Ref(3))])));
    fmt.Println(Apply((ID)7), Apply(new Name("b")), Apply<fmt.Stringer>((ID)8));
    fmt.Println(Total(slice<Box>([new(2), new(3)]), 10));
    var refs = new Bag<ж<Ref>, RefжStringerΔshape>([Ꮡ(new Ref(4)), Ꮡ(new Ref(5))]);
    var ids = new Bag<ID, StringerΔshapeOf<ID>>([6]);
    fmt.Println(refs.Names(), refs.First(), ids.Names(), ids.First());
}

} // end main_package
