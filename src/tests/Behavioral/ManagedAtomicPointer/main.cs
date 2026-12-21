namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using @unsafe = unsafe_package;
using sync;

partial class main_package {

partial struct proc {
    internal nint addr;
}

partial struct lazyProc {
    internal ж<proc> p;
}

internal static bool find(this ж<lazyProc> Ꮡl) {
    if (atomic.LoadPointer(Ꮡl.Ꮡp) == nil) {
        atomic.StorePointer(Ꮡl.Ꮡp, Ꮡ(new proc(addr: 42)));
        return true;
    }
    return false;
}

internal static void identity() {
    ref var a = ref heap(new int32(), out var Ꮡa);
    ref var b = ref heap(new int32(), out var Ꮡb);
    @unsafe.Pointer pa = @unsafe.Pointer.FromPinnedBox(Ꮡa);
    @unsafe.Pointer pb = @unsafe.Pointer.FromPinnedBox(Ꮡb);
    @unsafe.Pointer pn = default;

    fmt.Println(pa == pa, pa == pb, pa != pb);
    fmt.Println(pn == pn, pn == pa, pa != pn);

    fmt.Println(@unsafe.Pointer.FromPinnedBox(Ꮡa) == pa);

    var table = slice<@unsafe.Pointer>([default, pa, pb]);
    nint same = 0;
    nint diff = 0;
    foreach (var (_, p) in range(table)) {
        @unsafe.Pointer k = p;
        if (k == p) {
            same++;
        }
        if (k != table[0]) {
            diff++;
        }
    }
    fmt.Println(same, diff);

    ref var l = ref heap(new lazyProc(), out var Ꮡl);
    @unsafe.Pointer fp = @unsafe.Pointer.FromBox(Ꮡl.Ꮡp);
    fmt.Println(fp == @unsafe.Pointer.FromBox(Ꮡl.Ꮡp), fp == pa);
}

internal static readonly ж<@unsafe.Pointer> Ꮡglobal = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer global => ref ((StaticBox<@unsafe.Pointer>)Ꮡglobal).ValueSlot;
internal static readonly ж<ж<proc>> ᏑglobalProc = new StaticBox<ж<proc>>(default(ж<proc>));
internal static ref ж<proc> globalProc => ref ((StaticBox<ж<proc>>)ᏑglobalProc).ValueSlot;

internal static void fromNil() { GoFrame ᒐ = default; try {
    ref var local = ref heap<@unsafe.Pointer>(out var Ꮡlocal);
    foreach (var (_, p) in range(slice<ж<@unsafe.Pointer>>([Ꮡlocal, Ꮡglobal, @new<@unsafe.Pointer>()]))) {
        fmt.Println(atomic.LoadPointer(p) == nil);
        atomic.StorePointer(p, @unsafe.Pointer.FromPinnedBox(Ꮡ(new proc(addr: 1))));
        var evalᴛ1 = atomic.LoadPointer(p);
        fmt.Println((@unsafe.Pointer.To<proc>(@unsafe.Pointer.LoadWord(p))).Value.addr, (@unsafe.Pointer.To<proc>(evalᴛ1)).Value.addr);
        atomic.StorePointer(p, nil);
        @unsafe.Pointer old = atomic.SwapPointer(p, @unsafe.Pointer.FromPinnedBox(Ꮡ(new proc(addr: 2))));
        fmt.Println(old == nil, (@unsafe.Pointer.To<proc>(@unsafe.Pointer.LoadWord(p))).Value.addr);
        old = atomic.SwapPointer(p, nil);
        fmt.Println((@unsafe.Pointer.To<proc>(old)).Value.addr, @unsafe.Pointer.LoadWord(p) == nil);
    }

    ref var q = ref heap<ж<proc>>(out var Ꮡq);
    fmt.Println(atomic.LoadPointer(Ꮡq) == nil);
    atomic.StorePointer(Ꮡq, Ꮡ(new proc(addr: 3)));
    atomic.StorePointer(ᏑglobalProc, Ꮡ(new proc(addr: 4)));
    fmt.Println(q.addr, globalProc.addr);

    defer([GoFunc("fromNil.func1")] () => {
        fmt.Println("nil address:", recover() != nil, Ꮡlocal.Value == nil);
    }, ref ᒐ);
    ж<@unsafe.Pointer> none = default;
    atomic.StorePointer(none, @unsafe.Pointer.FromPinnedBox(Ꮡ(new proc(addr: 5))));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var l = ref heap(new lazyProc(), out var Ꮡl);
    fmt.Println(Ꮡl.find());
    fmt.Println(Ꮡl.find());
    fmt.Println(l.p.addr);
    identity();
    fromNil();
}

} // end main_package
