namespace go;

using fmt = fmt_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸfmtꓸStringer = variadic<fmt_package.Stringer>;

partial class mt_package {

partial struct label /*@string*/;

internal static @string String⁔(/*this*/ label l) { return "label "u8 + ((@string)l); }

internal static partial @string apply(Func<fmt.Stringer, @string> f, fmt.Stringer v) { return f(v); }

internal static nint join(params ꓸꓸꓸfmtꓸStringer allʗp) {
    var all = allʗp.sslice();

    return len(all);
}

public static partial void Run() {
    var show = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func1")] @string (fmt.Stringer s) => s.String();
    fmt.Println(apply(show, (label)(@string)"a"));

    var byName = new map<@string, fmt.Stringer>{["b"] = ((label)(@string)"b")};
    fmt.Println(byName["b"]);

    slice<Action<ж<strings.Builder>, fmt.Stringer>> writers = default;
    writers = append(writers, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2")] (ж<strings.Builder> w, fmt.Stringer s) => {
        w.WriteString(s.String());
    });

    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    writers[0](Ꮡb, (label)(@string)"c");
    fmt.Println(b.String());

    fmt.Println(join((label)(@string)"d", (label)(@string)"e"));
}

} // end mt_package
