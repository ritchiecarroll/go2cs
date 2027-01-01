namespace go;

using fmt = fmt_package;
using header = HeaderStoresHandedOn.header_package;
using storer = HeaderStoresHandedOn.storer_package;
using @unsafe = unsafe_package;
using HeaderStoresHandedOn;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype, data;
}

internal static ж<eface> viewOf(ж<any> i) { return i.Reinterpret<any, eface>(); }

partial struct node {
    internal @unsafe.Pointer next, prev;
}

internal static partial void main() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] void @try(@string name, Action<ж<any>, ж<any>> f) {
        ref var k = ref heap<any>(out var Ꮡk);
        k = (@string)"old";
        ref var src = ref heap<any>(out var Ꮡsrc);
        src = 42.5D;
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func1.1.1")] () => {
                var r = recover(); if (r != nil) {
                    fmt.Println(name, "panic", r);
                }
            }, ref ᒐ);
            f(Ꮡk, Ꮡsrc);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        fmt.Printf("%s: %v %T\n"u8, name, Ꮡk.ValueSlot, Ꮡk.ValueSlot);
    }

    @try("own whole", [GoFunc("main.func2")] (ж<any> k, ж<any> src) => {
        global::go.golib.HeaderStore.Copy(viewOf(k), viewOf(src));
    });
    @try("own fields", [GoFunc("main.func3")] (ж<any> k, ж<any> src) => {
        var (e, s) = (viewOf(k), viewOf(src));
        e.rtype = s.rtype;
        global::go.golib.HeaderStore.Commit(e);
        e.data = s.data;
        global::go.golib.HeaderStore.Commit(e);
    });
    @try("own pair", [GoFunc("main.func4")] (ж<any> k, ж<any> src) => {
        var (e, s) = (viewOf(k), viewOf(src));
        (e.rtype, e.data) = (s.rtype, s.data);
        global::go.golib.HeaderStore.Commit(e);
    });
    @try("own data", [GoFunc("main.func5")] (ж<any> k, ж<any> src) => {
        ref var x = ref heap<@string>("new", out var Ꮡx);
        var headerᴛ1 = viewOf(k);
        headerᴛ1.data = @unsafe.Pointer.FromPinnedBox(Ꮡx);
        global::go.golib.HeaderStore.Commit(headerᴛ1);
    });
    @try("own nil", [GoFunc("main.func6")] (ж<any> k, ж<any> src) => {
        global::go.golib.HeaderStore.Store(viewOf(k), new eface());
    });
    @try("copy", [GoFunc("main.func7")] (ж<any> k, ж<any> src) => {
        storer.Copy(header.Of(k), header.Of(src));
    });
    @try("fields", [GoFunc("main.func8")] (ж<any> k, ж<any> src) => {
        storer.Fields(header.Of(k), header.Of(src));
    });
    @try("one by one", [GoFunc("main.func9")] (ж<any> k, ж<any> src) => {
        storer.OneByOne(header.Of(k), header.Of(src));
    });
    @try("data", [GoFunc("main.func10")] (ж<any> k, ж<any> src) => {
        ref var x = ref heap<@string>("new", out var Ꮡx);
        storer.Data(header.Of(k), @unsafe.Pointer.FromPinnedBox(Ꮡx));
    });
    @try("kept", [GoFunc("main.func11")] (ж<any> k, ж<any> src) => {
        storer.Kept(header.Of(k), header.Of(src));
    });
    @try("clear", [GoFunc("main.func12")] (ж<any> k, ж<any> src) => {
        storer.Clear(header.Of(k));
    });
    @try("method", [GoFunc("main.func13")] (ж<any> k, ж<any> src) => {
        storer.Method(header.Of(k), header.Of(src));
    });
    @try("closure", [GoFunc("main.func14")] (ж<any> k, ж<any> src) => {
        storer.InClosure(header.Of(k), header.Of(src));
    });
    @try("moved", [GoFunc("main.func15")] (ж<any> k, ж<any> src) => {
        ref var x = ref heap<@string>("new", out var Ꮡx);
        storer.Moved(header.Of(k), Ꮡ(new header.Plain(A: @unsafe.Pointer.FromPinnedBox(Ꮡx), B: @unsafe.Pointer.FromPinnedBox(Ꮡx))));
    });

    generics();
    clauses();

    ref var n = ref heap(new node(), out var Ꮡn);
    (n.next, n.prev) = (@unsafe.Pointer.FromPinnedBox(Ꮡn), default);
    var p = Ꮡn;
    p.prev = p.next;
    global::go.golib.HeaderStore.Commit(p);
    var q = @unsafe.Pointer.To<node>(p.next);
    q.next = default;
    global::go.golib.HeaderStore.Commit(q);
    fmt.Println(n.next == nil, n.prev == @unsafe.Pointer.FromPinnedBox(Ꮡn));
}

} // end main_package
