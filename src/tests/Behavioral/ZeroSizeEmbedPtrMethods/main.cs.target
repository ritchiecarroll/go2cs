namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.InteropServices;

partial class main_package {

partial interface Any {
    nint Size();
    error LastError();
    int32 ToInt32();
}

partial struct baseAny {
}

internal static nint Size(this ref baseAny a) { return 0; }
internal static error LastError(this ref baseAny a) { return default; }

internal static void Reset(this ref baseAny a) { a = new baseAny(); }

[StructLayout(LayoutKind.Explicit, Size = 4)] partial struct int32Any {
    [FieldOffset(0)] /*embed*/ internal readonly baseAny baseAny;
    [FieldOffset(0)] internal int32 val;
}

internal static int32 ToInt32(this ref int32Any a) { return a.val; }

partial struct noCopy {
}

internal static void Lock(this ref noCopy _) { }
internal static void Unlock(this ref noCopy _) { }

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct counter {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] internal uint64 n;
}

partial struct deep {
    /*embed*/ internal int32Any int32Any;
    internal uint16 tag;
}

internal static partial void main() {
    var v = new int32Any(val: 42);
    int32Any.ᏑbaseAny(ref v).Reset();

    fmt.Println("value:", int32Any.ᏑbaseAny(ref v).Size(), int32Any.ᏑbaseAny(ref v).LastError() == nil, v.ToInt32(), int32Any.ᏑbaseAny(ref v).Size());

    var p = Ꮡ(new int32Any(val: 7));
    p.of(int32Any.ᏑbaseAny).Reset();

    Any a = new int32AnyжAny(p);
    fmt.Println("pointer:", p.of(int32Any.ᏑbaseAny).Size(), a.Size(), a.ToInt32(), a.LastError() == nil);

    ref var c = ref heap<counter>(new counter(n: 3), out var Ꮡc);
    Ꮡc.of(counter.ᏑnoCopy).Lock();
    c.n++;
    Ꮡc.of(counter.ᏑnoCopy).Unlock();

    Δsync.Locker l = new counterжLocker(Ꮡc);
    l.Lock();
    c.n++;
    l.Unlock();
    fmt.Println("noCopy:", c.n);

    ref var d = ref heap<deep>(new deep(new int32Any(val: 9), 2), out var Ꮡd);
    Ꮡd.of(deep.ᏑbaseAny).Reset();

    Any da = new deepжAny(Ꮡd);
    fmt.Println("deep:", Ꮡd.of(deep.ᏑbaseAny).Size(), da.Size(), da.ToInt32(), d.tag, d.val);

    var (_, valueIsAny) = ((any)v)._<Any>(ᐧ);
    var (_, valueIsLocker) = ((any)new counter())._<Δsync.Locker>(ᐧ);
    var (_, deepPtrIsLocker) = ((any)(Ꮡd))._<Δsync.Locker>(ᐧ);
    fmt.Println("sets:", valueIsAny, valueIsLocker, deepPtrIsLocker);
}

} // end main_package
