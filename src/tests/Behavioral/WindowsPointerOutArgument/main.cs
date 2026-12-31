namespace go;

using fmt = fmt_package;
using syscall = syscall_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct sid {
    public byte Revision, Count;
    public byte A0, A1, A2, A3, A4, A5;
    public uint32 Sub;
}

partial struct holder {
    internal int32 n;
    internal ж<sid> p;
}

internal static ж<syscall.LazyDLL> advapi = syscall.NewLazyDLL("advapi32.dll");
internal static ж<syscall.LazyProc> toSid = advapi.NewProc("ConvertStringSidToSidW");
internal static ж<syscall.LazyProc> equalSid = advapi.NewProc("EqualSid");

internal static void show(@string name, uintptr r, ж<sid> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    fmt.Println(name, r, Ꮡp != nil);

    if (Ꮡp != nil) {
        fmt.Println(p.Revision, p.Count, p.A5, p.Sub, p);
    }
}

internal static void main() {
    var (text, _) = syscall.UTF16PtrFromString("S-1-5-18");
    var (bad, _) = syscall.UTF16PtrFromString("no SID");

    ref var a = ref heap<ж<sid>>(out var Ꮡa);
    var ᴋ0 = text;
    var ᴋ1 = Ꮡa;
        var (r, _, _) = syscall.SyscallN(toSid.Addr(), (uintptr)ᴋ0, (uintptr)ᴋ1);
    System.GC.KeepAlive(ᴋ0);
    System.GC.KeepAlive(ᴋ1);
    show("SyscallN", r, a);

    ref var b = ref heap<ж<sid>>(out var Ꮡb);
    var ᴋ2 = text;
    var ᴋ3 = Ꮡb;
    (r, _, _) = toSid.Call((uintptr)ᴋ2, (uintptr)ᴋ3);
    System.GC.KeepAlive(ᴋ2);
    System.GC.KeepAlive(ᴋ3);
    show("LazyProc.Call", r, b);

    var proc = syscall.MustLoadDLL("advapi32.dll").MustFindProc("ConvertStringSidToSidW");
    ref var c = ref heap<ж<sid>>(out var Ꮡc);
    var ᴋ4 = text;
    var ᴋ5 = Ꮡc;
    (r, _, _) = proc.Call((uintptr)ᴋ4, (uintptr)ᴋ5);
    System.GC.KeepAlive(ᴋ4);
    System.GC.KeepAlive(ᴋ5);
    show("Proc.Call", r, c);

    ref var h = ref heap<holder>(new holder(n: 7), out var Ꮡh);
    var ᴋ6 = text;
    var ᴋ7 = Ꮡh.Ꮡp;
    (r, _, _) = toSid.Call((uintptr)ᴋ6, (uintptr)ᴋ7);
    System.GC.KeepAlive(ᴋ6);
    System.GC.KeepAlive(ᴋ7);
    show("field", r, h.p);
    fmt.Println(h.n);

    var list = new slice<ж<sid>>(3);
    var ᴋ8 = text;
    var ᴋ9 = Ꮡ(list, 1);
    (r, _, _) = toSid.Call((uintptr)ᴋ8, (uintptr)ᴋ9);
    System.GC.KeepAlive(ᴋ8);
    System.GC.KeepAlive(ᴋ9);
    show("element", r, list[1]);
    fmt.Println(list[0] == nil, list[2] == nil);

    ref var d = ref heap<ж<sid>>(out var Ꮡd);
    var where = Ꮡd;
    var ᴋ10 = text;
    var ᴋ11 = where;
    (r, _, _) = toSid.Call((uintptr)ᴋ10, (uintptr)ᴋ11);
    System.GC.KeepAlive(ᴋ10);
    System.GC.KeepAlive(ᴋ11);
    show("**T", r, d);

    ref var mine = ref heap<sid>(new sid(Revision: 9, Sub: 99), out var Ꮡmine);
    ref var e = ref heap<ж<sid>>(Ꮡmine, out var Ꮡe);
    var ᴋ12 = text;
    var ᴋ13 = Ꮡe;
    (r, _, _) = toSid.Call((uintptr)ᴋ12, (uintptr)ᴋ13);
    System.GC.KeepAlive(ᴋ12);
    System.GC.KeepAlive(ᴋ13);
    show("replaced", r, e);
    fmt.Println(mine.Revision, mine.Sub, e == Ꮡmine);

    ref var f = ref heap<ж<sid>>(Ꮡmine, out var Ꮡf);
    var ᴋ14 = bad;
    var ᴋ15 = Ꮡf;
    (r, _, _) = toSid.Call((uintptr)ᴋ14, (uintptr)ᴋ15);
    System.GC.KeepAlive(ᴋ14);
    System.GC.KeepAlive(ᴋ15);
    fmt.Println("failed", r, f == Ꮡmine, f.Sub);

    var ᴋ16 = a;
    var ᴋ17 = b;
    (r, _, _) = equalSid.Call((uintptr)ᴋ16, (uintptr)ᴋ17);
    System.GC.KeepAlive(ᴋ16);
    System.GC.KeepAlive(ᴋ17);
    fmt.Println("equal", (uintptr)(r & 0xff) != 0);
    b.Sub = 19;
    var ᴋ18 = a;
    var ᴋ19 = b;
    (r, _, _) = equalSid.Call((uintptr)ᴋ18, (uintptr)ᴋ19);
    System.GC.KeepAlive(ᴋ18);
    System.GC.KeepAlive(ᴋ19);
    fmt.Println("equal", (uintptr)(r & 0xff) != 0, b.Sub, a.Sub);
}

} // end main_package
