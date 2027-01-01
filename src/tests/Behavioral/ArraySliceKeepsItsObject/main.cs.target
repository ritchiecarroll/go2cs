namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using atomic = sync.atomic_package;
using time = time_package;
using weak = weak_package;
using System.Runtime.CompilerServices;
using sync;

partial class main_package {

partial struct @in {
    internal array<int64> words = new(16);
}
partial struct key /*[40]byte*/;
partial struct deep {
    internal nint id;
    internal array<byte> data = new(64);
    /*embed*/ internal @in @in;
    internal array<@in> list = new(4, () => new());
    internal array<array<byte>> grid = new(3, () => new(32));
    internal key def;
}

partial struct hollow {
    internal array<Action> _ = new(0);
    internal nint n;
    internal array<nint> z = new(0);
    internal array<array<byte>> rows = new(2, () => new(0));
    internal array<byte> data = new(32);
}

internal static ж<deep> newDeep() {
    var d = Ꮡ(new deep(id: 1));
    (d.data[1], d.words[2], d.list[1].words[3], d.grid[2][1], d.def[5]) = (11, 22, 33, 44, 55);
    return d;
}

internal static slice<byte> half(this ref key k) { return k.Value[..20]; }

internal static void collect() {
    for (nint i = 0; i < 3; i++) {
        runtime.GC();
        time.Sleep(5 * time.Millisecond);
    }
}

partial struct kept<T, K> {
    internal K k, k2;
    internal weak.Pointer<T> w;
}

internal static partial void watch<T, K>(@string name, Func<ж<T>> make, Func<ж<T>, K> take, Func<K, any> use) {
    ref var fin = ref heap(new atomic.Int32(), out var Ꮡfin);
    ref var clean = ref heap(new atomic.Int32(), out var Ꮡclean);
    var h = @new<kept<T, K>, K>();
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("watch[...].func1")] void each(Action f) {
        var done = Δchannel();
        var doneʗ1 = done;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("watch[...].func1.1")] () => {
            f();
            close(doneʗ1);
        });
        ᐸꟷ(done);
    }
    var hʗ1 = h;
    each([MethodImpl(MethodImplOptions.NoInlining), GoFunc("watch[...].func2")] () => {
        var p = make();
        runtime.SetFinalizer(p.OrTypedNil(), [GoFunc("watch[...].func2.1")] (ж<T> _) => {
            Ꮡfin.Add(1);
        });
        hʗ1.w = weak.Make<T>(p);
        assign(ref hʗ1.k, take(p));
    });
    var hʗ2 = h;
    each([MethodImpl(MethodImplOptions.NoInlining), GoFunc("watch[...].func3")] () => {
        var p = make();
        runtime.AddCleanup(p, [GoFunc("watch[...].func3.1")] (int32 n) => {
            Ꮡclean.Add(n);
        }, (int32)1);
        assign(ref hʗ2.k2, take(p));
    });
    collect();
    var hʗ3 = h;
    each([MethodImpl(MethodImplOptions.NoInlining), GoFunc("watch[...].func4")] () => {
        fmt.Println(name, "held:", Ꮡfin.Load(), Ꮡclean.Load(), hʗ3.w.Value() == nil, "value:", use(hʗ3.k), use(hʗ3.k2));
    });
    var hʗ4 = h;
    each([GoFunc("watch[...].func5")] () => {
        hʗ4.Value.AssignFrom(new kept<T, K>(w: hʗ4.w, k: golib.GoTypeArgZero.Of<K>(), k2: golib.GoTypeArgZero.Of<K>()));
    });
    collect();
    var hʗ5 = h;
    each([GoFunc("watch[...].func6")] () => {
        fmt.Println(name, "dropped:", Ꮡfin.Load(), Ꮡclean.Load(), hʗ5.w.Value() == nil);
    });
}

internal static channel<EmptyStruct> Δchannel() { return new channel<EmptyStruct>(0); }

internal static any val<T>(ж<T> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return (p.ΔCopy()).OrTypedNilOf();
}

internal static any at<T>(slice<T> s) { return (s[0].ΔCopy()).OrTypedNilOf(); }

internal static void main() {
    watch<deep, slice<byte>>("slice", newDeep, [GoFunc("main.func1")] slice<byte> (ж<deep> d) => d.data[1..], at<byte>);
    watch<deep, ж<byte>>("element", newDeep, [GoFunc("main.func2")] ж<byte> (ж<deep> d) => d.at(deep.Ꮡdata, 1), val<byte>);
    watch<deep, slice<int64>>("embedded", newDeep, [GoFunc("main.func3")] slice<int64> (ж<deep> d) => d.words[2..], at<int64>);
    watch<deep, slice<int64>>("array in an array", newDeep, [GoFunc("main.func4")] slice<int64> (ж<deep> d) => d.list[1].words[3..], at<int64>);
    watch<deep, slice<byte>>("row", newDeep, [GoFunc("main.func5")] slice<byte> (ж<deep> d) => d.grid[2][1..], at<byte>);
    watch<deep, slice<byte>>("defined array", newDeep, [GoFunc("main.func6")] slice<byte> (ж<deep> d) => d.Ꮡdef.half()[5..], at<byte>);
    watch<deep, slice<byte>>("untouched", [GoFunc("main.func7")] ж<deep> () => @new<deep>(), [GoFunc("main.func8")] slice<byte> (ж<deep> d) => d.def[4..], at<byte>);
    watch<array<array<byte>>, slice<byte>>("whole array", [GoFunc("main.func9")] [return: GoSigDims("func()([3][32])")] ж<array<array<byte>>> () => Ꮡ(new array<array<byte>>(3, () => new(32))), [GoFunc("main.func10")] slice<byte> ([GoArrayDims(3, 32)] ж<array<array<byte>>> g) => g.Value[2][..], at<byte>);
    watch<deep, slice<byte>>("of a slice", [GoFunc("main.func11")] ж<deep> () => Ꮡ(new slice<deep>(2, () => new(nil)), 0), [GoFunc("main.func12")] slice<byte> (ж<deep> d) => d.grid[1][..], at<byte>);

    watch<deep, slice<byte>>("row stored", newDeep, [GoFunc("main.func13")] slice<byte> (ж<deep> d) => {
        d.grid[2].Assign(array<byte>(32, [9]));
        return d.grid[2][..];
    }, at<byte>);
    watch<deep, slice<byte>>("all stored", newDeep, [GoFunc("main.func14")] slice<byte> (ж<deep> d) => {
        d.Value.AssignFrom(new deep(def: new key(new byte[]{8}.array(40))));
        return d.def[..];
    }, at<byte>);

    watch("zero length", [GoFunc("main.func15")] ж<hollow> () => Ꮡ(new hollow(n: 1)), [GoFunc("main.func16")] nint (ж<hollow> h) => len(h.z[..]) + h.n, [GoFunc("main.func17")] (nint n) => n);
    watch<hollow, slice<byte>>("beside one", [GoFunc("main.func18")] ж<hollow> () => @new<hollow>(), [GoFunc("main.func19")] slice<byte> (ж<hollow> h) => h.data[3..], at<byte>);

    watch<deep, slice<byte>>("copied", newDeep, [GoFunc("main.func20")] slice<byte> (ж<deep> d) => {
        var c = d.Value.ΔClone();
        return c.grid[2][1..];
    }, at<byte>);
    watch<deep, nint>("nothing", newDeep, [GoFunc("main.func21")] nint (ж<deep> d) => d.id, [GoFunc("main.func22")] (nint n) => n);
}

} // end main_package
