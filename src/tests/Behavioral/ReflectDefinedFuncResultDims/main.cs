namespace go;

using sha256 = crypto.sha256_package;
using fmt = fmt_package;
using reflect = reflect_package;
using crypto;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

[return: GoSigDims("func()([32])")] public delegate array<byte> hashFunc(slice<byte> _);

partial struct options {
    public hashFunc Hash;
    public @string Name;
}

internal static void apply(ж<options> o, params ꓸꓸꓸany optsʗp) {
    var opts = optsʗp.sslice();

    var v = reflect.ValueOf(o.OrTypedNil()).Elem();
    foreach (var (_, x) in range(opts)) {
        for (nint i = 0; i < v.NumField(); i++) {
            if (AreEqual(v.Field(i).Type(), reflect.TypeOf(x))) {
                v.Field(i).Set(reflect.ValueOf(x));
            }
        }
    }
}

[return: GoSigDims("func()([2])")] public delegate array<nint> single();

[return: GoSigDims("func()([2],)")] public delegate (array<nint>, error) paired(nint _);

[return: GoSigDims("func()([2])")] public delegate ж<array<nint>> pointed();

[return: GoSigDims("func()([2][3])")] public delegate array<array<nint>> nested([GoArrayDims(2, 3)] array<array<nint>> _);

[return: GoSigDims("func()([2])")] public delegate array<nint> /*r*/ named();

public delegate void taking([GoSigDims("func([2])")] Func<array<nint>, nint> f);

public delegate void giving([GoSigDims("func()([2])")] Func<array<nint>> f);

[return: GoSigDims("func()(func()([2]))")] public delegate Func<array<nint>> inner();

[return: GoSigDims("func()([5])")] public delegate array<nint> both([GoArrayDims(2)] array<nint> p, [GoSigDims("func([3])([4])")] Func<array<nint>, array<nint>> f);

public delegate slice<array<nint>> inside();

public delegate nint plain(nint _);

partial struct fields {
    public single Single;
    public paired Paired;
    public pointed Pointed;
    public nested Nested;
    public named Named;
    public taking Taking;
    public giving Giving;
    public inner Inner;
    public both Both;
    public inside Inside;
    public plain Plain;
}

[return: GoSigDims("func()([2])")] internal delegate array<T> generic<T>(T _);

internal static partial T second<T>(this generic<T> g, T v) { return g(v)[1].ΔCopy(); }

[return: GoSigDims("func()(,[2])")] internal delegate (T, array<nint>) over<T>(T _);

[return: GoSigDims("func()([2])")] internal delegate array<T> arrayOf<T>();

internal delegate void apart([GoArrayDims(3)] array<nint> a, [GoArrayDims(2)] array<nint> b);

internal static (/*[3]*/ array<nint>, /*[2]*/ array<nint>) over3(/*[3]*/ array<nint> a) {
    a = a.Clone();

    return (a.Clone(), new nint[]{}.array(2));
}

internal static (/*[4]*/ array<nint>, /*[2]*/ array<nint>) over4(/*[4]*/ array<nint> a) {
    a = a.Clone();

    return (a.Clone(), new nint[]{}.array(2));
}

internal static void first<T>(T a, /*[2]*/ array<nint> b) { b = b.Clone(); }
internal static /*[2][3]*/ array<array<nint>> array3() { return new array<nint>[]{}.array(2, () => new(3)); }
internal static /*[2][4]*/ array<array<nint>> array4() { return new array<nint>[]{}.array(2, () => new(4)); }

internal static /*[2]*/ array<T> twice<T>(T v) { return array<T>([v.ΔCopy(), v.ΔCopy()]); }

partial struct byValue {
    internal nint n;
}

internal static /*[2]*/ array<nint> pair(this byValue w, nint n) { return array<nint>([w.n, n]); }

partial struct byPointer<T> {
    internal T v;
}

internal static /*[2]*/ array<T> pair<T>(this ref byPointer<T> x, T n) { return array<T>([x.v.ΔCopy(), n.ΔCopy()]); }

[GoLocalName("local")] [return: GoSigDims("func()([3])")] internal delegate array<nint> locally_local(nint _);

internal partial struct locally_holder /*dyn*/ {
    internal locally_local f;
}

internal static partial void locally() {
    var f = new locally_local([GoFunc("locally.func1")] [return: GoSigDims("func()([3])")] (nint n) => array<nint>(3, [n]));
    fmt.Println(AreEqual(reflect.TypeOf(new locally_holder()).Field(0).Type, reflect.TypeOf((f).OrTypedNilFunc())), reflect.TypeOf((f).OrTypedNilFunc()), f(4));
}

