namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using System.Runtime.CompilerServices;
using go.sync;

partial class main_package {

partial struct node {
    internal nint id;
    internal ж<node> next;
}

partial struct list {
    internal node first;
    internal array<nint> ids = new(2);
    internal triple arr;
}

partial struct number /*num:nint*/;
partial struct triple /*[3]nint*/;

internal static void equalPointers() {
    var nodes = new slice<node>(3);
    ref var p = ref heap(new atomic.Pointer<node>(), out var Ꮡp);
    Ꮡp.Store(Ꮡ(nodes, 1));
    fmt.Println("cas element:", Ꮡp.Load() == Ꮡ(nodes, 1), Ꮡp.CompareAndSwap(Ꮡ(nodes, 2), nil), Ꮡp.CompareAndSwap(Ꮡ(nodes, 1), Ꮡ(nodes, 2)),
        Ꮡp.CompareAndSwap(Ꮡ(nodes, 1), nil), Ꮡp.Load() == Ꮡ(nodes, 2), Ꮡp.CompareAndSwap(Ꮡ(nodes, 2), nil), Ꮡp.Load() == nil, Ꮡp.CompareAndSwap(nil, Ꮡ(nodes, 0)));

    var l = Ꮡ(new list());
    Ꮡp.Store(l.Ꮡfirst);
    fmt.Println("cas field:", Ꮡp.CompareAndSwap(l.Ꮡfirst, l.Ꮡfirst), Ꮡp.CompareAndSwap(l.Ꮡfirst, nil), Ꮡp.Load() == nil);

    ref var i = ref heap(new atomic.Pointer<nint>(), out var Ꮡi);
    Ꮡi.Store(l.at(list.Ꮡids, 1));
    fmt.Print("cas int: ", Ꮡi.CompareAndSwap(l.at(list.Ꮡids, 0), nil), Ꮡi.CompareAndSwap(l.at(list.Ꮡids, 1), l.at(list.Ꮡids, 0)), " ");
    var n = @new<number>();
    Ꮡi.Store(n.Reinterpret<number, nint>());
    fmt.Println(Ꮡi.CompareAndSwap(n.Reinterpret<number, nint>(), Ꮡ(nodes, 0).Ꮡid), Ꮡi.CompareAndSwap(Ꮡ(nodes, 0).Ꮡid, nil), Ꮡi.Load() == nil);

    ref var a = ref heap(new atomic.Pointer<array<nint>>(), out var Ꮡa);
    Ꮡa.Store(l.Ꮡarr.Reinterpret<triple, array<nint>>());
    Ꮡa.Load().Value[2] = 7;
    fmt.Println("cas array:", Ꮡa.CompareAndSwap(l.Ꮡarr.Reinterpret<triple, array<nint>>(), ж<array<nint>>.NilBoxOfDims(3L)), Ꮡa.Load() == nil, l.arr.Clone());
}

internal static partial void freeList() {
    var nodes = new slice<node>(8);
    ref var head = ref heap(new atomic.Pointer<node>(), out var Ꮡhead);
    var nodesʗ1 = nodes;
    [GoFunc("freeList.func1")] void push(nint i) {
        for (;;) {
            var old = Ꮡhead.Load();
            nodesʗ1[i].next = old;
            if (Ꮡhead.CompareAndSwap(old, Ꮡ(nodesʗ1, i))) {
                return;
            }
        }
    }
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    foreach (var i in range(len(nodes))) {
        nodes[i].id = i;
        Ꮡwg.Add(1);
        var pushʗ1 = push;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("freeList.func2")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            pushʗ1(i);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }
    Ꮡwg.Wait();
    nint sum = 0;
    nint count = 0;
    for (var n = Ꮡhead.Load(); n != nil; n = n.next) {
        if (!Ꮡhead.CompareAndSwap(Ꮡ(nodes, n.id), n.next)) {
            fmt.Println("not the head:", n.id);
        }
        sum += n.id;
        count++;
    }
    fmt.Println("free list:", count, sum, Ꮡhead.Load() == nil);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object valueˢ = (@string)"value"u8;

internal static void main() {
    ref var p = ref heap(new atomic.Pointer<any>(), out var Ꮡp);

    fmt.Println("zero:", Ꮡp.Load() == nil);

    ref var i = ref heap<any>(out var Ꮡi);
    var pi = Ꮡi;
    Ꮡp.Store(pi);
    fmt.Println("store &nil:", Ꮡp.Load() == nil, Ꮡp.Load() == pi, Ꮡp.Load().ValueSlot == nil);

    pi.ValueSlot = valueˢ;
    fmt.Println("through pointer:", Ꮡp.Load().ValueSlot);

    var old = Ꮡp.Swap(nil);
    fmt.Println("swap out:", old == pi, Ꮡp.Load() == nil);

    ref var j = ref heap<any>(out var Ꮡj);
    var pj = Ꮡj;
    old = Ꮡp.Swap(pj);
    fmt.Println("swap in:", old == nil, Ꮡp.Load() == pj);

    var a = @new<any>();
    var b = @new<any>();
    fmt.Println("sentinels:", a == nil, b == nil, a == b, a.ValueSlot == nil);

    Ꮡp.Store(a);
    fmt.Println("cas nil:", Ꮡp.CompareAndSwap(nil, b));
    fmt.Println("cas wrong sentinel:", Ꮡp.CompareAndSwap(b, nil));
    fmt.Println("cas right sentinel:", Ꮡp.CompareAndSwap(a, b), Ꮡp.Load() == b);

    Ꮡp.Store(nil);
    fmt.Println("cas from nil:", Ꮡp.CompareAndSwap(nil, a), Ꮡp.Load() == a);

    ref var q = ref heap(new atomic.Pointer<ж<nint>>(), out var Ꮡq);
    var pp = @new<ж<nint>>();
    Ꮡq.Store(pp);
    fmt.Println("ptr-to-nil-ptr:", Ꮡq.Load() == nil, Ꮡq.Load() == pp, Ꮡq.Load().ValueSlot == nil);

    equalPointers();
    freeList();
}

} // end main_package
