namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using keylib = TypeParamArrayConstraint.keylib_package;
using TypeParamArrayConstraint;
using encoding;

partial class main_package {

partial interface holder<ΔT> {
    //  Type constraints: struct{ A [2]int }
    // Derived operators: none
}

partial struct namedRec {
    public array<nint> A = new(2);
}

partial interface mixedHolder<ΔT> {
    //  Type constraints: namedRec
    // Derived operators: none
}

partial interface plain<ΔT> {
    //  Type constraints: struct{ X, Y int }
    // Derived operators: none
}

internal static T zeroHolder<T>()
    where T : /* holder */ new()
{
    T t = builtin.GoZero<T>();
    return t;
}

internal static (T, slice<T>, map<nint, T>) zeroNamed<T>()
    where T : /* mixedHolder */ new()
{
    T t = builtin.GoZero<T>();
    return (t, new slice<T>(1), new map<nint, T>{});
}

internal static T zeroPlain<T>()
    where T : /* plain */ new()
{
    T t = builtin.GoZero<T>();
    return t;
}

partial struct words<T>
    where T : /* interface{[3]string} */ IArray<@string>, new()
{
    internal T @class = builtin.ArrayZero<T, @string>(3);
    internal T @in = builtin.ArrayZero<T, @string>(3);
    internal T @params = builtin.ArrayZero<T, @string>(3);
    internal ж<words<T>> next;
}

internal static ж<@string> at<T>(this ж<words<T>> Ꮡw, nint i)
    where T : /* interface{[3]string} */ IArray<@string>, new()
{ return Ꮡw.Ꮡclass.at<@string>(i); }

partial struct @out {
    internal words<array<@string>> w;
    internal array<words<array<@string>>> k = new(2, () => new());
}

internal partial struct localExact_state_inner<T> /*dyn*/ {
    internal T v;
}

internal partial struct localExact_state<T> /*dyn*/ {
    internal T cur, old;
    internal localExact_state_inner<T> inner;
}

internal static @string localExact<T>(T t)
    where T : /* interface{[3]int} */ IArray<nint>, new()
{
    localExact_state<T> s = new localExact_state<T>(cur: builtin.ArrayZero<T, nint>(3), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3)));
    s.cur[1] = 4;
    var u = new localExact_state<T>(cur: t.ΔCopy(), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3)));
    var p = Ꮡ(new localExact_state<T>(cur: builtin.ArrayZero<T, nint>(3), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3))));
    var l = new slice<localExact_state<T>>(1, () => new localExact_state<T>(cur: builtin.ArrayZero<T, nint>(3), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3))));
    array<localExact_state<T>> a = new(2, () => new localExact_state<T>(cur: builtin.ArrayZero<T, nint>(3), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3))));
    var m = new map<@string, localExact_state<T>>{};
    return fmt.Sprint(s, u, p.Value.ΔClone(), l, a.Clone(), m["x", () => new localExact_state<T>(cur: builtin.ArrayZero<T, nint>(3), old: builtin.ArrayZero<T, nint>(3), inner: new localExact_state_inner<T>(v: builtin.ArrayZero<T, nint>(3)))].ΔClone(), len(p.inner.v));
}

partial struct pair<A, B>
    where A : /* interface{[2]int} */ IArray<nint>, new()
{
    internal A a = builtin.ArrayZero<A, nint>(2);
    internal B b;
}

internal static pair<A, B> two<A, B>()
    where A : /* interface{[2]int} */ IArray<nint>, new()
{ return new pair<A, B>(); }

internal static void swap<T>(ref T p, ref T q)
    where T : /* interface{[2]int} */ IArray<nint>, new()
{
    ref var pᴛ1 = ref p;
    ref var qᴛ1 = ref q;
    (var pᴛ2, var qᴛ2) = (q.ΔCopy(), p.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref pᴛ1, pᴛ2);
    global::go.golib.GoValueAssign.CopyInto(ref qᴛ1, qᴛ2);
    (p)[0]++;
}

