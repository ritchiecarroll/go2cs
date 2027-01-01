namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;
using go.sync;

partial class main_package {

partial struct Enum /*num:int32*/;

partial struct msg {
    internal ж<Enum> e;
}

partial struct pointer {
    internal @unsafe.Pointer p;
}

internal static void set⁔(/*this*/ pointer p, @unsafe.Pointer v) { atomic.StorePointer(@unsafe.Pointer.To<@unsafe.Pointer>(p.p), v); }
internal static @unsafe.Pointer get⁔(/*this*/ pointer p) { return atomic.LoadPointer(@unsafe.Pointer.To<@unsafe.Pointer>(p.p)); }
internal static bool setIfNil⁔(/*this*/ pointer p, @unsafe.Pointer v) {
    return atomic.CompareAndSwapPointer(@unsafe.Pointer.To<@unsafe.Pointer>(p.p), nil, v);
}

internal static void otherViews() {
    ref var a = ref heap<int32>(out var Ꮡa);
    a = (int32)1;
    ref var b = ref heap<int32>(out var Ꮡb);
    b = (int32)2;
    ref var old = ref heap<Enum>(out var Ꮡold);
    old = (Enum)100;
    @try("other view, in the call", [GoFunc("otherViews.func1")] () => {
        var x = Ꮡ(new msg(e: Ꮡold));
        var vp = x.Ꮡe.Reinterpret<ж<Enum>, ж<int32>>();
        var was = @unsafe.Pointer.To<Enum>(atomic.SwapPointer(vp, Ꮡa));
        var now = x.e.Value;
        var ok = atomic.CompareAndSwapPointer(vp, Ꮡa, Ꮡb);
        var stale = atomic.CompareAndSwapPointer(vp, Ꮡa, @unsafe.Pointer.To<int32>(@unsafe.Pointer.FromPinnedBox(Ꮡold)));
        return fmt.Sprint(was.Value, now, ok, stale, x.e.Value, (vp.ValueSlot).Value);
    });
    @try("other view, kept, store", [GoFunc("otherViews.func2")] () => {
        var x = Ꮡ(new msg(e: Ꮡold));
        var vp = x.Ꮡe.Reinterpret<ж<Enum>, ж<int32>>();
        var up = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(vp));
        atomic.StorePointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡa));
        var now = x.e.Value;
        var was = @unsafe.Pointer.To<Enum>(atomic.SwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡb)));
        return fmt.Sprint(now, was.Value, x.e.Value, (vp.ValueSlot).Value);
    });
    @try("other view, kept, compare and swap", [GoFunc("otherViews.func3")] () => {
        var x = Ꮡ(new msg(e: Ꮡold));
        var vp = x.Ꮡe.Reinterpret<ж<Enum>, ж<int32>>();
        var up = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(vp));
        var was = @unsafe.Pointer.To<Enum>(atomic.SwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡa)));
        var right = atomic.CompareAndSwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡa), @unsafe.Pointer.FromPinnedBox(Ꮡb));
        var stale = atomic.CompareAndSwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡa), @unsafe.Pointer.FromPinnedBox(Ꮡold));
        var now = x.e.Value;
        x.e = Ꮡold;
        var direct = atomic.CompareAndSwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡold), @unsafe.Pointer.FromPinnedBox(Ꮡa));
        @string after = fmt.Sprint(x.e.Value, (vp.ValueSlot).Value);
        var none = atomic.CompareAndSwapPointer(up, @unsafe.Pointer.FromPinnedBox(Ꮡa), nil);
        return fmt.Sprint(was.Value, right, stale, now, direct, after, none, x.e == nil, vp.ValueSlot == nil);
    });
    @try("other view, in an unsafe.Pointer of a struct", [GoFunc("otherViews.func4")] () => {
        var x = Ꮡ(new msg());
        var p = new pointer(@unsafe.Pointer.FromBox(x.Ꮡe));
        var (first, second) = (p.setIfNil(@unsafe.Pointer.FromPinnedBox(Ꮡold)), p.setIfNil(@unsafe.Pointer.FromPinnedBox(Ꮡb)));
        var was = x.e.Value;
        p.set(@unsafe.Pointer.FromPinnedBox(Ꮡa));
        var now = x.e.Value;
        ref var five = ref heap<Enum>(out var Ꮡfive);
        five = (Enum)5;
        x.e = Ꮡfive;
        return fmt.Sprint(first, second, was, now, ~@unsafe.Pointer.To<Enum>(p.get()));
    });
    @try("other view, eight goroutines", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("otherViews.func5")] () => {
        var x = Ꮡ(new msg());
        var up = @unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromBox(x.Ꮡe.Reinterpret<ж<Enum>, ж<int32>>()));
        var vals = new slice<int32>(8);
        ref var wins = ref heap(new atomic.Int32(), out var Ꮡwins);
        ref var wrong = ref heap(new atomic.Int32(), out var Ꮡwrong);
        ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
        foreach (var i in range(len(vals))) {
            vals[i] = (int32)(i + 1);
            Ꮡwg.Add(1);
            var upʗ1 = up;
            var valsʗ1 = vals;
            var xʗ1 = x;
            goǃ([GoFunc("otherViews.func5.1")] () => { GoFrame ᒐ = default; try {
                defer(Ꮡwg.Done, ref ᒐ);
                foreach (var _ᴛ1 in range(2000)) {
                    if (atomic.CompareAndSwapPointer(upʗ1, nil, @unsafe.Pointer.FromPinnedBox(Ꮡ(valsʗ1, i)))) {
                        Ꮡwins.Add(1);
                        var got = xʗ1.e; if (got == nil || got.Value != ((Enum)(int32)(i + 1))) {
                            Ꮡwrong.Add(1);
                        }
                        atomic.StorePointer(upʗ1, nil);
                    }
                }
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        }
        Ꮡwg.Wait();
        return fmt.Sprint(Ꮡwins.Load() > 0, Ꮡwrong.Load(), x.e == nil);
    });
}

} // end main_package
