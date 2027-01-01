namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct bay<E> {
    public E V;
    internal nint n;
}

partial struct twin<E> {
    public E V;
    internal nint n;
}

partial struct rack<E> {
    internal bay<E> s;
}

partial struct mark {
    internal array<nint> at = new(2);
    internal @string name;
}

internal static slice<bay<E>> wholeKept<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x;
    x = y;
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeSwapped<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x;
    (x, y) = (y, x);
    return [o.ΔClone()];
}

internal static map<nint, bay<E>> wholeMapped<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x;
    x = y;
    return new map<nint, bay<E>>{[1] = o.ΔClone()};
}

internal static slice<E> wholeField<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.V;
    x = y;
    return [o.ΔCopy()];
}

internal static slice<bay<E>> wholeInner<E>(rack<E> x, bay<E> y) {
    x = x.ΔClone();

    var o = x.s;
    x.s = y.ΔClone();
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeOuter<E>(rack<E> x, rack<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.s;
    x = y;
    return [o.ΔClone()];
}

internal static slice<E> wholeElement<E>(E a, E b) {
    var (x, y) = (array<E>([a.ΔCopy(), a.ΔCopy()]), array<E>([b.ΔCopy(), b.ΔCopy()]));
    var o = x[1].ΔCopy();
    x.Assign(y);
    return [o.ΔCopy()];
}

internal static slice<bay<E>> wholeElements<E>(bay<E> a, bay<E> b) {
    var x = array<bay<E>>([a.ΔClone(), a.ΔClone()]);
    var o = x[1];
    x[1] = b.ΔClone();
    return [o.ΔClone(), x[1].ΔClone()];
}

internal static slice<bay<E>> wholeVar<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    bay<E> o = x.ΔClone();
    bay<E> u = x.ΔClone();
    x = y;
    return [o.ΔClone(), u.ΔClone()];
}

internal static slice<bay<E>> wholeTwo<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x;
    nint n = 1;
    x = y;
    return slice<bay<E>>([o.ΔClone()]).slice(0, n);
}

internal static slice<bay<E>> wholeIf<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x; if (y.n > 0) {
        x = y;
        return [o.ΔClone()];
    }
    return default;
}

internal static slice<bay<E>> wholeLiteral<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var yʗ1 = y;
    return func([GoFunc("wholeLiteral[...].func1")] slice<bay<E>> () => {
        var o = x;
        x = yʗ1.ΔClone();
        return slice<bay<E>>([o.ΔClone()]);
    })();
}

internal static slice<bay<E>> wholeRange<E>(bay<E> xΔ1, slice<bay<E>> ys) {
    xΔ1 = xΔ1.ΔClone();

    var o = xΔ1;
    foreach (var (_, vᴛ1) in range(ys)) {
        xΔ1 = vᴛ1.ΔClone();

    }
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeLookup<E>(bay<E> x, map<@string, bay<E>> m) {
    x = x.ΔClone();

    var o = x;
    (x, _) = m["k", builtin.GoZero<bay<E>, E>, ꟷ].ΔCopy();
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeReceiver<E>(this bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x;
    x = y;
    return [o.ΔClone()];
}

internal static slice<E> wholeCore<E>(E x, E y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔCopy();
    y = y.ΔCopy();

    var o = x.ΔCopy();
    assign(ref x, y);
    return [o.ΔCopy(), x.ΔCopy()];
}

internal static slice<twin<E>> wholeConverted<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = builtin.structcast<bay<E>, twin<E>>(x);
    x = y;
    return [o.ΔClone()];
}

internal static slice<bay<E>> wholeTwice<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var o = builtin.structcast<bay<E>, twin<E>>(x).ΔClone();
    var b = builtin.structcast<twin<E>, bay<E>>(o);
    o = builtin.structcast<bay<E>, twin<E>>(y).ΔClone();
    return [b.ΔClone()];
}

internal static slice<bay<E>> /*out*/ wholeForInit<E>(bay<E> x, bay<E> y) {
    slice<bay<E>> @out = default;
    x = x.ΔClone();
    y = y.ΔClone();

    for ((var o, nint i) = (x.ΔClone(), 0); i < 2; i++) {
        @out = append(@out, o.ΔClone());
        x = y.ΔClone();
    }
    return @out;
}

internal static partial slice<bay<E>> /*out*/ wholeLiteralParam<E>(bay<E> x, bay<E> y) {
    slice<bay<E>> @out = default;
    x = x.ΔClone();
    y = y.ΔClone();

    var yʗ1 = y;
    func([GoFunc("wholeLiteralParam[...].func1")] (bay<E> v) => {
        x = yʗ1.ΔClone();
        @out = append(@out, v.ΔClone());
    })(x);
    var yʗ2 = y;
    [GoFunc("wholeLiteralParam[...].func2")] void again(bay<E> v) {
        x = new bay<E>(V: yʗ2.V.ΔCopy(), n: 5);
        @out = append(@out, v.ΔClone());
    }
    again(x);
    return @out;
}

