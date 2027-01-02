namespace go;

using fmt = fmt_package;
using Δio = io_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Speaker {
    @string Speak(nint x);
}
partial interface Closer {
    @string Close();
}

partial interface SpeakCloser :
    Speaker,
    Closer
{
}

partial struct dog {
    internal nint n;
}

internal static @string Speak(this dog d, nint x) { return fmt.Sprint("dog", d.n, " ", x); }
internal static @string Close(this dog d) { return fmt.Sprint("dog", d.n, " closed"); }

partial struct kennel {
    /*embed*/ public SpeakCloser SpeakCloser;
    internal nint id;
}

// Go method set entry for the promoted 'SpeakCloser.Speak()' - provided ONLY by the embedded
// interface field in *kennel's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static @string Speak(this kennel recvᴛ, nint x) => recvᴛ.SpeakCloser.Speak(x);

internal static @string Close(this ref kennel k) {
    k.id++;
    return fmt.Sprint("kennel ", k.id);
}

partial struct body {
    /*embed*/ public io_package.ReadCloser ReadCloser;
    internal nint closed;
}

// Go method set entry for the promoted 'ReadCloser.Read()' - provided ONLY by the embedded
// interface field in *body's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) Read(this body recvᴛ, slice<byte> p) => recvᴛ.ReadCloser.Read(p);

internal static error Close(this ref body b) {
    b.closed++;
    return default;
}

partial struct wrap {
    /*embed*/ public Speaker Speaker;
    internal nint id;
}

partial struct defined /*wrap*/;

// Go method set entry for 'defined.Speak()', which wrap promotes from an embedded field; defined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Speak(this defined recvᴛ, nint x) => global::System.Runtime.CompilerServices.Unsafe.As<defined, wrap>(ref recvᴛ).Speaker.Speak(x);

internal static nint Id(this ref defined d) { return d.id; }

partial struct outer {
    /*embed*/ internal defined defined;
    internal @string name;
}

partial struct through {
    /*embed*/ internal ж<defined> defined;
    internal @string name;
}

partial struct plain {
    /*embed*/ internal wrap wrap;
}

partial struct generic<V> {
    /*embed*/ internal wrap wrap;
    internal V v;
}

internal static partial @string say<T>(T t, nint x)
    where T : Speaker
{ return t.Speak(x); }

partial struct box<T, TΔSpeaker>
    where TΔSpeaker : struct, SpeakerΔshape<T>
{
    internal T held;
}

internal static partial @string Say<T, TΔSpeaker>(this box<T, TΔSpeaker> b, nint x)
    where TΔSpeaker : struct, SpeakerΔshape<T>
{ return TΔSpeaker.Speak(b.held, x); }

internal static partial void methodValues() { GoFrame ᒐ = default; try {
    ref var k = ref heap<kennel>(new kennel(new dog(1), 10), out var Ꮡk);
    var speak = k.SpeakCloser.Speak;
    var stop = Ꮡk.Close;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func1")] (Func<nint, @string> f) => {
        fmt.Println("deferred", f(3));
    }, k.SpeakCloser.Speak, ref ᒐ);
    var kʗ1 = k;
    defer(kʗ1.SpeakCloser.Speak, (nint)4, ref ᒐ);
    k.SpeakCloser = new dog(2);
    fmt.Println(speak(1), k.SpeakCloser.Speak(2), stop(), k.id);

    var b = new body(Δio.NopCloser(new strings_ReaderжReader(strings.NewReader("abcdef"))), 0);
    var read = b.ReadCloser.Read;
    b.ReadCloser = Δio.NopCloser(new strings_ReaderжReader(strings.NewReader("xyz")));
    var buf = new slice<byte>(2);
    var (n, err) = read(buf);
    fmt.Println(n, err, (@string)buf);
    (n, err) = b.ReadCloser.Read(buf);
    var evalᴛ1 = b.Close();
    fmt.Println(n, err, (@string)buf, evalᴛ1, b.closed);

    ref var d = ref heap<defined>(new defined(new wrap(new dog(3), 30)), out var Ꮡd);
    var fromValue = d.Speaker.Speak;
    var fromPointer = (Ꮡd).Value.Speaker.Speak;
    d.Speaker = new dog(4);
    fmt.Println(fromValue(1), fromPointer(2), d.Speaker.Speak(3), d.Id());

    var speakers = slice<Func<nint, @string>>([new plain(new wrap(new dog(5), 50)).wrap.Speaker.Speak, new outer(d, "o").defined.Speaker.Speak]);
    fmt.Println(speakers[0](1), speakers[1](2));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilInterface() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilInterface.func1")] () => {
        fmt.Println("taken from a nil interface:", recover() != nil);
    }, ref ᒐ);
    kennel k = default;
    var f = builtin.nonnil(k.SpeakCloser).Speak;
    fmt.Println("not reached", f != nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void typeParameters() {
    var w = Ꮡ(new wrap(new dog(6), 60));
    fmt.Println(say<wrapжSpeakerᴾ>(w, 1), say(w.Value, 2), say<kennelжSpeakerᴾ>(Ꮡ(new kennel(new dog(7), 0)), 3));
    fmt.Println(new box<ж<wrap>, wrapжSpeakerΔshape>(w).Say(4), new box<ж<plain>, plainжSpeakerΔshape>(Ꮡ(new plain(w.Value))).Say(5), new box<ж<through>, throughжSpeakerΔshape>(Ꮡ(new through(Ꮡ(new defined(new wrap(new dog(8), 80))), "t"))).Say(6));
    w.Speaker = new dog(9);
    fmt.Println(say<wrapжSpeakerᴾ>(w, 7));
}

internal static partial void definedEmbeds() {
    ref var o = ref heap<outer>(new outer(new defined(new wrap(new dog(10), 100)), "o"), out var Ꮡo);
    var po = Ꮡo;
    ref var t = ref heap<through>(new through(Ꮡo.Ꮡdefined, "t"), out var Ꮡt);
    var pt = Ꮡt;
    fmt.Println(o.Speak(1), po.Speak(2), t.Speak(3), pt.Speak(4), pt.Id());

    foreach (var (_, s) in range(slice<Speaker>([o, new outerжSpeaker(po), t, new throughжSpeaker(pt), o.defined, new definedжSpeaker(Ꮡo.Ꮡdefined)]))) {
        fmt.Println(s.Speak(5));
    }
}

internal static partial void genericEmbeds() {
    ref var g = ref heap<generic<@string>>(new generic<@string>(new wrap(new dog(11), 110), "v"), out var Ꮡg);
    var pg = Ꮡg;
    var value = g.wrap.Speaker.Speak;
    var pointer = pg.Value.wrap.Speaker.Speak;
    g.Speaker = new dog(12);
    fmt.Println(value(1), pointer(2), g.Speak(3), pg.Speak(4), say<genericжSpeakerᴾ<@string>>(pg, 5), say(g, 6), ((Speaker)new genericжSpeaker<@string>(pg)).Speak(7));
}

internal static void main() {
    methodValues();
    nilInterface();
    typeParameters();
    definedEmbeds();
    genericEmbeds();
}

} // end main_package
