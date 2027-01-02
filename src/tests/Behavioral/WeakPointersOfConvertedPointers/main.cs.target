namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;
using time = time_package;
using @unsafe = unsafe_package;
using weak = weak_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len;
    public nint Cap;
}
partial struct stringHeader {
    public @unsafe.Pointer Data;
    public nint Len;
}
partial struct faceWords {
    internal @unsafe.Pointer typ, data;
}
partial struct st_in /*dyn*/ {
    internal int32 a, b;
}

partial struct st {
    internal @string name;
    internal uint32 seq;
    internal st_in @in;
    internal array<uint16> arr = new(4);
}
partial struct mu_m /*dyn*/ {
    internal @string s;
    internal Δsync.Mutex mu;
}

partial struct mu {
    internal @string name;
    internal slice<nint> list;
    internal mu_m m;
}
partial struct small {
    internal int64 a, b;
}

internal static void same<T>(@string what, ж<T> x, ж<T> y, ж<T> z) {
    var (a, b, c) = (weak.Make<T>(x), weak.Make<T>(y), weak.Make<T>(z));
    var m = new map<weak.Pointer<T>, nint>{[a] = 1};
    runtime.GC();
    var evalᴛ1 = x == y;
    var evalᴛ2 = a == b;
    var evalᴛ3 = x == z;
    var evalᴛ4 = a == c;
    var evalᴛ5 = a.Value();
    var evalᴛ6 = evalᴛ5 == y;
    var evalᴛ7 = c.Value();
    fmt.Println(what, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, m[b], m[c], evalᴛ6, evalᴛ7 == z);
    runtime.KeepAlive(x.OrTypedNil());
    runtime.KeepAlive(z.OrTypedNil());
}

internal static partial void gone(@string what, Func<Func<bool>> f) {
    var g = f();
    var r = false;
    for (nint i = 0; i < 60 && !r; i++) {
        runtime.GC();
        time.Sleep(time.Millisecond);
        r = g();
    }
    fmt.Println(what, r);
}

internal static uintptr sink;

internal static ж<T> taken<T>(ж<T> p) {
    sink = (uintptr)p;
    return p;
}

internal static void ends<T>(@string what, Func<ж<T>> mk) {
    gone(what + " weak"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ends[...].func1")] () => {
        ref var w = ref heap<weak.Pointer<T>>(weak.Make<T>(mk()), out var Ꮡw);
        var wʗ1 = w;
        return [GoFunc("ends[...].func1.1")] () => wʗ1.Value() == nil;
    });
    gone(what + " taken then weak"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ends[...].func2")] () => {
        ref var w = ref heap<weak.Pointer<T>>(weak.Make<T>(taken(mk())), out var Ꮡw);
        var wʗ2 = w;
        return [GoFunc("ends[...].func2.1")] () => wʗ2.Value() == nil;
    });
    gone(what + " weak then taken"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ends[...].func3")] () => {
        var p = mk();
        ref var w = ref heap<weak.Pointer<T>>(weak.Make<T>(p), out var Ꮡw);
        taken(p);
        taken(w.Value());
        var wʗ3 = w;
        return [GoFunc("ends[...].func3.1")] () => wʗ3.Value() == nil;
    });
    gone(what + " cleanup"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("ends[...].func4")] () => {
        var d = new channel<nint>(1);
        var dʗ1 = d;
        runtime.AddCleanup(taken(mk()), [GoFunc("ends[...].func4.1")] (nint _) => {
            dʗ1.ᐸꟷ(1);
        }, 1);
        var dʗ2 = d;
        return [GoFunc("ends[...].func4.2")] () => len(dʗ2) == 1;
    });
}

internal static partial void final<T>(@string what, Func<ж<T>> mk) {
    gone(what + " finalizer"u8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("final[...].func1")] () => {
        var d = new channel<nint>(1);
        var dʗ1 = d;
        runtime.SetFinalizer(taken(mk()).OrTypedNil(), [GoFunc("final[...].func1.1")] (ж<T> _) => {
            dʗ1.ᐸꟷ(1);
        });
        var dʗ2 = d;
        return [GoFunc("final[...].func1.2")] () => len(dʗ2) == 1;
    });
}

