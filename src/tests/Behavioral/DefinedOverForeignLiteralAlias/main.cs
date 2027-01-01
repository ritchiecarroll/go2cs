global using via = go.DefinedOverForeignLiteralAlias.lib_package.S1ᴛ1;

namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using far = DefinedOverForeignLiteralAlias.far_package;
using lib = DefinedOverForeignLiteralAlias.lib_package;
using mid = DefinedOverForeignLiteralAlias.mid_package;
using @unsafe = unsafe_package;
using DefinedOverForeignLiteralAlias;
using System.Runtime.CompilerServices;
using encoding;
using time = time_package;
using Δio = io_package;
using ꓸꓸꓸfarꓸT = variadic<DefinedOverForeignLiteralAlias.far_package.T>;

partial class main_package {

public delegate void D0();
public delegate (nint sum, error err) D1(far.T _Δp0, ж<far.T> _Δp1);
public delegate @string D2(@string prefix, params ꓸꓸꓸfarꓸT xsʗp);
[return: GoSigDims("func()([2])")] public delegate array<nint> D3(Func<nint, @string> _Δp0, map<@string, slice<far.Pair<nint, @string>>> _Δp1);
[GoDescriptorType(Self = typeof(Func<Δio.Reader, time.Duration, (global::go.golib.SendChanᴅ<nint>, global::go.golib.RecvChanᴅ<far.I>)>))] public delegate (channel/*<-*/<nint>, /*<-*/channel<far.I>) D4(Δio.Reader r, time.Duration d);
public delegate uintptr D5(@unsafe.Pointer p, any _, byte b, rune r);
public delegate (nint x, nint y) D6(nint a, nint b, @string _);
partial struct E0 {
}
partial struct E1 {
    public nint A;
    public nint B;
    public slice<far.T> C; /*`json:"c,omitempty" xml:"x"`*/
    public map<@string, ж<far.T>> D;
    public error E; /*`json:"-"`*/
}
partial struct E2 {
    /*embed*/ public DefinedOverForeignLiteralAlias.lib_package.Base Base;
    /*embed*/ public ж<DefinedOverForeignLiteralAlias.far_package.T> T;
    /*embed*/ public io_package.Writer Writer;
    public nint N;
}
partial struct E3 {
    public DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_In In;
    public array<DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_Arr> Arr = new(3);
    public ж<DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_P> P;
    public Func<DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_Fn, nint> Fn;
}
partial struct E4 {
    /*embed*/ public DefinedOverForeignLiteralAlias.far_package.Pair<nint, @string> Pair;
    public libꓸF2 F;
    public time_package.Duration Du;
    public array<byte> G = new(4);
}
public delegate @string H1(@string _Δp0, slice<@string> _Δp1);
partial struct H2 {
    public nint Key;
    public slice<@string> Val;
    public map<nint, slice<@string>> M;
}
partial struct HT<T> {
    public @string Key;
    public T Val;
    public map<@string, T> M;
}
public delegate T HF<T>(T _Δp0, slice<T> _Δp1);
partial struct Sf {
    public ж<lib.Node> Next;
}

public delegate any D7(DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1_V _Δp0, nint _Δp1);
partial struct E5 {
    public DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1_V V;
    /*embed*/ public io_package.Writer Writer;
}
partial struct getter /*num:nint*/;

internal static nint Get(this getter g) { return (nint)g; }

partial struct overVia {
    public nint A;
    public nint B;
    public slice<far.T> C; /*`json:"c,omitempty" xml:"x"`*/
    public map<@string, ж<far.T>> D;
    public error E; /*`json:"-"`*/
}
partial struct Emb {
    /*embed*/ public E1 E1;
    /*embed*/ public DefinedOverForeignLiteralAlias.mid_package.MB MB;
    public D2 F;
}
partial struct OverMid /*global::go.DefinedOverForeignLiteralAlias.mid_package.MS*/;

public static partial void Run(this D0 d) { d(); }
public static partial nint Len(this D2 d) { return len(d("x")); }

public static void Bump(this ref E1 e) {
    e.A++;
    e.C = appendꓸꓸꓸ(e.C, e.C);
}

public static @string Get(this E2 e) { return e.Hello(); }
public static T Value<T>(this HT<T> h) { return h.Val.ΔCopy(); }
public static partial T Apply<T>(this HF<T> f, T x) { return f(x, default); }
internal static nint Sum(this overVia o) { return o.A + o.B; }

partial interface runner {
    void Run();
}

internal partial struct main_local /*dyn*/ {
    public nint A;
    public nint B;
    public slice<far.T> C; /*`json:"c,omitempty" xml:"x"`*/
    public map<@string, ж<far.T>> D;
    public error E; /*`json:"-"`*/
}

[GoLocalName("localF")] internal delegate (nint x, nint y) main_localF(nint a, nint b, @string _Δp2);

internal static partial void main() {
    nint n = 0;
    new D0([GoFunc("main.func1")] () => {
        n++;
    }).Run();
    runner r = new D0ᴠrunner(new D0([GoFunc("main.func2")] () => {
        n += 10;
    }));
    r.Run();
    var s1 = lib.Make();
    ref var t = ref heap<far.T>(s1.C[0], out var Ꮡt);
    var d1 = default(D1)!;
    var evalᴛ1 = d1 == nil;
    var evalᴛ2 = reflect.TypeOf((d1).OrTypedNilFunc());
    fmt.Println(n, evalᴛ1, evalᴛ2);
    var e1 = (E1)s1;
    e1.Bump();
    var evalᴛ3 = len(e1.C);
    var evalᴛ4 = lib.Take((libꓸS1)e1);
    var evalᴛ5 = lib.Take(s1);
    var evalᴛ6 = t.Twice();
    fmt.Println(e1.A, evalᴛ3, evalᴛ4, evalᴛ5, evalᴛ6);
    var (j, _) = json.Marshal(e1);
    fmt.Println((@string)j);
    var (f, _) = reflect.TypeOf(e1).FieldByName("C");
    fmt.Println(f.Tag.Get("json"), f.Tag.Get("xml"), reflect.TypeOf(e1), reflect.TypeOf(e1).Kind(), reflect.TypeOf(e1).NumField());
    var e2 = new E2(Base: new lib.Base(ID: 4), Writer: new os.FileжWriter(os.Stdout), N: 5);
    e2.T = Ꮡt;
    e2.Base.Inc();
    var evalᴛ7 = e2.Get();
    var evalᴛ8 = e2.T.Value.Twice();
    fmt.Println(evalᴛ7, e2.ID, e2.V, evalᴛ8, e2.N);
    fmt.Fprintln(e2, "written");
    E3 e3 = new();
    e3.In.X = 7;
    e3.Arr[1].Z = "z";
    e3.P = Ꮡ(new DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_P(8));
    e3.Fn = [GoFunc("main.func3")] (DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_Fn w) => w.W;
    var evalᴛ9 = e3.Fn(new DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1_Fn(9));
    var evalᴛ10 = lib.Take3((libꓸS3)e3);
    fmt.Println(e3.In, e3.Arr.Clone(), (~e3.P).Q, evalᴛ9, evalᴛ10);
    var e4 = new E4(Du: 1500, G: array<byte>(4, [1, 2]));
    (e4.ΔA, e4.ΔB) = (1, "b");
    fmt.Printf("%v %+v\n"u8, e4.Pair, e4.ΔClone());
    fmt.Println(new H1([GoFunc("main.func4")] (@string a, slice<@string> b) => a + "!"u8)("h", default));
    var h2 = new H2(Key: 1, Val: ["v"], M: new map<nint, slice<@string>>{[2] = ["w"]});
    fmt.Println(h2, new HT<bool>(Val: true).Value(), new HF<nint>([GoFunc("main.func5")] (nint a, slice<nint> _Δp1) => a + 1).Apply(4));
    fmt.Println(new overVia(A: 1, B: 2).Sum(), new OverMid(new mid.MS(A: 3)).A, new E0() == new E0(), new Sf(Next: Ꮡ(new lib.Node(V: 6))).Next.V);
    var m = mid.New();
    m.Add(5);
    var evalᴛ11 = len(new mid.MG(Key: "k").M);
    var evalᴛ12 = new mid.MB(N: 2).Own();
    fmt.Println(m.A, m.C[0].V, evalᴛ11, evalᴛ12);

    var em = new Emb(E1: e1, MB: new mid.MB(Base: new lib.Base(ID: 1), N: 3));
    em.E1.Bump();
    var evalᴛ13 = em.MB.Own();
    var evalᴛ14 = em.MB.Base.Hello();
    fmt.Println(em.A, evalᴛ13, em.ID, evalᴛ14, em.F == nil);
    var d6 = new D6([GoFunc("main.func6")] (nint a, nint b, @string _Δp2) => {
        return (b, a);
    });
    var (x, y) = d6(1, 2, "");
    fmt.Println(x, y, default(D5)! == nil, default(D4)! == nil, new D3([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] [return: GoSigDims("func()([2])")] (Func<nint, @string> fΔ1, map<@string, slice<far.Pair<nint, @string>>> _Δp1) => array<nint>(2, [len(fΔ1(1))]))([GoFunc("main.func8")] (nint _Δp0) => "abc", default));
    var d7 = new D7([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] (DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1_V g, nint rΔ1) => g.Get() + rΔ1);
    var e5 = new E5(V: ((getter)3), Writer: new os.FileжWriter(os.Stderr));
    fmt.Println(d7((getter)4, 3), e5.V.Get(), AreEqual(e5.Writer, os.Stderr), lib.Get((libꓸS5)e5));
    var l = new main_local(A: 9);
    var (p, q) = (d6 is {} fnᴛ1 ? new main_localF(fnᴛ1) : null)(3, 4, "");
    fmt.Println(l.A, p, q, fmt.Sprintf("%T"u8, l));
    switch (((any)e1).type()) {
    case {} Δv when Δv._<libꓸS1>(out var v): {
        fmt.Println("lib", v.A);
        break;
    }
    case mid.MS v: {
        fmt.Println("mid", v.A);
        break;
    }
    case E1 v: {
        fmt.Println("E1", v.A);
        break;
    }}
}

} // end main_package
