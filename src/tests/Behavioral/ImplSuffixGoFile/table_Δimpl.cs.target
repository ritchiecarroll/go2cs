namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct counts /*num:nint*/;

internal static counts three => 3;

partial struct ASCII /*@string*/;

partial interface Encoder {
    void Add(@string k);
}

partial struct enc {
    internal @string @out;
}

internal static void Add(this ref enc e, @string k) { e.@out += k; }

internal partial struct run_tests /*dyn*/ {
    internal @string desc;
    internal Action<Encoder> f;
}

internal static partial void run() {
    var tests = new run_tests[]{
        new("positional", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("run.func1")] (Encoder e) => {
            e.Add("a");
        }),
        new(desc: "named", f: [MethodImpl(MethodImplOptions.NoInlining), GoFunc("run.func2")] (Encoder e) => {
            e.Add("b");
        })
    }.slice();
    foreach (var (_, tt) in range(tests)) {
        var e = Ꮡ(new enc());
        tt.f(new encжEncoder(e));
        fmt.Println(tt.desc, e.@out);
    }
}

} // end main_package