internal static partial void main() {
    ref var s = ref heap<slice<int64>>(out var Ꮡs);
    s = slice<int64>([1, 2, 3]);
    ref var s2 = ref heap<slice<int64>>(out var Ꮡs2);
    s2 = slice<int64>([1]);
    ref var str = ref heap<@string>(out var Ꮡstr);
    str = "abc";
    ref var str2 = ref heap<@string>(out var Ꮡstr2);
    str2 = "abd";
    ref var e = ref heap<any>(out var Ꮡe);
    e = (nint)5;
    ref var e2 = ref heap<any>(out var Ꮡe2);
    e2 = (nint)6;
    ref var hs = ref heap<slice<@string>>(slice<@string>(["a", "b"]), out var Ꮡhs);
    same("slice header", Ꮡs.Reinterpret<slice<int64>, sliceHeader>(), Ꮡs.Reinterpret<slice<int64>, sliceHeader>(), Ꮡs2.Reinterpret<slice<int64>, sliceHeader>());
    same("strings header", Ꮡhs.Reinterpret<slice<@string>, sliceHeader>(), Ꮡhs.Reinterpret<slice<@string>, sliceHeader>(), Ꮡs2.Reinterpret<slice<int64>, sliceHeader>());
    same("string header", Ꮡstr.Reinterpret<@string, stringHeader>(), Ꮡstr.Reinterpret<@string, stringHeader>(), Ꮡstr2.Reinterpret<@string, stringHeader>());
    same("interface words", Ꮡe.Reinterpret<any, faceWords>(), Ꮡe.Reinterpret<any, faceWords>(), Ꮡe2.Reinterpret<any, faceWords>());
    same("header len", Ꮡs.Reinterpret<slice<int64>, sliceHeader>().of(sliceHeader.ᏑLen), Ꮡs.Reinterpret<slice<int64>, sliceHeader>().of(sliceHeader.ᏑLen), Ꮡs2.Reinterpret<slice<int64>, sliceHeader>().of(sliceHeader.ᏑLen));
    ref var bs = ref heap<slice<byte>>(out var Ꮡbs);
    bs = slice<byte>("xyz"u8);
    ref var bs2 = ref heap<slice<byte>>(out var Ꮡbs2);
    bs2 = slice<byte>("q"u8);
    same("string of bytes", Ꮡbs.Reinterpret<slice<byte>, @string>(), Ꮡbs.Reinterpret<slice<byte>, @string>(), Ꮡbs2.Reinterpret<slice<byte>, @string>());
    var (arr, arr2) = (Ꮡ(new array<int64>(4)), Ꮡ(new array<int64>(4)));
    var mem = @unsafe.Slice(arr.Reinterpret<array<int64>, byte>(), 32);
    var mem2 = @unsafe.Slice(arr.at<int64>(0).Reinterpret<int64, byte>(), 32);
    same("memory element", Ꮡ(mem, 9), Ꮡ(mem2, 9), Ꮡ(mem, 8));
    same("memory first", Ꮡ(mem, 0), arr.Reinterpret<array<int64>, byte>(), Ꮡ(mem, 1));
    same("array over memory", @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡ(mem, 8)), 2), @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(arr.at<int64>(1)), 2), @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(arr), 2));
    same("array of another", @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(arr), 8), @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(arr), 8), @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(arr2), 8));
    same("struct over array", arr.Reinterpret<array<int64>, small>(), arr.at<int64>(0).Reinterpret<int64, small>(), arr.at<int64>(1).Reinterpret<int64, small>());
    same("field over array", arr.Reinterpret<array<int64>, small>().Ꮡb, arr.at<int64>(1), arr.at<int64>(0));
    same("added", @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arr), 8)), arr.at<int64>(1), arr.at<int64>(2));
    same("added, field", @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arr), 8)), arr.Reinterpret<array<int64>, small>().Ꮡb, arr.Reinterpret<array<int64>, small>().Ꮡa);
    same("field, added", arr2.Reinterpret<array<int64>, small>().Ꮡb, @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arr2), 8)), arr2.Reinterpret<array<int64>, small>().Ꮡa);
    same("element, added", arr2.at<int64>(2), @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arr2), 16)), @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(arr2), 24)));
    same("added elem", @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), 16)), Ꮡ(s, 2), Ꮡ(s, 1));
    var (o, o2) = (Ꮡ(new st(name: "o")), Ꮡ(new st(name: "p")));
    var seq = @unsafe.Slice(o.Ꮡseq.Reinterpret<uint32, byte>(), 4);
    var seq2 = @unsafe.Slice(o.Ꮡseq.Reinterpret<uint32, byte>(), 4);
    same("held field element", Ꮡ(seq, 1), Ꮡ(seq2, 1), Ꮡ(seq, 2));
    same("field bytes", @unsafe.ArrayPointer<byte>.Of(o.Ꮡseq, 4), @unsafe.ArrayPointer<byte>.Of(o.Ꮡseq, 4), @unsafe.ArrayPointer<byte>.Of(o2.Ꮡseq, 4));
    same("field word", o.Ꮡseq.Reinterpret<uint32, int32>(), o.Ꮡseq.Reinterpret<uint32, int32>(), o2.Ꮡseq.Reinterpret<uint32, int32>());
    same("inner view", o.Ꮡin.Reinterpret<st_in, int64>(), o.Ꮡin.of(st_in.Ꮡa).Reinterpret<int32, int64>(), o2.Ꮡin.Reinterpret<st_in, int64>());
    same("array field", o.at(st.Ꮡarr, 2), @unsafe.Pointer.To<uint16>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(o.Ꮡarr), 4)), o.at(st.Ꮡarr, 1));
    var (m, m2) = (Ꮡ(new mu(name: "m")), Ꮡ(new mu(name: "n")));
    same("mutex deep", m.Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>(), m.Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>(), m2.Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>());
    same("struct deep", m.Ꮡm.Reinterpret<mu_m, byte>(), m.Ꮡm.of(mu_m.Ꮡs).Reinterpret<@string, byte>(), m.Ꮡname.Reinterpret<@string, byte>());
    var ms = new slice<mu>(3);
    same("mutex in slice", Ꮡ(ms, 1).Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>(), Ꮡ(ms, 1).Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>(), Ꮡ(ms, 2).Ꮡm.of(mu_m.Ꮡmu).Reinterpret<Δsync.Mutex, byte>());
    same("struct in slice", Ꮡ(ms, 1).Reinterpret<mu, byte>(), Ꮡ(ms, 1).Ꮡname.Reinterpret<@string, byte>(), Ꮡ(ms, 2).Reinterpret<mu, byte>());
    same("func", @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(m.Ꮡname)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(m.Ꮡname)), @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(m2.Ꮡname)));

    ends("int64", [GoFunc("main.func1")] ж<int64> () => {
        var p = @new<int64>();
        p.Value = 5;
        return p;
    });
    ends("struct", [GoFunc("main.func2")] ж<small> () => Ꮡ(new small(1, 2)));
    ends("array", [GoFunc("main.func3")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>(4, [1])));
    ends("element", [GoFunc("main.func4")] ж<int64> () => Ꮡ(new slice<int64>(9), 3));
    ends("array of slice", [GoFunc("main.func5")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>.Alias(new slice<int64>(9), 4)));
    ends("struct element", [GoFunc("main.func6")] ж<small> () => Ꮡ(new slice<small>(9), 3));
    ends("field of element", [GoFunc("main.func7")] ж<int64> () => Ꮡ(new slice<small>(9), 3).Ꮡb);
    ends("array in struct", [GoFunc("main.func8")] [return: GoSigDims("func()([4])")] ж<array<uint16>> () => Ꮡ((Ꮡ(new st(name: "x"))).arr));
    ends("element in struct", [GoFunc("main.func9")] ж<uint16> () => Ꮡ((Ꮡ(new st(name: "x"))).arr).at<uint16>(1));
    ends("field", [GoFunc("main.func10")] ж<uint32> () => Ꮡ((Ꮡ(new st(name: "x"))).seq));
    ends("struct view", [GoFunc("main.func11")] ж<small> () => Ꮡ(array<int64>(4, [1])).Reinterpret<array<int64>, small>());
    ends("array view", [GoFunc("main.func12")] [return: GoSigDims("func()([4])")] ж<array<uint32>> () => @unsafe.Pointer.ToArray<uint32>(@unsafe.Pointer.FromPinnedBox(Ꮡ(array<int64>(4, [1]))), 4));
    ends("memory element", [GoFunc("main.func13")] ж<byte> () => Ꮡ(@unsafe.Slice(Ꮡ(array<int64>(4, [1])).Reinterpret<array<int64>, byte>(), 9), 5));
    ends("held field element", [GoFunc("main.func14")] ж<byte> () => Ꮡ(@unsafe.Slice(Ꮡ((Ꮡ(new st(name: "x"))).seq).Reinterpret<uint32, byte>(), 4), 1));
    ends("added", [GoFunc("main.func15")] ж<int64> () => @unsafe.Pointer.To<int64>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(array<int64>(4, [1]))), 8)));
    ends("view of view", [GoFunc("main.func16")] ж<int32> () => Ꮡ(array<int64>(4, [1])).Reinterpret<array<int64>, small>().Ꮡb.Reinterpret<int64, int32>());
    final("array", [GoFunc("main.func17")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>(4, [1])));
    final("element", [GoFunc("main.func18")] ж<int64> () => Ꮡ(new slice<int64>(9), 0));
    final("struct", [GoFunc("main.func19")] ж<small> () => Ꮡ(new small(1, 2)));
    final("struct view", [GoFunc("main.func20")] ж<small> () => Ꮡ(array<int64>(4, [1])).Reinterpret<array<int64>, small>());
    final("array of slice", [GoFunc("main.func21")] [return: GoSigDims("func()([4])")] ж<array<int64>> () => Ꮡ(array<int64>.Alias(new slice<int64>(9), 4)));
    final("rec", [GoFunc("main.func22")] ж<st> () => Ꮡ(new st(name: "x")));

    gone("finalizer reads", [GoFunc("main.func23")] () => {
        var d = new channel<int64>(1);
        var a = Ꮡ(array<int64>([1, 2, 3, 4]));
        taken(a);
        var dʗ1 = d;
        runtime.SetFinalizer(a.OrTypedNil(4L), [GoFunc("main.func23.1")] ([GoArrayDims(4)] ж<array<int64>> aΔ1) => {
            aΔ1.Value[1]++;
            dʗ1.ᐸꟷ(aΔ1.Value[1] + aΔ1.Value[3]);
        });
        var dʗ2 = d;
        return [GoFunc("main.func23.2")] () => len(dʗ2) == 1 && ᐸꟷ(dʗ2) == 7;
    });

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var made = new slice<weak.Pointer<byte>>(64);
    foreach (var i in range(len(made))) {
        Ꮡwg.Add(1);
        var arrʗ1 = arr;
        var madeʗ1 = made;
        goǃ([GoFunc("main.func24")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            foreach (var _ᴛ1 in range(200)) {
                madeʗ1[i] = weak.Make<byte>(arrʗ1.Reinterpret<array<int64>, byte>());
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    nint n = 0;
    foreach (var (_, w) in range(made)) {
        if (w == made[0] && w.Value() == arr.at<int64>(0).Reinterpret<int64, byte>()) {
            n++;
        }
    }
    fmt.Println("many", n);
    equalPointers();
    assignedArrays();
    objectsThatLive();
    movedPointers();
    runtime.KeepAlive(ms);
    runtime.KeepAlive(o2.OrTypedNil());
    runtime.KeepAlive(m2.OrTypedNil());
}

} // end main_package
