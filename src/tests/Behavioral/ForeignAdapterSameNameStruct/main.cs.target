namespace go;

using api = ForeignAdapterSameNameStruct.api_package;
using impl = ForeignAdapterSameNameStruct.impl_package;
using ForeignAdapterSameNameStruct;

partial class main_package {

partial struct SinkImpl {
    public nint Base;
}

internal static ж<SinkImpl> local;

public static nint Create(this ref SinkImpl e, @string tag, nint n) { return e.Base + n + len(tag); }

public static @string Update(this ref SinkImpl e, @string tag) { return tag + "!"u8; }

public static ж<SinkImpl> Self(this ж<SinkImpl> Ꮡe, @string tag) {
    ref var e = ref Ꮡe.DerefOrNull();

    local = Ꮡe;
    e.Base += len(tag);
    return Ꮡe;
}

partial struct Box<T> {
    public T V;
}

public static nint Create<T>(this ref Box<T> b, @string tag, nint n) { return n + len(tag); }

public static @string Update<T>(this ref Box<T> b, @string tag) { return tag + "?"u8; }

public static ж<Box<T>> Self<T>(this ж<Box<T>> Ꮡb, @string tag) { return Ꮡb; }

partial interface localSink {
    nint Create(@string tag, nint n);
}

internal static partial void main() {
    var f = Ꮡ(new impl.SinkImpl(Base: 40));
    api.Sink s = new impl_SinkImplжSink(f);
    var (c, u, b) = api.Use(s);
    println((@string)"foreign through api.Use:", c, u, b);
    println((@string)"foreign direct:", s.Create(1), s.Update(1), AreEqual(s.Self(), ((any)f.OrTypedNil())), f.Base);

    api.Sink nilSink = new impl_SinkImplжSink(((ж<impl.SinkImpl>)nil));
    println((@string)"typed nil pointer in the interface:", nilSink != nil);

    var g = Ꮡ(new impl.Box<nint>(V: 7));
    api.Sink gs = new impl_BoxжSink<nint>(g);
    var (gc, gu, gb) = api.Use(gs);
    println((@string)"foreign generic through api.Use:", gc, gu, gb, AreEqual(gs.Self(), ((any)g.OrTypedNil())));

    var lb = Ꮡ(new Box<@string>(V: "v"));
    localSink lbs = new BoxжlocalSink<@string>(lb);
    println((@string)"local generic:", lbs.Create("ab", 1), lb.Update("y"), lb.Self("z").V);

    var l = Ꮡ(new SinkImpl(Base: 1));
    localSink ls = new SinkImplжlocalSink(l);
    println((@string)"local:", ls.Create("ab", 2), l.Update("x"), l.Self("abc").Base);
}

} // end main_package
