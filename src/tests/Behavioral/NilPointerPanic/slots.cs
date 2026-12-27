namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static nint steps;

partial struct pslice /*ж<slice<nint>>*/;

partial struct slot<P> {
    internal P p;
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    steps = 0;
    defer([GoFunc("try.func1")] () => {
        var r = recover();
        fmt.Println(name, "steps", steps, "panic", r);
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void discard<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{
    _ = p.ValueSlot;
    steps++;
}

internal static void discardLocal<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{
    var q = p;
    _ = q.ValueSlot;
    steps++;
}

internal static void discardTwo<P, T>(P p, P q)
    where P : /* ~*T */ ICorePointer<P, T>
{
    _ = p.ValueSlot;
    _ = q.ValueSlot;
    steps++;
}

internal static void discardField<P, T>(slot<P> s)
    where P : /* ~*T */ ICorePointer<P, T>
{
    _ = s.p.ValueSlot;
    steps++;
}

internal static partial void discardCall<P, T>(Func<P> f)
    where P : /* ~*T */ ICorePointer<P, T>
{
    _ = f().ValueSlot;
    steps++;
}

internal static void discardSlice<P>(P p)
    where P : /* ~*[]int */ ICorePointer<P, slice<nint>>
{
    _ = p.ValueSlot;
    steps++;
}

internal static void discardInner<P, Q, T>(P p)
    where P : /* ~*Q */ ICorePointer<P, Q>
    where Q : /* ~*T */ ICorePointer<Q, T>
{
    _ = (p.ValueSlot).ValueSlot;
    steps++;
}

internal static void discardCaptured<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{
    func([GoFunc("discardCaptured[...].func1")] () => {
        _ = p.ValueSlot;
    })();
    steps++;
}

internal static void unread<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{
    var x = p.ValueSlot.ΔCopy();
    _ = x;
    steps++;
}

internal static void compared<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{
    if (AreEqual(p.ValueSlot, p.ValueSlot)) {
    }
    switch (p.ValueSlot) {
}

    steps++;
}

internal static T load<P, T>(P p)
    where P : /* ~*T */ ICorePointer<P, T>
{ return p.ValueSlot.ΔCopy(); }

internal static void store<P, T>(P p, T x)
    where P : /* ~*T */ ICorePointer<P, T>
{
    assign(ref p.ValueSlot, x);
    steps++;
}

internal static ж<T> same<T>(ж<T> p) { return p; }

internal static T loadSame<T>(ж<T> p) {
    var q = same(p);
    return q.ValueSlot.ΔCopy();
}

internal static void storeSame<T>(ж<T> p, T x) {
    x = x.ΔCopy();

    var q = same(p);
    assign(ref q.ValueSlot, x);
    steps++;
}

internal static void slots() {
    ref var one = ref heap<nint>(1, out var Ꮡone);
    var pi = Ꮡone;
    ref var np = ref heap<ж<nint>>(out var Ꮡnp);

    var piʗ1 = pi;
    @try("discard", [GoFunc("slots.func1")] () => {
        discard<ж<nint>, nint>(piʗ1);
    });
    @try("discard nil", [GoFunc("slots.func2")] () => {
        discard<ж<nint>, nint>(nil);
    });
    @try("discard nil node", [GoFunc("slots.func3")] () => {
        discard<ж<node>, node>(nil);
    });
    @try("discard nil slice", [GoFunc("slots.func4")] () => {
        discard<ж<slice<nint>>, slice<nint>>(nil);
    });
    @try("discard nil any", [GoFunc("slots.func5")] () => {
        discard<ж<any>, any>(nil);
    });
    @try("discard nil defined", [GoFunc("slots.func6")] () => {
        discard<pslice, slice<nint>>(nil);
    });
    @try("discard nil, core", [GoFunc("slots.func7")] () => {
        discardSlice<ж<slice<nint>>>(nil);
    });
    @try("discard nil local", [GoFunc("slots.func8")] () => {
        discardLocal<ж<nint>, nint>(nil);
    });
    var piʗ2 = pi;
    @try("discard nil, second", [GoFunc("slots.func9")] () => {
        discardTwo<ж<nint>, nint>(piʗ2, (ж<nint>)(nil));
    });
    var piʗ3 = pi;
    @try("discard nil, first", [GoFunc("slots.func10")] () => {
        discardTwo<ж<nint>, nint>((ж<nint>)(nil), piʗ3);
    });
    @try("discard nil field", [GoFunc("slots.func11")] () => {
        discardField<ж<nint>, nint>(new slot<ж<nint>>());
    });
    @try("discard nil field, given", [GoFunc("slots.func12")] () => {
        discardField<ж<nint>, nint>(new slot<ж<nint>>(nil));
    });
    @try("discard nil result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("slots.func13")] () => {
        discardCall<ж<nint>, nint>([GoFunc("slots.func13.1")] ж<nint> () => default);
    });
    @try("discard nil inner", [GoFunc("slots.func14")] () => {
        discardInner<ж<ж<nint>>, ж<nint>, nint>(Ꮡnp);
    });
    @try("discard nil outer", [GoFunc("slots.func15")] () => {
        discardInner<ж<ж<nint>>, ж<nint>, nint>(nil);
    });
    @try("discard nil captured", [GoFunc("slots.func16")] () => {
        discardCaptured<ж<nint>, nint>(nil);
    });
    @try("unread nil", [GoFunc("slots.func17")] () => {
        unread<ж<nint>, nint>(nil);
    });
    @try("compared nil", [GoFunc("slots.func18")] () => {
        compared<ж<nint>, nint>(nil);
    });

    @try("store nil", [GoFunc("slots.func19")] () => {
        store<ж<nint>, nint>(nil, 7);
    });
    @try("load nil", [GoFunc("slots.func20")] () => {
        fmt.Println(load<ж<nint>, nint>(nil));
    });
    @try("store nil slice", [GoFunc("slots.func21")] () => {
        store<ж<slice<nint>>, slice<nint>>(nil, slice<nint>([7]));
    });
    @try("load nil slice", [GoFunc("slots.func22")] () => {
        fmt.Println(load<ж<slice<nint>>, slice<nint>>(nil));
    });
    @try("load nil node", [GoFunc("slots.func23")] () => {
        fmt.Println(load<ж<node>, node>(nil));
    });
    @try("load nil any", [GoFunc("slots.func24")] () => {
        fmt.Println(load<ж<any>, any>(nil));
    });
    @try("store nil, same", [GoFunc("slots.func25")] () => {
        storeSame<nint>(nil, 7);
    });
    @try("load nil, same", [GoFunc("slots.func26")] () => {
        fmt.Println(loadSame<nint>(nil));
    });
    var piʗ4 = pi;
    @try("load and store", [GoFunc("slots.func27")] () => {
        store<ж<nint>, nint>(piʗ4, 7);
        fmt.Println(load<ж<nint>, nint>(piʗ4), loadSame(piʗ4));
    });

    @try("store converted nil", [GoFunc("slots.func28")] () => {
        (((ж<slice<nint>>)nil)).ValueSlot = [7];
        steps++;
    });
    @try("load converted nil", [GoFunc("slots.func29")] () => {
        var p = (ж<slice<nint>>)nil;
        fmt.Println(p.ValueSlot);
    });
    @try("append to converted nil", [GoFunc("slots.func30")] () => {
        var p = (ж<slice<nint>>)nil;
        p.ValueSlot = append(p.ValueSlot, (nint)7);
        steps++;
    });
    @try("map of converted nil", [GoFunc("slots.func31")] () => {
        var p = (ж<map<@string, nint>>)nil;
        (p.ValueSlot)["a"] = 7;
        steps++;
    });
    @try("pointer of converted nil", [GoFunc("slots.func32")] () => {
        var p = (ж<ж<node>>)nil;
        p.ValueSlot = Ꮡ(new node());
        steps++;
    });
    @try("func of converted nil", [GoFunc("slots.func33")] () => {
        var p = (ж<Action>)nil;
        fmt.Println(p.ValueSlot == nil);
    });
    @try("chan of converted nil", [GoFunc("slots.func34")] () => {
        var p = (ж<channel<nint>>)nil;
        fmt.Println(p.ValueSlot == nil);
    });
    @try("error of converted nil", [GoFunc("slots.func35")] () => {
        var p = (ж<error>)nil;
        fmt.Println(p.ValueSlot);
    });
    @try("range of asserted nil", [GoFunc("slots.func36")] () => {
        any a = ((ж<slice<nint>>)nil);
        foreach (var _ᴛ1 in range(len(a._<ж<slice<nint>>>().ValueSlot))) {
        }
        steps++;
    });

    @try("held nils", [GoFunc("slots.func37")] () => {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        ref var e = ref heap<error>(out var Ꮡe);
        ref var f = ref heap<Action>(out var Ꮡf);
        fmt.Println(load<ж<slice<nint>>, slice<nint>>(Ꮡs) == nil, load<ж<error>, error>(Ꮡe) == nil, load<ж<Action>, Action>(Ꮡf) == nil, load<ж<ж<nint>>, ж<nint>>(Ꮡnp) == nil);
    });
}

} // end main_package
