namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using @unsafe = unsafe_package;
using other = FuncPointerIdentity.other_package;
using FuncPointerIdentity;

partial class main_package {

partial struct server {
    internal @string name;
}

internal static @string Open(this ref server s) { return s.name + " open"u8; }
internal static @string Close(this ref server s) { return s.name + " close"u8; }
internal static @string Name(this server s) { return s.name; }

partial interface opener {
    @string Open();
}

internal delegate @string handler();

internal static @string start() { return "start"; }
internal static @string stop() { return "stop"; }

internal static @string begin() { return "start"; }

internal static T same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

internal static partial Func<nint> counter(nint n) {
    return [GoFunc("counter.func1")] () => {
        n++;
        return n;
    };
}

internal static partial Func<nint, nint> adder() { return [GoFunc("adder.func1")] (nint x) => x + 1; }

internal static uintptr pc(any f) { return reflect.ValueOf(f).Pointer(); }

internal static @string name(any f) { return runtime.FuncForPC(pc(f)).Name(); }

internal static uintptr word(Func<@string> fʗp) {
    ref var f = ref heap(fʗp, out var Ꮡf);

    return (uintptr)GoFuncCookie.Of(f);
}

internal static void main() {
    var f = start;
    var g = start;
    fmt.Println("plain:", pc((f).OrTypedNilFunc()) == pc((g).OrTypedNilFunc()), pc(start) == pc(start), pc(start) != 0);
    fmt.Println("different:", pc(start) == pc(stop), pc(start) == pc(begin), pc(stop) == pc(begin));

    var (a, b) = (Ꮡ(new server("a")), Ꮡ(new server("b")));
    fmt.Println("method value:", pc(a.Open) == pc(a.Open), pc(a.Open) == pc(b.Open));
    fmt.Println("methods differ:", pc(a.Open) == pc(a.Close), pc(a.Open) == pc(((Func<ж<server>, @string>)(main_package.Open))));
    fmt.Println("method expression:", pc(((Func<ж<server>, @string>)(main_package.Open))) == pc(((Func<ж<server>, @string>)(main_package.Open))), pc(((Func<ж<server>, @string>)(main_package.Open))) == pc(((Func<ж<server>, @string>)(main_package.Close))), pc(((Func<server, @string>)(main_package.Name))) == pc(((Func<server, @string>)(main_package.Name))));

    opener i = new serverжopener(a), j = new serverжopener(b);
    fmt.Println("through an interface:", pc(i.Open) == pc(j.Open));

    var (open, inst) = other.Taken();
    fmt.Println("another package:", pc((open).OrTypedNilFunc()) == pc(other.Open), pc(strings.ToUpper) == pc(strings.ToUpper), pc(strings.ToUpper) == pc(strings.ToLower));
    fmt.Println("instantiation:", pc((inst).OrTypedNilFunc()) == pc(other.Same<nint>), pc(same<nint>) == pc(same<nint>), pc(same<@string>) == pc(same<@string>), pc(same<nint>) == pc(same<@string>));

    var (c, d) = (counter(1), counter(10));
    fmt.Println("closure:", pc((c).OrTypedNilFunc()) == pc((d).OrTypedNilFunc()), pc((adder()).OrTypedNilFunc()) == pc((adder()).OrTypedNilFunc()), c(), d(), c());

    var h = new handler(start);
    fmt.Println("defined func type:", pc((h).OrTypedNilFunc()) == pc(start), pc(new handler(stop)) == pc((h).OrTypedNilFunc()));

    var table = new map<uintptr, @string>{};
    foreach (var (_, fΔ1) in range(slice<Func<@string>>([start, stop, begin, other.Open, a.Open, a.Close]))) {
        table[pc((fΔ1).OrTypedNilFunc())] = name((fΔ1).OrTypedNilFunc());
    }
    var evalᴛ1 = len(table);
    var evalᴛ2 = pc(start);
    var evalᴛ3 = pc(stop);
    var evalᴛ4 = pc(begin);
    var evalᴛ5 = pc(other.Open);
    var evalᴛ6 = pc(b.Open);
    var evalᴛ7 = pc(b.Close);
    fmt.Println("table:", evalᴛ1, table[evalᴛ2], table[evalᴛ3], table[evalᴛ4], table[evalᴛ5], table[evalᴛ6], table[evalᴛ7]);

    var first = pc(start);
    var stable = true;
    foreach (var k in range(200)) {
        if (k % 50 == 0) {
            runtime.GC();
        }
        stable = stable && pc(start) == first && pc(b.Close) == pc(a.Close);
    }
    fmt.Println("stable:", stable, runtime.FuncForPC(first).Name(), runtime.FuncForPC(first) == runtime.FuncForPC(pc(start)));

    fmt.Println("names:", name(start), name(a.Open), name(((Func<ж<server>, @string>)(main_package.Open))), name(((Func<server, @string>)(main_package.Name))), name(other.Open), name(strings.ToUpper));

    var v = reflect.ValueOf(start);
    fmt.Println("printed:", fmt.Sprintf("%p"u8, start) == fmt.Sprintf("%p"u8, (f).OrTypedNilFunc()), fmt.Sprintf("%p"u8, start) == fmt.Sprintf("%#x"u8, pc(start)), (uintptr)v.UnsafePointer() == v.Pointer());

    var m = reflect.ValueOf(a.OrTypedNil());
    fmt.Println("reflect method:", m.Method(1).Pointer() == reflect.ValueOf(b.OrTypedNil()).Method(1).Pointer(), m.MethodByName("Open").Pointer() == m.MethodByName("Open").Pointer());

    fmt.Println("word:", word(start) == word(f), word(start) == word(stop), word(start) == word(begin));

    Action none = default;
    fmt.Println("nil:", pc((none).OrTypedNilFunc()));
}

} // end main_package
