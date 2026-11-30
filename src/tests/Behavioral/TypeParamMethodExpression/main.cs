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

public static slice<@string> Names<T>(slice<T> xs)
    where T : Stringer
{
    var f = ((Func<T, @string>)((p0) => builtin.wrapperRecv(p0).String()));
    var @out = new slice<@string>(0, len(xs));
    foreach (var (_, x) in range(xs)) {
        @out = append(@out, f(x));
    }
    return @out;
}

public static @string Apply<T>(T x)
    where T : fmt.Stringer
{ return ((Func<T, @string>)((p0) => builtin.wrapperRecv(p0).String()))(x); }

public static nint Total<T>(slice<T> xs, nint scale)
    where T : Sizer
{
    var size = ((Func<T, nint, nint>)((p0, p1) => builtin.wrapperRecv(p0).Size(p1)));
    nint sum = 0;
    foreach (var (_, x) in range(xs)) {
        sum += size(x, scale);
    }
    return sum;
}

internal static void main() {
    fmt.Println(Names(slice<ID>([1, 2])), Names(slice<Name>([new("a")])), Names(builtin.widen<ж<Ref>, Stringer>(slice<ж<Ref>>([Ꮡ(new Ref(3))]), elemᴛ0 => new RefжStringer(elemᴛ0))));
    fmt.Println(Apply((ID)7), Apply(new Name("b")), Apply<fmt.Stringer>((ID)8));
    fmt.Println(Total(slice<Box>([new(2), new(3)]), 10));
}

} // end main_package
