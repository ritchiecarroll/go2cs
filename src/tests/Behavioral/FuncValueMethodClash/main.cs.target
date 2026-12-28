namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;

partial class main_package {

partial struct T {
}

internal static @string Run⁔(/*this*/ T _) { return "method"; }

public static @string Run() { return "func"; }

internal static partial @string use(Func<@string> f) { return f(); }

internal static partial @string show(any v) {
    var t = reflect.TypeOf(v);
    return fmt.Sprintf("%s in=%d out=%d"u8, t.Kind(), t.NumIn(), t.NumOut());
}

internal static any retAny() { return Run; }

internal static partial void main() {
    var a = Run;
    Func<@string> b = Run;
    fmt.Println("same := ", a(), "| var = ", b());
    fmt.Println("same any:", show(Run));
    _ = (Func<@string>)(Run);

    var c = time.After;
    Func<time.Duration, /*<-*/channel<time.Time>> d = time.After;
    fmt.Println("imported := ", show(global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(c, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>))), "| var = ", show(global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(d, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>))));
    fmt.Println("imported any:", show(global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(time.After, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>))));
    _ = (Func<time.Duration, /*<-*/channel<time.Time>>)(time.After);

    any f = Run;
    any h = default;
    h = global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(time.After, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>));
    var g = slice<any>([global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(time.After, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>)), Run]);
    fmt.Println("slots:", show(f), "|", show(h), "|", show(g[0]), "|", show(g[1]), "|", show(retAny()));

    Func<@string> e = Run;
    fmt.Println("control:", e(), use(Run), new T().Run());
}

} // end main_package
