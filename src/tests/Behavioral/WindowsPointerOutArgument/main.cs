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
    (r, _, _) = toSid.Call((uintptr)text, (uintptr)Ꮡb);
    show("LazyProc.Call", r, b);

    var proc = syscall.MustLoadDLL("advapi32.dll").MustFindProc("ConvertStringSidToSidW");
    ref var c = ref heap<ж<sid>>(out var Ꮡc);
    (r, _, _) = proc.Call((uintptr)text, (uintptr)Ꮡc);
    show("Proc.Call", r, c);

    ref var h = ref heap<holder>(new holder(n: 7), out var Ꮡh);
    (r, _, _) = toSid.Call((uintptr)text, (uintptr)Ꮡh.Ꮡp);
    show("field", r, h.p);
    fmt.Println(h.n);

    var list = new slice<ж<sid>>(3);
    (r, _, _) = toSid.Call((uintptr)text, (uintptr)Ꮡ(list, 1));
    show("element", r, list[1]);
    fmt.Println(list[0] == nil, list[2] == nil);

    ref var d = ref heap<ж<sid>>(out var Ꮡd);
    var where = Ꮡd;
    (r, _, _) = toSid.Call((uintptr)text, (uintptr)where);
    show("**T", r, d);

    ref var mine = ref heap<sid>(new sid(Revision: 9, Sub: 99), out var Ꮡmine);
    ref var e = ref heap<ж<sid>>(Ꮡmine, out var Ꮡe);
    (r, _, _) = toSid.Call((uintptr)text, (uintptr)Ꮡe);
    show("replaced", r, e);
    fmt.Println(mine.Revision, mine.Sub, e == Ꮡmine);

    ref var f = ref heap<ж<sid>>(Ꮡmine, out var Ꮡf);
    (r, _, _) = toSid.Call((uintptr)bad, (uintptr)Ꮡf);
    fmt.Println("failed", r, f == Ꮡmine, f.Sub);

    (r, _, _) = equalSid.Call((uintptr)a, (uintptr)b);
    fmt.Println("equal", (uintptr)(r & 0xff) != 0);
    b.Sub = 19;
    (r, _, _) = equalSid.Call((uintptr)a, (uintptr)b);
    fmt.Println("equal", (uintptr)(r & 0xff) != 0, b.Sub, a.Sub);
}

} // end main_package
