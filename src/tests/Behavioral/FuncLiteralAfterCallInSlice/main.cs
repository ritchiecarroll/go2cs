namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface shape {
    nint Area();
    @string Name();
}

partial struct square {
    internal nint side;
}

internal static nint Area(this square s) { return s.side * s.side; }
internal static @string Name(this square s) { return "square"; }
internal static square Scale(this square s, nint by) { return new square(s.side * by); }

partial struct table {
    internal slice<Func<shape, nint>> calls;
}

partial struct calc {
    internal slice<nint> by;
}

internal static Func<shape, nint> times⁔(/*this*/ calc c, nint i) {
    var cʗ1 = c;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("calc.times.func1")] (shape s) => s.Area() * cʗ1.by[i];
}

internal static Func<shape, nint> times(nint n) { return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("times.func1")] (shape s) => n * s.Area(); }

internal static partial nint @double(shape s) { return 2 * s.Area(); }

internal static partial nint /*total*/ apply(shape s, params variadic<Func<shape, nint>> fsʗp) {
    nint total = default;
    var fs = fsʗp.sslice();

    foreach (var (_, f) in range(fs)) {
        total += f(s);
    }
    return total;
}

internal static partial void main() {
    ref var s = ref heap<square>(new square(3), out var Ꮡs);
    var calls = slice<Func<shape, nint>>([((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area())), @double]);
    fmt.Println(len(calls), calls[0](s), calls[1](s));

    var names = slice<Func<shape, @string>>([((Func<shape, @string>)([GoWrapper("shape.Name")] (p0) => builtin.wrapperRecv(p0).Name()))]);
    fmt.Println(names[0](s));

    var pair = new Func<shape, nint>[]{((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area())), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (shape v) => -v.Area()}.array();
    fmt.Println(pair[0](s), pair[1](s));

    var ns = slice<nint>([5, 7]);
    var afterCall = new Func<shape, nint>[]{times(ns[0]), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] (shape v) => v.Area() + 1}.slice();
    fmt.Println(afterCall[0](s), afterCall[1](s));

    var c = new calc(ns);
    var afterMethod = new Func<shape, nint>[]{@double, c.times(ns[0] - 4), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] (shape v) => v.Area() + 2}.array();
    fmt.Println(afterMethod[0](s), afterMethod[1](s), afterMethod[2](s));

    var last = new Func<shape, nint>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] (shape v) => v.Area() + 3, times(ns[1]), ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))}.slice();
    fmt.Println(last[0](s), last[1](s), last[2](s));

    var between = slice<Func<shape, nint>>([@double, ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area())), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] (shape v) => v.Area() + 4]);
    fmt.Println(between[0](s), between[1](s), between[2](s));

    var evalᴛ1 = times(ns[1]);
    fmt.Println(apply(s, new Func<shape, nint>[]{evalᴛ1, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] (shape v) => -v.Area()}.slice().ꓸꓸꓸ));

    var padded = array<Func<shape, nint>>(3, [((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))]);
    fmt.Println(padded[0](s), padded[2] == nil);

    var pointers = slice<Func<ж<square>, nint>>([((Func<ж<square>, nint>)([GoWrapper("(*square).Area")] (p0) => main_package.Area(builtin.panicwrapRecv(p0, "value method main.square.Area called using nil *square pointer").Value)))]);
    fmt.Println(pointers[0](Ꮡs));

    var scales = slice<Func<square, nint, square>>([((Func<square, nint, square>)(main_package.Scale))]);
    fmt.Println(scales[0](s, 2));

    var nested = slice<slice<Func<shape, nint>>>([[((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))], [@double, ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))]]);
    fmt.Println(nested[0][0](s), nested[1][0](s), nested[1][1](s));

    var t = new table(calls: [((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))]);
    fmt.Println(t.calls[0](s));

    var second = slice<Func<shape, nint>>([@double, ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))]);
    fmt.Println(second[1](s));

    var keyed = new slice<Func<shape, nint>>(2){[1] = ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))};
    fmt.Println(keyed[0] == nil, keyed[1](s));

    fmt.Println(apply(s, slice<Func<shape, nint>>([((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area())), @double]).ꓸꓸꓸ), apply(s, ((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))));

    var m = new map<@string, slice<Func<shape, nint>>>{["area"] = [((Func<shape, nint>)([GoWrapper("shape.Area")] (p0) => builtin.wrapperRecv(p0).Area()))]};
    fmt.Println(m["area"][0](s));
}

} // end main_package
