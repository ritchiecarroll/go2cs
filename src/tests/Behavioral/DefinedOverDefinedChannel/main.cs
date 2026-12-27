namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using events = DefinedOverDefinedChannel.events_package;
using DefinedOverDefinedChannel;

partial class main_package {

partial struct queue /*chan nint*/;
partial struct requests /*queue*/;
partial struct backlog /*requests*/;

internal static void put(this requests r, nint v) { r.ᐸꟷ(v); }

partial struct other /*chan nint*/;

partial struct names /*global::go.DefinedOverDefinedChannel.events_package.Names*/;
/*[2]*/ partial struct pairs /*global::go.DefinedOverDefinedChannel.events_package.Pairs*/;
partial struct done /*global::go.DefinedOverDefinedChannel.events_package.Done*/;

partial struct pipe<T> /*chan T*/;
partial struct ints /*pipe<nint>*/;

partial struct source /*<-chan nint*/;
partial struct tap /*source*/;
partial struct sink /*chan<- nint*/;
partial struct drain /*sink*/;

partial struct server {
    internal requests @in;
    internal done stop;
}

internal static nint /*total*/ sum<C>(C c)
    where C : /* ~chan int */ IChannel<nint>, ISupportMake<C>, new()
{
    nint total = default;

    foreach (nint v in c) {
        total += v;
    }
    return total;
}

internal static bool trySend(requests r, nint v) {
    var rᴛ1 = r.ᐸꟷ(v, ꓸꓸꓸ);
    switch (builtin.trySelect(rᴛ1)) {
    case 0: {
        return true;
    }
    default: {
        return false;
    }}
}

internal static @string kind(any x) {
    switch (x.type()) {
    case queue: {
        return "queue";
    }
    case requests: {
        return "requests";
    }
    case backlog: {
        return "backlog";
    }
    case channel<nint> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        return "chan int";
    }}

    return "other";
}

internal static partial void main() {
    var r = new requests(2);
    r.put(7);
    fmt.Println(cap(r), len(r), ᐸꟷ<nint>(r));

    fmt.Println(trySend(r, 1), trySend(r, 2), trySend(r, 3));
    var b = (backlog)r;
    fmt.Println(ᐸꟷ<nint>(b), len(r), b == ((backlog)r));
    var q = (queue)(channel<nint>)b;
    fmt.Println(ᐸꟷ<nint>(q));

    var o = (other)(channel<nint>)q;
    o.ᐸꟷ(4);
    fmt.Println(ᐸꟷ<nint>(((queue)(channel<nint>)o)), kind(q), kind(r), kind(b), kind((channel<nint>)b));

    var n = new names(1);
    n.ᐸꟷ("a");
    fmt.Println(ᐸꟷ<@string>(((events.Names)n)));

    var p = new pairs(1);
    p.ᐸꟷ(array<nint>([1, 2]));
    fmt.Println(ᐸꟷ<array<nint>>(p));
    close<array<nint>>(p);
    var (zero, ok) = ᐸꟷ<array<nint>>(p, ꟷ);
    fmt.Println(zero, len(zero), ok);

    var i = new ints(3);
    i.ᐸꟷ(1);
    i.ᐸꟷ(2);
    close<nint>(i);
    fmt.Println(sum(i), sum((pipe<nint>)i));

    var c = new channel<nint>(1);
    tap t = c;
    drain d = c;
    d.ᐸꟷ(8);
    fmt.Println(ᐸꟷ<nint>(t));
    d.ᐸꟷ(9);
    fmt.Println(ᐸꟷ<nint>(((source)t)));
    fmt.Println(reflect.TypeOf(t).ChanDir(), reflect.TypeOf(d).ChanDir(), reflect.TypeOf((done)default).ChanDir(), reflect.TypeOf(r).ChanDir());
    fmt.Printf("%T %T %T %T %v\n"u8, r, b, n, t, reflect.TypeOf(r).Kind());

    var stop = new channel<EmptyStruct>(0);
    ref var s = ref heap<server>(new server(@in: r, stop: stop), out var Ꮡs);
    var sʗ1 = s;
    var stopʗ1 = stop;
    goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), stopʗ1, ref ᒐ);
        sʗ1.@in.ᐸꟷ(5);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ<EmptyStruct>(s.stop);
    fmt.Println(ᐸꟷ<nint>(s.@in));

    requests none = default;
    fmt.Println(none == nil, ((queue)none) == nil, len(none), ((requests)default) == none);
}

} // end main_package