internal static @string shown<E>(this bay<E> x) {
    x = x.ΔClone();

    return fmt.Sprint(x);
}

internal static partial @string wholeMethodValue<E>(bay<E> x, bay<E> y) {
    x = x.ΔClone();
    y = y.ΔClone();

    var recvʗ1 = x.ΔClone();
    
    var xʗ1 = x;
    var f = [GoWrapper("wholeMethodValue[...].func1")] () => recvʗ1.shown();
    x = y;
    return f();
}

internal static void show<E>(this bay<E> x, ж<slice<@string>> Ꮡout) {
    ref var @out = ref Ꮡout.DerefOrNull();

    var evalᴛ1 = x.shown();
    @out = append(@out, evalᴛ1);
}

internal static slice<@string> /*out*/ wholeDeferred<E>(bay<E> x, bay<E> y) {
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    x = x.ΔClone();
    y = y.ΔClone();

    var yʗ1 = y;
    func([GoFunc("wholeDeferred[...].func1")] () => { GoFrame ᒐ = default; try {
        var xʗ1 = x;
        defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), xʗ1.ΔClone(), Ꮡout, ref ᒐ);
        x = yʗ1.ΔClone();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    return @out;
}

internal static partial void wholeAssigns<E>(@string name, Func<E> a, Func<E> b) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("wholeAssigns[...].func1")] bay<E> s(Func<E> f) => new bay<E>(V: f(), n: 1);
    fmt.Println(name, "kept", wholeKept(s(a), s(b)), wholeSwapped(s(a), s(b)), wholeMapped(s(a), s(b)));
    fmt.Println(name, "part", wholeField(s(a), s(b)), wholeInner(new rack<E>(s(a)), s(b)), wholeOuter(new rack<E>(s(a)), new rack<E>(s(b))));
    fmt.Println(name, "element", wholeElement(a(), b()), wholeElements(s(a), s(b)));
    fmt.Println(name, "declared", wholeVar(s(a), s(b)), wholeTwo(s(a), s(b)), wholeIf(s(a), s(b)), wholeLiteral(s(a), s(b)));
    fmt.Println(name, "written", wholeRange(s(a), slice<bay<E>>([s(b)])), wholeLookup(s(a), new map<@string, bay<E>>{["k"] = s(b)}), s(a).wholeReceiver(s(b)));
    fmt.Println(name, "converted", wholeConverted(s(a), s(b)), wholeTwice(s(a), s(b)));
    fmt.Println(name, "later", wholeForInit(s(a), s(b)), wholeLiteralParam(s(a), s(b)), wholeMethodValue(s(a), s(b)), wholeDeferred(s(a), s(b)));
}

partial struct gate<E>
    where E : /* ~[2]int */ IArray<nint>, new()
{
    public E V = builtin.ArrayZero<E, nint>(2);
    internal nint n;
}

internal static slice<gate<E>> coreKept<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.ΔClone();
    x.AssignFrom(y);
    return [o.ΔClone(), x.ΔClone()];
}

internal static slice<E> coreField<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();
    y = y.ΔClone();

    var o = x.V.ΔCopy();
    x.AssignFrom(y);
    return [o.ΔCopy()];
}

internal static (slice<nint>, gate<E>) coreSlice<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();
    y = y.ΔClone();

    var s = x.V[..];
    x.AssignFrom(y);
    return (s, x.ΔClone());
}

internal static slice<gate<E>> coreElement<E>(gate<E> x)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();

    var o = x.ΔClone();
    x.V[0] = 9;
    return [o.ΔClone(), x.ΔClone()];
}

internal static slice<gate<E>> /*out*/ coreForInit<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    slice<gate<E>> @out = default;
    x = x.ΔClone();
    y = y.ΔClone();

    for ((var o, nint i) = (x.ΔClone(), 0); i < 2; i++) {
        @out = append(@out, o.ΔClone());
        x.AssignFrom(y);
    }
    return @out;
}

internal static slice<gate<E>> /*out*/ coreLiteralParam<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    slice<gate<E>> @out = default;
    x = x.ΔClone();
    y = y.ΔClone();

    var yʗ1 = y;
    func([GoFunc("coreLiteralParam[...].func1")] (gate<E> v) => {
        v = v.ΔClone();
        x.AssignFrom(yʗ1);
        @out = append(@out, v.ΔClone());
    })(x);
    func([GoFunc("coreLiteralParam[...].func2")] (gate<E> v) => {
        v = v.ΔClone();
        x.V[1] = 7;
        @out = append(@out, v.ΔClone(), x.ΔClone());
    })(x);
    return @out;
}

partial struct point {
    internal nint x, y;
}

