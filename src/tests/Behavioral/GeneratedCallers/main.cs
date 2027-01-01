namespace go;

using fmt = fmt_package;
using Δos = os_package;
using exec = go.os.exec_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using template = text.template_package;
using System.Runtime.CompilerServices;
using go.os;
using text;
using Δio = io_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static partial void who(@string msg) {
    var pc = new slice<uintptr>(40);
    var fs = runtime.CallersFrames(pc.slice(0, runtime.Callers(2, pc)));
    slice<@string> s = default;
    for (;;) {
        var (f, more) = fs.Next();
        if (f.Function == "runtime.main"u8 || !more) {
            break;
        }
        @string name = f.Function;
        if (strings.HasPrefix(name, "text/template.")) {
            name = "text/template";
        }
        if (len(s) == 0 || s[len(s) - 1] != name) {
            s = append(s, name);
        }
    }
    fmt.Println(msg, strings.Join(s, " < "));
}

partial interface Sink {
    nint Info(@string msg);
}

partial struct Ref {
    internal nint n;
}

public static partial nint Info(this ref Ref r, @string msg) {
    who(msg);
    return r.n;
}

public static partial nint Many(this ref Ref r, @string msg, params ꓸꓸꓸnint _ʗp) {
    who(msg);
    return r.n;
}

partial struct Val {
    internal nint n;
}

public static partial nint Info(this Val v, @string msg) {
    who(msg);
    return v.n;
}

partial struct Emb {
    /*embed*/ public ж<Ref> Ref;
}

public partial interface callP_P<E> /*dyn*/ :
    Sink
{
    //  Type constraints: *E
    // Derived operators: none
}

internal static partial nint callP<E, PΔcallP_P>(ж<E> p)
    /* where P : callP_P<E> (erased: P renders as ж<E>) */
    where PΔcallP_P : struct, callP_PΔshape<ж<E>, E>
{
    return PΔcallP_P.Info(p, "a pointer term") + PΔcallP_P.Info(p, "again");
}

internal static partial nint callT<T>(T t)
    where T : Sink
{ return t.Info("a type parameter"); }

partial struct List<E, PΔcallP_P>
    /* where P : callP_P<E> (erased: P renders as ж<E>) */
    where PΔcallP_P : struct, callP_PΔshape<ж<E>, E>
{
    internal slice<ж<E>> all;
}

internal static partial void each<E, PΔcallP_P>(this ref List<E, PΔcallP_P> l)
    /* where P : callP_P<E> (erased: P renders as ж<E>) */
    where PΔcallP_P : struct, callP_PΔshape<ж<E>, E>
{
    foreach (var (_, p) in range(l.all)) {
        PΔcallP_P.Info(p, "a method of a generic type");
    }
}

internal static partial void plain(@string msg) { who(msg); }

internal static partial void many(@string msg, params ꓸꓸꓸnint _ʗp) { who(msg); }

internal static slice<reflect.Value> values(@string s, params ꓸꓸꓸany moreʗp) {
    var more = moreʗp.sslice();

    var v = slice<reflect.Value>([reflect.ValueOf(s)]);
    foreach (var (_, m) in range(more)) {
        v = append(v, reflect.ValueOf(m));
    }
    return v;
}

internal static partial void main() {
    var r = Ꮡ(new Ref(1));
    fmt.Println(callP<Ref, RefжcallP_PΔshape>(r), callT<RefжSinkᴾ>(r), callT(new Val(2)));
    (Ꮡ(new List<Ref, RefжcallP_PΔshape>([r]))).each();

    reflect.ValueOf(r.OrTypedNil()).MethodByName("Info").Call(values("pointer receiver"));
    reflect.ValueOf(new Val(2)).MethodByName("Info").Call(values("value receiver"));
    reflect.ValueOf(new Emb(r)).MethodByName("Info").Call(values("promoted"));
    reflect.ValueOf(r.OrTypedNil()).MethodByName("Many").Call(values("variadic", (nint)1, (nint)2));
    reflect.ValueOf(r.OrTypedNil()).MethodByName("Many").CallSlice(values("variadic, CallSlice", slice<nint>([1, 2])));
    var f = reflect.ValueOf(r.OrTypedNil()).MethodByName("Info").Interface()._ᶠ<Func<@string, nint>>();
    f("a func from Interface");
    var (m, _) = reflect.TypeOf(r.OrTypedNil()).MethodByName("Info");
    m.Func.Call(appendꓸꓸꓸ(slice<reflect.Value>([reflect.ValueOf(r.OrTypedNil())]), values("Type.Method")));
    ref var s = ref heap<Sink>(out var Ꮡs);

    s = new RefжSink(r);
    reflect.ValueOf(Ꮡs).Elem().MethodByName("Info").Call(values("interface"));
    reflect.ValueOf(plain).Call(values("function"));
    reflect.ValueOf(((Actionꓸꓸꓸ<@string, nint>)(many))).Call(values("variadic function", (nint)1));
    reflect.ValueOf(r.Info).Call(values("method value"));
    reflect.ValueOf([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (@string sΔ1) => {
        who(sΔ1);
    }).Call(values("literal"));
    var made = reflect.MakeFunc(reflect.TypeOf(plain), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] (slice<reflect.Value> a) => {
        who(a[0].String());
        return default;
    });
    made.Interface()._ᶠ<Action<@string>>()("MakeFunc");
    made.Call(values("MakeFunc, Call"));

    var (ᴛ1, ᴛ2) = template.New("t").Parse("{{.Info \"template\"}}\n");
    template.Must(ᴛ1, ᴛ2).Execute(new Δos.FileжWriter(Δos.Stdout), r.OrTypedNil());

    if (Δos.Getenv("GENERATED_CALLERS") != ""u8) {
        return;
    }
    var (exe, err) = Δos.Executable();
    if (err != nil) {
        fmt.Println(err);
        return;
    }
    var cmd = exec.Command(exe);
    cmd.Env = append(Δos.Environ(), (@string)"GENERATED_CALLERS=1", (@string)"DOTNET_TieredCompilation=0");
    (var @out, err) = cmd.CombinedOutput();
    fmt.Println("optimized", err);
    fmt.Print((@string)@out);
}

} // end main_package