internal static T deref<T, Tᴀ>()
    where T : /* interface{[2]int} */ IArray<nint>, new()
    where Tᴀ : IGoArrayDims
{
    var p = GoArrayZero.New<T, Tᴀ>();
    (p.ValueSlot)[1] = 3;
    var q = p.ValueSlot.ΔCopy();
    q[0] = 9;
    return p.ValueSlot.ΔCopy();
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal partial struct exactArms_type /*dyn*/ {
    public array<nint> A = new(2);
}

internal partial struct exactArms_typeᴛ1 /*dyn*/ {
    public nint X, Y;
}

internal static void exactArms() {
    var s = keylib.New<array<byte>>();
    fmt.Println(s.Add(array<byte>([1, 2, 3, 4])), s.Add(array<byte>(4, [5])));
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4) = s.Last();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = s.Find([GoFunc("exactArms.func1")] ([GoArrayDims(4)] array<byte> k) => {
        k = k.Clone();
        return k[0] == 5;
    });
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = s.Find([GoFunc("exactArms.func2")] ([GoArrayDims(4)] array<byte> k) => {
        k = k.Clone();
        return false;
    });
    fmt.Println(ᴛ7, ᴛ8);
    fmt.Println(keylib.Zero<array<byte>>(), keylib.ZeroOf<array<byte>>(), keylib.ZeroOf<keylib.Two>());
    fmt.Println(keylib.Mixed(array<byte>([0, 5])), keylib.Mixed(new keylib.Two(new byte[]{1}.array(2))));
    var e = new keylib.Entry<array<byte>, @string>(Val: "v");
    var evalᴛ1 = e.Seen();
    fmt.Println(e.ΔClone(), evalᴛ1, e.Key.Clone());
    e.Key[3] = 8;
    var f = e.ΔClone();
    f.Key[3] = 9;
    fmt.Println(e.ΔClone(), f.ΔClone(), e == f, new keylib.Entry<array<byte>, nint>() == @new<keylib.Entry<array<byte>, nint>>().Value);
    keylib.Embeds<array<byte>> em = new(nil);
    em.Key[0] = 1;
    em.More[1].Key[2] = 7;
    var evalᴛ2 = em.Entry.Seen();
    fmt.Println(em.Key.Clone(), em.More.Clone(), evalᴛ2, new keylib.Embeds<array<byte>>().Key.Clone());
    fmt.Println(zeroHolder<exactArms_type>(), zeroPlain<exactArms_typeᴛ1>());
    var (ᴛ9, ᴛ10, ᴛ11) = zeroNamed<namedRec>();
    fmt.Println(ᴛ9, ᴛ10, ᴛ11);
    ref var o = ref heap<@out>(new @out(), out var Ꮡo);
    Ꮡo.Ꮡw.at(1).Value = "one";
    o.k[1].@in[2] = "two";
    fmt.Printf("%q %q %q\n"u8, o.w.@class, o.k[0].@params, o.k[1].@in);
    fmt.Println(localExact(array<nint>([7, 8, 9])));
    fmt.Println(two<array<nint>, @string>(), new pair<array<nint>, nint>(b: 1));
    var (x, y) = (array<nint>([1, 2]), array<nint>([3, 4]));
    swap(ref x, ref y);
    var evalᴛ3 = deref<array<nint>, ᴀ2>();
    fmt.Println(x.Clone(), y.Clone(), evalᴛ3);
    var (js, err) = json.Marshal(e.ΔClone());
    fmt.Println((@string)js, err);
    ref var d = ref heap(new keylib.Entry<array<byte>, @string>(), out var Ꮡd);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""Val"":""w"",""Key"":[9,8,7]}"u8), Ꮡd), d.ΔClone());
    var t = reflect.TypeOf(d.ΔClone());
    fmt.Println(t.Field(1).Type, t.Field(1).Type.Len(), reflect.New(t).Elem().Field(1).Len(), reflect.Zero(t).Interface());
    fmt.Println(reflect.DeepEqual(d.ΔClone(), new keylib.Entry<array<byte>, @string>()), reflect.TypeOf(s.OrTypedNil()).Elem().Field(1).Type);
}

} // end main_package