internal static partial void main() {
    hashFunc h = sha256.Sum256;
    ref var o = ref heap(new options(), out var Ꮡo);
    apply(Ꮡo, (h).OrTypedNilFunc(), "sum");
    var evalᴛ1 = o.Hash != nil;
    var evalᴛ2 = slice<byte>("abc"u8);
    var evalᴛ3 = o.Hash(evalᴛ2);
    var evalᴛ4 = slice<byte>("abc"u8);
    var evalᴛ5 = sha256.Sum256(evalᴛ4);
    fmt.Println(evalᴛ1, o.Name, evalᴛ3 == evalᴛ5);
    var registry = new map<reflect.Type, @string>{[reflect.TypeFor<hashFunc>()] = "hash"};
    var evalᴛ6 = reflect.TypeOf((h).OrTypedNilFunc());
    var evalᴛ7 = reflect.TypeOf((default(hashFunc)!).OrTypedNilFunc());
    fmt.Println(registry[evalᴛ6], registry[evalᴛ7]);
    fmt.Println(reflect.Append(reflect.ValueOf(slice<hashFunc>([])), reflect.ValueOf((h).OrTypedNilFunc())).Len());
    var hashes = new map<@string, hashFunc>{};
    reflect.ValueOf(hashes).SetMapIndex(reflect.ValueOf("sum"), reflect.ValueOf((h).OrTypedNilFunc()));
    fmt.Println(len(hashes));

    fields zero = default;
    var full = new fields(
        Single: [GoFunc("main.func1")] [return: GoSigDims("func()([2])")] () => new nint[]{}.array(2),
        Paired: [GoFunc("main.func2")] [return: GoSigDims("func()([2],)")] (nint _) => (new nint[]{}.array(2), default),
        Pointed: [GoFunc("main.func3")] [return: GoSigDims("func()([2])")] () => ж<array<nint>>.NilBoxOfDims(2L),
        Nested: [GoFunc("main.func4")] [return: GoSigDims("func()([2][3])")] ([GoArrayDims(2, 3)] array<array<nint>> p) => {
            p = p.Clone();
            return p.Clone();
        },
        Named: [GoFunc("main.func5")] [return: GoSigDims("func()([2])")] () => {
            array<nint> r = new(2);
            return r;
        },
        Taking: [GoFunc("main.func6")] ([GoSigDims("func([2])")] Func<array<nint>, nint> f) => {
        },
        Giving: [GoFunc("main.func7")] ([GoSigDims("func()([2])")] Func<array<nint>> f) => {
        },
        Inner: [GoFunc("main.func8")] [return: GoSigDims("func()(func()([2]))")] () => default,
        Both: [GoFunc("main.func9")] [return: GoSigDims("func()([5])")] ([GoArrayDims(2)] array<nint> p, [GoSigDims("func([3])([4])")] Func<array<nint>, array<nint>> f) => {
            array<nint> r = new(5);
            p = p.Clone();
            return r;
        },
        Inside: [GoFunc("main.func10")] () => default,
        Plain: [GoFunc("main.func11")] (nint n) => n
    );
    var (v, z) = (reflect.ValueOf(full), reflect.ValueOf(zero));
    for (nint i = 0; i < v.NumField(); i++) {
        var field = v.Type().Field(i);
        var (value, empty) = (reflect.TypeOf(v.Field(i).Interface()), reflect.TypeOf(z.Field(i).Interface()));
        fmt.Println(field.Name, field.Type, AreEqual(field.Type, value), AreEqual(field.Type, empty), AreEqual(v.Field(i).Type(), value), value.AssignableTo(field.Type));
    }

    fmt.Println(reflect.TypeFor<single>().Out(0).Len(), reflect.TypeFor<paired>().Out(0), reflect.TypeFor<pointed>().Out(0), reflect.TypeFor<nested>().Out(0));
    fmt.Println(reflect.TypeFor<taking>().In(0), reflect.TypeFor<giving>().In(0), reflect.TypeFor<inner>().Out(0));
    fmt.Println(reflect.TypeFor<both>().In(0), reflect.TypeFor<both>().In(1), reflect.TypeFor<both>().Out(0));

    var w = new byValue(1);
    ref var x = ref heap<byPointer<nint>>(out var Ꮡx);
    x = new byPointer<nint>(2);
    var wʗ1 = w;
    foreach (var (i, g) in range(new generic<nint>[]{twice<nint>, [GoWrapper("byValue.pair-fm")] (nint p1) => wʗ1.pair(p1), Ꮡx.pair, [GoFunc("main.func12")] [return: GoSigDims("func()([2])")] (nint n) => array<nint>([n, 4])}.slice())) {
        fmt.Println(i, AreEqual(reflect.TypeOf((g).OrTypedNilFunc()), reflect.TypeFor<generic<nint>>()), g.second(5), g(6));
    }
    fmt.Println(reflect.TypeFor<generic<@string>>().Out(0), AreEqual(reflect.TypeFor<generic<@string>>(), reflect.TypeFor<generic<nint>>()));
    locally();

    var (o3, o4) = (reflect.TypeOf(new over<array<nint>>(over3)), reflect.TypeOf(new over<array<nint>>(over4)));
    fmt.Println(o3.In(0), o3.Out(0), o3.Out(1), o4.In(0), o4.Out(0), o4.Out(1), AreEqual(o3, o4));
    var (a3, a4) = (reflect.TypeOf(new arrayOf<array<nint>>(array3)), reflect.TypeOf(new arrayOf<array<nint>>(array4)));
    fmt.Println(a3.Out(0), a4.Out(0), AreEqual(a3, a4));
    fmt.Println(AreEqual(reflect.TypeOf(new apart(first<array<nint>>)), reflect.TypeFor<apart>()));

    var made = reflect.MakeFunc(reflect.TypeFor<single>(), [GoFunc("main.func13")] (slice<reflect.Value> _) => slice<reflect.Value>([reflect.ValueOf(array<nint>([7, 8]))]));
    fmt.Println(AreEqual(made.Type(), reflect.TypeFor<single>()), made.Interface()._ᶠ<single>()());
}

} // end main_package
