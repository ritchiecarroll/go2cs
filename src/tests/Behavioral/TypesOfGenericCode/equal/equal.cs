global using Any = object;

namespace go.TypesOfGenericCode;

using fmt = fmt_package;
using reflect = reflect_package;

partial class equal_package {

partial struct Box<T> {
    public T V;
}

internal static reflect.Type Type⁔<T>(/*this*/ Box<T> b) { return reflect.TypeFor<T>(); }
internal static bool Is⁔<T>(/*this*/ Box<T> b, reflect.Type t) { return AreEqual(reflect.TypeFor<T>(), t); }

internal static reflect.Type Of⁔<T>(/*this*/ Box<T> b) {
    b = b.ΔClone();

    return reflect.TypeOf((b.V.ΔCopy()).OrTypedNilOf());
}

internal static reflect.Type f<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }

internal static reflect.Type of<T>(T v) {
    v = v.ΔCopy();

    return reflect.TypeOf((v).OrTypedNilOf());
}

internal static reflect.Type via<T>() { return f<T, T>(); }
internal static reflect.Type sl<T>() { return f<slice<T>, slice<T>>(); }
internal static reflect.Type mapOf<K, V>() { return reflect.TypeFor<map<K, V>>(); }

internal static bool has<T>(any x) {
    var (_, ok) = x._<T>(ᐧ, []);
    return ok;
}

internal static bool viaHas<T>(any x) { return has<T>(x); }

internal static bool Has⁔<T>(/*this*/ Box<T> b, any x) {
    var (_, ok) = x._<T>(ᐧ, []);
    return ok;
}

public static partial void Run() {
    var t = reflect.TypeOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));
    var a = reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>)));
    var b = new Box<slice</*<-*/channel<nint>>>();
    var c = new Box<slice<Any>>();
    fmt.Println("f", AreEqual(f<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>(), t), AreEqual(f<slice<Any>, slice<Anyᴅ>>(), a));
    fmt.Println("of", AreEqual(of(slice</*<-*/channel<nint>>([])), t), AreEqual(of(slice<Any>([])), a));
    fmt.Println("via", AreEqual(via<slice</*<-*/channel<nint>>>(), t), AreEqual(via<slice<Any>>(), a));
    fmt.Println("sl", AreEqual(sl</*<-*/channel<nint>>(), t), AreEqual(sl<Any>(), a));
    fmt.Println("Is", b.Is(t), c.Is(a));
    fmt.Println("Type", AreEqual(b.Type(), t), AreEqual(c.Type(), a));
    fmt.Println("Of", AreEqual(b.Of(), t), AreEqual(c.Of(), a), AreEqual(reflect.TypeOf(global::go.golib.DeclaredType.Of(b.V, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), t));
    fmt.Println("map", AreEqual(mapOf<@string, /*<-*/channel<nint>>(), reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, /*<-*/channel<nint>>{}, typeof(map<@string, global::go.golib.RecvChanᴅ<nint>>)))), AreEqual(mapOf<@string, Any>(), reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, Any>{}, typeof(map<@string, Anyᴅ>)))));
    fmt.Println("mapT", AreEqual(mapOf<@string, slice<Any>>(), reflect.TypeOf(global::go.golib.DeclaredType.Of(new map<@string, slice<Any>>{}, typeof(map<@string, slice<Anyᴅ>>)))));
    var fv = f<slice</*<-*/channel<nint>>, slice<global::go.golib.RecvChanᴅ<nint>>>;
    var gv = f<slice<Any>, slice<Anyᴅ>>;
    fmt.Println("fv", AreEqual(fv(), t), AreEqual(gv(), a));
    var tv = reflect.TypeFor<@string>;
    var uv = reflect.TypeFor<slice<Anyᴅ>>;
    fmt.Println("tv", AreEqual(tv(), reflect.TypeOf("")), AreEqual(uv(), a));
    var bv = ((Func<Box<slice</*<-*/channel<nint>>>, reflect.Type>)(equal_package.Type⁔));
    var cv = ((Func<Box<slice<Any>>, reflect.Type>)(equal_package.Type⁔));
    fmt.Println("bv", AreEqual(bv(b), t), AreEqual(cv(c), a));
    fmt.Println("has", has<slice</*<-*/channel<nint>>>(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), viaHas<slice</*<-*/channel<nint>>>(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), b.Has(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))));
    fmt.Println("hasA", has<slice<Any>>(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), viaHas<slice<Any>>(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))), c.Has(global::go.golib.DeclaredType.Of(slice<Any>([]), typeof(slice<Anyᴅ>))));
    var m = new map<reflect.Type, @string>{[t] = "recv", [a] = "any"};
    var evalᴛ1 = via<slice</*<-*/channel<nint>>>();
    var evalᴛ2 = b.Type();
    var evalᴛ3 = c.Type();
    var evalᴛ4 = reflect.TypeOf(global::go.golib.DeclaredType.Of(b.V, typeof(slice<global::go.golib.RecvChanᴅ<nint>>)));
    fmt.Println("m", m[evalᴛ1], m[evalᴛ2], m[evalᴛ3], m[evalᴛ4]);
    var (f1, f2) = (AreEqual(reflect.TypeOf(b).Field(0).Type, t), AreEqual(reflect.TypeOf(c).Field(0).Type, a));
    fmt.Println("field", f1, f2);
}

} // end equal_package