internal static slice<E> coreNested<E>(E x)
    where E : /* ~[2][2]int */ IArray<array<nint>>, new()
{
    x = x.ΔCopy();

    var o = x.ΔCopy();
    x[0][1] = 77;
    return [o.ΔCopy(), x.ΔCopy()];
}

internal static slice<E> coreNestedField<E>(E x)
    where E : /* ~[2]go2cs/GenericBodyArrayCopies.point */ IArray<point>, new()
{
    x = x.ΔCopy();

    var o = x.ΔCopy();
    x[1].y = 77;
    return [o.ΔCopy(), x.ΔCopy()];
}

internal static slice<E> /*out*/ coreNestedLiteral<E>(E x)
    where E : /* ~[2][2]int */ IArray<array<nint>>, new()
{
    slice<E> @out = default;
    x = x.ΔCopy();

    func([GoFunc("coreNestedLiteral[...].func1")] (E v) => {
        v = v.ΔCopy();
        x[1][0]++;
        @out = append(@out, v.ΔCopy());
    })(x);
    return @out;
}

internal static slice<E> rangedChannel<E>(ref E v, channel<bool> done) {
    var o = v.ΔCopy();
    foreach (var _ᴛ1 in done) {
    }
    return [o.ΔCopy()];
}

internal static slice<E> rangedChannelParam<E>(E v, channel<bool> done) {
    v = v.ΔCopy();

    foreach (var _ᴛ1 in done) {
    }
    return [v.ΔCopy()];
}

internal static @string shown<E>(this gate<E> x)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();

    return fmt.Sprint(x);
}

internal static partial (@string, @string) coreMethodValue<E>(gate<E> x, gate<E> y)
    where E : /* ~[2]int */ IArray<nint>, new()
{
    x = x.ΔClone();
    y = y.ΔClone();

    var recvʗ1 = x.ΔClone();
    
    var xʗ1 = x;
    var f = [GoWrapper("coreMethodValue[...].func1")] () => recvʗ1.shown();
    x.V[0] = 9;
    var recvʗ2 = x.ΔClone();
    
    var xʗ2 = x;
    var g = [GoWrapper("coreMethodValue[...].func2")] () => recvʗ2.shown();
    x.AssignFrom(y);
    return (f(), g());
}

internal static partial void laterWrites() {
    wholeAssigns("array", [GoFunc("laterWrites.func1")] [return: GoSigDims("func()([2])")] array<nint> () => array<nint>([1, 2]), [GoFunc("laterWrites.func2")] [return: GoSigDims("func()([2])")] array<nint> () => array<nint>([8, 9]));
    wholeAssigns("struct", [GoFunc("laterWrites.func3")] mark () => new mark(array<nint>([1, 2]), "a"), [GoFunc("laterWrites.func4")] mark () => new mark(array<nint>([8, 9]), "b"));
    wholeAssigns("int", [GoFunc("laterWrites.func5")] nint () => 1, [GoFunc("laterWrites.func6")] nint () => 8);
    fmt.Println("core", (wholeCore(array<nint>([1, 2]), array<nint>([8, 9]))).OrTypedNil(2L));
    var (x, y) = (new gate<array<nint>>(array<nint>([1, 2]), 1), new gate<array<nint>>(array<nint>([8, 9]), 2));
    fmt.Println("core", coreKept(x, y), (coreField(x, y)).OrTypedNil(2L), coreElement(x), coreForInit(x, y), coreLiteralParam(x, y));
    var (ᴛ1, ᴛ2) = coreSlice(x, y);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = coreMethodValue(x, y);
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println("core arguments", x, y);
    fmt.Println((coreNested(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array())).OrTypedNil(2L, 2L), (coreNestedField(array<point>([new(1, 2), new(3, 4)]))).OrTypedNil(2L), (coreNestedLiteral(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array())).OrTypedNil(2L, 2L));
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("laterWrites.func7")] slice<array<nint>> later(Func<channel<bool>, slice<array<nint>>> f, slice<nint> bufΔ1) {
        var done = new channel<bool>(0);
        var started = new channel<bool>(0);
        var bufʗ1 = bufΔ1;
        var doneʗ1 = done;
        var startedʗ1 = started;
        goǃ([GoFunc("laterWrites.func7.1")] () => {
            ᐸꟷ(startedʗ1);
            doneʗ1.ᐸꟷ(true);
            bufʗ1[0] = 77;
            close(doneʗ1);
        });
        close(started);
        return f(done);
    }
    ref var buf = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡbuf);
    fmt.Println((later([GoFunc("laterWrites.func8")] (channel<bool> done) => rangedChannel(ref (Ꮡbuf).DerefOrNull(), done), buf[..])).OrTypedNil(2L));
    ref var arg = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡarg);
    var argʗ1 = arg;
    fmt.Println((later([GoFunc("laterWrites.func9")] (channel<bool> done) => rangedChannelParam(argʗ1, done), arg[..])).OrTypedNil(2L));
}

} // end main_package
