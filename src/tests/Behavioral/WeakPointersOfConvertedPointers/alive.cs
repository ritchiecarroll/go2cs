namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using time = time_package;
using unique = unique_package;
using @unsafe = unsafe_package;
using weak = weak_package;

partial class main_package {

internal static partial weak.Pointer<T> weakOf<T>(Func<ж<T>> mk) { return weak.Make<T>(mk()); }

internal static partial void cleanup<T>(Func<ж<T>> mk, channel<nint> ran) {
    var ranʗ1 = ran;
    runtime.AddCleanup(mk(), [GoFunc("cleanup[...].func1")] (nint _) => {
        ranʗ1.ᐸꟷ(1);
    }, 1);
}

internal static partial void finalizer<T>(Func<ж<T>> mk, channel<nint> ran) {
    var ranʗ1 = ran;
    runtime.SetFinalizer(mk().OrTypedNil(), [GoFunc("finalizer[...].func1")] (ж<T> _) => {
        ranʗ1.ᐸꟷ(1);
    });
}

internal static void collect() {
    foreach (var _ᴛ1 in range(5)) {
        runtime.GC();
    }
    time.Sleep(10 * time.Millisecond);
}

internal static partial void lives<T>(@string what, Func<ж<T>> mk) {
    var ran = new channel<nint>(1);
    var w = weakOf<T>(mk);
    cleanup(mk, ran);
    var h = unique.Make<ж<T>>(mk());
    collect();
    fmt.Println(what, "lives", w.Value() == mk(), w == weakOf<T>(mk), len(ran), h == unique.Make<ж<T>>(mk()));
}

internal static void notFinal<T>(@string what, Func<ж<T>> mk) {
    var ran = new channel<nint>(1);
    finalizer(mk, ran);
    collect();
    fmt.Println(what, "not final", len(ran));
}

internal static void objectsThatLive() {
    var (r, p) = (Ꮡ(new rec(name: "r")), Ꮡ(new small(1, 2)));
    var a = Ꮡ(new array<int64>(4));
    var a2 = Ꮡ(new array<int64>(4));
    ref var b = ref heap<slice<byte>>(out var Ꮡb);
    b = slice<byte>("abc"u8);
    var s = slice<int64>([1, 2, 3, 4]);
    var rʗ1 = r;
    lives("struct with a string", [GoFunc("objectsThatLive.func1")] ж<byte> () => rʗ1.Reinterpret<rec, byte>());
    var pʗ1 = p;
    lives("struct", [GoFunc("objectsThatLive.func2")] ж<byte> () => pʗ1.Reinterpret<small, byte>());
    var aʗ1 = a;
    lives("array", [GoFunc("objectsThatLive.func3")] ж<byte> () => aʗ1.Reinterpret<array<int64>, byte>());
    var sʗ1 = s;
    lives("array of slice", [GoFunc("objectsThatLive.func4")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>.Alias(sʗ1, 4)));
    var aʗ2 = a;
    lives("struct over array", [GoFunc("objectsThatLive.func5")] ж<small> () => aʗ2.Reinterpret<array<int64>, small>());
    lives("string of bytes", [GoFunc("objectsThatLive.func6")] ж<@string> () => Ꮡb.Reinterpret<slice<byte>, @string>());
    var aʗ3 = a;
    lives("memory element", [GoFunc("objectsThatLive.func7")] ж<byte> () => Ꮡ(@unsafe.Slice(aʗ3.Reinterpret<array<int64>, byte>(), 9), 3));
    var sʗ2 = s;
    notFinal("array of slice", [GoFunc("objectsThatLive.func8")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>.Alias(sʗ2, 4)));
    var a2ʗ1 = a2;
    notFinal("struct over array", [GoFunc("objectsThatLive.func9")] ж<small> () => a2ʗ1.Reinterpret<array<int64>, small>());
    var rʗ2 = r;
    notFinal("struct with a string", [GoFunc("objectsThatLive.func10")] ж<byte> () => rʗ2.Reinterpret<rec, byte>());
    runtime.KeepAlive(r.OrTypedNil());
    runtime.KeepAlive(p.OrTypedNil());
    runtime.KeepAlive(a.OrTypedNil(4L));
    runtime.KeepAlive(a2.OrTypedNil(4L));
    runtime.KeepAlive(b);
    runtime.KeepAlive(s);
}

} // end main_package
