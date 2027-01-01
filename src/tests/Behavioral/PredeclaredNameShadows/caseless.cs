namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

public partial struct 世界 {
    internal nint n;
    internal @string 名前;
}

internal static nint 挨拶(this 世界 w) { return w.n; }
internal static void 足す(this ref 世界 w, nint k) { w.n += k; }
public static @string String(this 世界 w) { return w.名前; }

internal static 世界 作る(nint n) { return new 世界(n, "名"); }

public partial interface 話す {
    nint 挨拶();
}

public partial struct 数 /*num:nint*/;

internal static 数 倍(this 数 c) { return c * 2; }

internal delegate nint 関数(世界 _);

internal static partial nint 呼ぶ(this 関数 f, 世界 w) { return f(w); }

partial struct Outer {
    /*embed*/ internal 世界 世界;
    public 数 Extra;
}

partial struct 箱<T> {
    internal T v;
}

internal static T 中<T>(this 箱<T> b) { return b.v.ΔCopy(); }

internal static 世界 全体 = 作る(1);

internal static UntypedInt 定数 => 7;

public static 話す Make(世界 w) { return w; }

internal static partial void caseless() {
    var w = 作る(2);
    w.足す(3);
    fmt.Println(w.挨拶(), w, 全体.n, (nint)(定数));
    話す s = w;
    fmt.Println(s.挨拶(), Make(w).挨拶());
    var o = new Outer(w, 4);
    o.世界.足す(1);
    fmt.Println(o.挨拶(), o.Extra.倍(), new 関数(((Func<世界, nint>)(main_package.挨拶))).呼ぶ(w), new 箱<nint>(8).中());
    var (f, _) = reflect.TypeOf(w).FieldByName("名前");
    fmt.Println(f.PkgPath != ""u8, f.IsExported(), reflect.TypeOf(o).Field(0).IsExported());
    reflected();
}

partial struct mixed {
    internal nint n;
}

internal static nint Upper(this mixed m) { return m.n; }
internal static nint lower(this mixed m) { return m.n + 1; }
internal static nint 無(this mixed m) { return m.n + 2; }
internal static nint Écrit(this mixed m) { return m.n + 3; }

partial interface mixer {
    nint Upper();
    nint lower();
    nint 無();
}

internal static partial void reflected() {
    var m = new mixed(1);
    var t = reflect.TypeOf(m);
    fmt.Println(t.NumMethod(), t.Method(0).Name, t.Method(1).Name, m.lower(), m.無());
    foreach (var (_, name) in range(slice<@string>(["Upper", "lower", "無", "Écrit"]))) {
        var (method, ok) = t.MethodByName(name);
        fmt.Println(name, ok, method.IsExported(), reflect.ValueOf(m).MethodByName(name).IsValid());
    }

    ref var x = ref heap<mixer>(out var Ꮡx);

    x = m;
    var v = reflect.ValueOf(Ꮡx).Elem();
    fmt.Println(v.Type().NumMethod());
    foreach (var i in range(v.Type().NumMethod())) {
        var method = v.Type().Method(i);
        fmt.Println(method.Name, method.IsExported(), method.PkgPath, called(v.Method(i)));
    }
}

internal static @string /*result*/ called(reflect.Value method) { @string result = default; GoFrame ᒐ = default; try {
    defer([GoFunc("called.func1")] () => {
        var r = recover(); if (r != nil) {
            result = fmt.Sprint("panic: ", r);
        }
    }, ref ᒐ);
    result = fmt.Sprint(method.Call(default)[0]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return result; }

} // end main_package
