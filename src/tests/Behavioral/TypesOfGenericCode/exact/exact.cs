global using Any = object;

namespace go.TypesOfGenericCode;

using fmt = fmt_package;
using static reflect_package;
using reflect = reflect_package;

partial class exact_package {

partial struct S {
    public Any A;
}

internal static void recv(/*<-*/channel<nint> c) { }
internal static void both(channel<nint> c) { }
internal static reflect.Type via<T>() { return f<T, T>(); }
internal static reflect.Type f<T, Tᴺ>() { return TypeFor<Tᴺ>(); }

internal static reflect.Type of<T>(T v) {
    v = v.ΔCopy();

    return TypeOf((v).OrTypedNilOf());
}

partial struct M {
}

internal static void Recv⁔(/*this*/ M _, /*<-*/channel<nint> c) { }
internal static void Both⁔(/*this*/ M _, channel<nint> c) { }

public static partial void Run() {
    var (t, p) = (TypeOf(new S()).Field(0).Type, TypeFor<any>());
    fmt.Println("built", AreEqual(SliceOf(t), SliceOf(p)), AreEqual(SliceOf(t), TypeOf(slice<any>([]))), AreEqual(MapOf(TypeFor<@string>(), t), TypeOf(new map<@string, any>{})), AreEqual(PointerTo(t), PointerTo(p)), AreEqual(ArrayOf(2, t), ArrayOf(2, p)), AreEqual(ChanOf(BothDir, t), ChanOf(BothDir, p)), AreEqual(FuncOf([t], default, false), FuncOf([p], default, false)));
    fmt.Println("assign", SliceOf(t).AssignableTo(SliceOf(p)), SliceOf(p).AssignableTo(SliceOf(t)), SliceOf(t).ConvertibleTo(SliceOf(p)));
    fmt.Println("names", SliceOf(t), AreEqual(SliceOf(t).Elem(), t), AreEqual(SliceOf(t), SliceOf(t)), AreEqual(t, TypeFor<Anyᴅ>()));
    var (r, b) = (TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(recv, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), TypeOf(both));
    fmt.Println("func", AreEqual(r, b), r.AssignableTo(b), b.AssignableTo(r), r.ConvertibleTo(b), AreEqual(b, TypeFor<Action<channel<nint>>>()), AreEqual(r, TypeFor<Action<global::go.golib.RecvChanᴅ<nint>>>()), AreEqual(r, TypeFor<Action<channel<nint>>>()));
    var lr = [GoFunc("Run.func1")] (/*<-*/channel<nint> c) => {
    };
    var lb = [GoFunc("Run.func2")] (channel<nint> c) => {
    };
    fmt.Println("lit", AreEqual(TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(lr, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), r), AreEqual(TypeOf((lb).OrTypedNilFunc()), b), AreEqual(TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(lr, typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), b), AreEqual(TypeOf((lb).OrTypedNilFunc()), r));
    fmt.Println("gen", AreEqual(via<Action<channel<nint>>>(), b), AreEqual(of<Action</*<-*/channel<nint>>>(recv), r), AreEqual(of<Action<channel<nint>>>(both), b), AreEqual(of<Action</*<-*/channel<nint>>>(recv), b), AreEqual(of(lr), TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>(lr, typeof(Action<global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(of(lb), TypeOf((lb).OrTypedNilFunc())));
    var m = TypeOf(new M());
    fmt.Println("method", AreEqual(m.Method(0).Type, m.Method(1).Type), AreEqual(m.Method(0).Type.In(1), m.Method(1).Type.In(1)), AreEqual(TypeOf(global::go.golib.DeclaredType.Of<Action<M, /*<-*/channel<nint>>>(((Action<M, /*<-*/channel<nint>>)(exact_package.Recv⁔)), typeof(Action<M, global::go.golib.RecvChanᴅ<nint>>))), TypeOf(((Action<M, channel<nint>>)(exact_package.Both⁔)))), AreEqual(TypeOf(global::go.golib.DeclaredType.Of<Action</*<-*/channel<nint>>>([GoWrapper("M.Recv-fm")] (/*<-*/channel<nint> p1) => new M().Recv(p1), typeof(Action<global::go.golib.RecvChanᴅ<nint>>))), r), AreEqual(TypeOf([GoWrapper("M.Both-fm")] (channel<nint> p1) => new M().Both(p1)), b));
}

} // end exact_package
