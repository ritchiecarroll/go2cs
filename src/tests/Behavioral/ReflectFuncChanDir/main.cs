namespace go;

using context = context_package;
using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;

partial class main_package {

partial struct R {
}

public static bool Equal(this R _, /*<-*/channel<bool> y) { return true; }

partial struct S {
    internal nint n;
}

public static void Feed(this ref S s, channel/*<-*/<nint> c) { s.n++; }

partial interface Notifier {
    /*<-*/channel<EmptyStruct> Done();
}

partial struct AssignD /*<-chan bool*/;

public static bool Equal(this AssignD x, /*<-*/channel<bool> y) { return true; }

internal static void recvLocal(/*<-*/channel<nint> c) { }
internal static void bidiLocal(channel<nint> c) { }
internal static void sendOnly(channel/*<-*/<@string> c) { }
internal static (/*<-*/channel<nint>, error) two() { return (default, default); }
internal static /*<-*/channel<bool> mixed(nint a, channel/*<-*/<nint> c) { return default; }

internal static void nestedDir(channel/*<-*/</*<-*/channel<nint>> c) { }

internal static partial void main() {
    Func<time.Duration, /*<-*/channel<time.Time>> after = time.After;
    fmt.Println("func value:", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(after, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>))), reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<time.Duration, /*<-*/channel<time.Time>>>(after, typeof(Func<time.Duration, global::go.golib.RecvChanᴅ<time.Time>>))).Out(0).ChanDir());

    fmt.Println("recv param:", reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recvLocal, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recvLocal, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))).In(0).ChanDir());
    fmt.Println("send param:", reflect.TypeOf(global::go.golib.DeclaredType.Of<Action<channel/*<-*/<@string>>>(sendOnly, typeof(Action<global::go.golib.SendChanᴅ<@string>>))), reflect.TypeOf(global::go.golib.DeclaredType.Of<Action<channel/*<-*/<@string>>>(sendOnly, typeof(Action<global::go.golib.SendChanᴅ<@string>>))).In(0).ChanDir());
    fmt.Println("results:", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<(/*<-*/channel<nint>, error)>>(two, typeof(Func<(global::go.golib.RecvChanᴅ<nint>, error)>))), "|", reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<nint, channel/*<-*/<nint>, /*<-*/channel<bool>>>(mixed, typeof(Func<nint, global::go.golib.SendChanᴅ<nint>, global::go.golib.RecvChanᴅ<bool>>))));

    var (done, _) = reflect.TypeOf((ж<context.Context>)nil).Elem().MethodByName("Done");
    fmt.Println("interface method:", done.Type, done.Type.Out(0).ChanDir());

    var (nd, _) = reflect.TypeOf((ж<Notifier>)nil).Elem().MethodByName("Done");
    fmt.Println("own interface method:", nd.Type, nd.Type.Out(0).ChanDir());

    var (eq, _) = reflect.TypeOf(new R()).MethodByName("Equal");
    fmt.Println("value method:", eq.Type, eq.Type.In(1).ChanDir());

    var (feed, _) = reflect.TypeOf(Ꮡ(new S())).MethodByName("Feed");
    fmt.Println("pointer method:", feed.Type, feed.Type.In(1).ChanDir());

    fmt.Println("identical:", AreEqual(reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recvLocal, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), reflect.TypeOf(bidiLocal)));
    fmt.Println("assignable:", reflect.TypeOf(bidiLocal).AssignableTo(reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recvLocal, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))));
    fmt.Println("convertible:", reflect.TypeOf(bidiLocal).ConvertibleTo(reflect.TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recvLocal, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))));

    var (ad, _) = reflect.TypeOf((AssignD)default).MethodByName("Equal");
    fmt.Println("named recv to param:", reflect.TypeOf((AssignD)default).AssignableTo(ad.Type.In(1)));

    Func</*<-*/channel<nint>> h = default;
    h = reflect.MakeFunc(reflect.TypeOf(global::go.golib.DeclaredType.Of<Func</*<-*/channel<nint>>>(h, typeof(Func<global::go.golib.RecvChanᴅ<nint>>))), [GoFunc("main.func1")] (slice<reflect.Value> _Δp0) => slice<reflect.Value>([reflect.ValueOf(new channel<nint>(0))])).Interface().AsGoType(typeof(Func<global::go.golib.RecvChanᴅ<nint>>))._ᶠ<Func</*<-*/channel<nint>>>();
    fmt.Println("makefunc:", h() != nil);
    _ = (Action<channel/*<-*/</*<-*/channel<nint>>>)(nestedDir);
}

} // end main_package
