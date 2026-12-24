// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal.runtime.gc.@internal;

using sync = go.sync_package;
using go;

partial class gen_package {

partial interface Value {
    ж<kind> kind();
    ж<op> getOp();
}

partial interface Word :
    Value
{
    void isWord();
}

// wrap is an unfortunate necessity so that we can pass Value types around as
// values (not pointers), but still have generic functions that can construct a
// new Value. Ideally we would just have a method on Value to initialize its op,
// but that needs to have a non-pointer receiver to satisfy the interface and
// then it can't mutate the Value.
public partial interface wrap<T> :
    Value

    where T : Value{
    T wrap(ж<op> x);
}

public partial struct kind {
    internal @string typ;
    internal regClass reg;
}

partial struct @void {
    /*embed*/ internal valAny valAny;
}

internal static ж<kind> voidKind = Ꮡ(new kind(typ: "void", reg: regClassNone));

internal static ж<kind> kind⁔(/*this*/ @void _) { return voidKind; }

partial struct Ptr<T, TΔValue>
    where TΔValue : struct, ValueΔshape<T>
{
    /*embed*/ internal valGP valGP;
}

// Ptr is a Word
internal static Word _ᴛ1ʗ = new Ptr<@void, ValueΔshapeOf<@void>>();

internal static readonly ж<sync.Map> ᏑptrKinds = new StaticBox<sync.Map>(new sync.Map());
internal static ref sync.Map ptrKinds => ref ((StaticBox<sync.Map>)ᏑptrKinds).ValueSlot; // *kind -> *kind

internal static ж<kind> kind⁔<T, TΔValue>(/*this*/ Ptr<T, TΔValue> _Δp0)
    where TΔValue : struct, ValueΔshape<T>
{
    T x = builtin.GoZero<T>();
    var xk = TΔValue.kind(x);
    var (pk, ok) = ᏑptrKinds.Load(xk.OrTypedNil());
    if (!ok) {
        var k = Ꮡ(new kind(typ: "Ptr["u8 + TΔValue.kind(x).typ + "]"u8, reg: regClassGP));
        (pk, _) = ᏑptrKinds.LoadOrStore(xk.OrTypedNil(), k.OrTypedNil());
    }
    return pk._<ж<kind>>();
}

internal static Ptr<T, TΔValue> wrap⁔<T, TΔValue>(/*this*/ Ptr<T, TΔValue> _, ж<op> x)
    where TΔValue : struct, ValueΔshape<T>
{
    Ptr<T, TΔValue> y = new(nil);
    y.valGP.valAny.initOp(x);
    return y;
}

internal static Ptr<T, TΔValue> /*y*/ AddConst⁔<T, TΔValue>(/*this*/ Ptr<T, TΔValue> x, nint off)
    where TΔValue : struct, ValueΔshape<T>
{
    Ptr<T, TΔValue> y = new(nil);

    var @base = x.op;
    while (@base.Δop == "addConst"u8) {
        off += @base.args[1].c._<nint>();
        @base = @base.args[0];
    }
    y.valGP.valAny.initOp(Ꮡ(new op(Δop: "addConst", kind: y.kind(), args: slice<ж<op>>([@base, imm(off)]))));
    return y;
}

public static T Deref<W, T, WΔwrap, WΔValue>(Ptr<W, WΔValue> ptr)
    where T : Value
    where WΔwrap : struct, wrapΔshape<W, T>
    where WΔValue : struct, ValueΔshape<W>
{
    ref var off = ref heap(new nint(), out var Ꮡoff);
    var @base = ptr.op;
    while (@base.Δop == "addConst"u8) {
        off += @base.args[1].c._<nint>();
        @base = @base.args[0];
    }

    W y = builtin.GoZero<W>();
    return WΔwrap.wrap(y, Ꮡ(new op(Δop: "deref", kind: WΔwrap.kind(y), args: [@base], c: off)));
}

partial struct Array<T, TΔValue>
    where TΔValue : struct, ValueΔshape<T>
{
    /*embed*/ internal valAny valAny;
}

public static Array<T, TΔValue> /*y*/ ConstArray<T, TΔValue>(slice<T> vals, @string name)
    where TΔValue : struct, ValueΔshape<T>
{
    Array<T, TΔValue> y = new(nil);

    // TODO: This probably doesn't actually work because emitConst won't
    // understand vals.
    y.valAny.initOp(Ꮡ(new op(Δop: "const", kind: y.kind(), c: vals, name: name)));
    return y;
}

internal static ж<kind> kind⁔<T, TΔValue>(/*this*/ Array<T, TΔValue> _)
    where TΔValue : struct, ValueΔshape<T>
{
    // TODO: Cache this like Ptr.kind.
    T x = builtin.GoZero<T>();
    return Ꮡ(new kind(typ: "Array["u8 + TΔValue.kind(x).typ + "]"u8, reg: regClassNone));
}

partial struct valGP {
    /*embed*/ internal valAny valAny;
}

internal static void isWord⁔(/*this*/ valGP _) { }

partial struct valAny {
    /*embed*/ internal ж<op> op;
}

internal static void initOp⁔(/*this*/ ref valAny v, ж<op> Ꮡx) {
    ref var x = ref Ꮡx.DerefOrNull();

    if (v.op != nil) {
        throw panic("double init of val");
    }
    if (x.kind == nil) {
        throw panic("val missing kind");
    }
    v.op = Ꮡx;

    // Figure out this value's function.
    foreach (var (_, arg) in range(x.args)) {
        var fn = arg.fn; if (fn != nil) {
            fn.attach(Ꮡx);
            break;
        }
    }
}

internal static ж<op> getOp⁔(/*this*/ valAny v) {
    return v.op;
}

} // end gen_package
