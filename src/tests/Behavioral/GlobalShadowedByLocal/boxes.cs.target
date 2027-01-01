namespace go;

using fmt = fmt_package;
using Δsync = sync_package;

partial class main_package {

partial struct settings {
    internal nint n;
    internal array<nint> list = new(2);
    internal Δsync.Mutex mu;
}

internal static void inc(this ref settings s) { s.n++; }
internal static ж<settings> self(this ж<settings> Ꮡs) { return Ꮡs; }

internal static readonly ж<settings> Ꮡconf = new StaticBox<settings>(new settings());
internal static ref settings conf => ref ((StaticBox<settings>)Ꮡconf).ValueSlot;
internal static readonly ж<array<nint>> Ꮡtable = new StaticBox<array<nint>>(new array<nint>(3));
internal static ref array<nint> table => ref ((StaticBox<array<nint>>)Ꮡtable).ValueSlot;
internal static readonly ж<Δsync.Mutex> Ꮡmu = new StaticBox<Δsync.Mutex>(default(Δsync.Mutex));
internal static ref Δsync.Mutex mu => ref ((StaticBox<Δsync.Mutex>)Ꮡmu).ValueSlot;
internal static readonly ж<nint> Ꮡtotal = new StaticBox<nint>(default(nint));
internal static ref nint total => ref ((StaticBox<nint>)Ꮡtotal).ValueSlot;
internal static readonly ж<ж<settings>> Ꮡhead = new StaticBox<ж<settings>>(Ꮡ(new settings()));
internal static ref ж<settings> head => ref ((StaticBox<ж<settings>>)Ꮡhead).ValueSlot;

internal static void fieldThenLocal() {
    var p = main_package.Ꮡconf.Ꮡn;
    p.Value = 3;
    nint confΔ1 = p.Value + 1;
    fmt.Println("field", confΔ1, p.Value);
}

internal static void elementThenLocal() {
    var p = main_package.Ꮡtable.at<nint>(1);
    p.Value = 4;
    var tableΔ1 = main_package.table[..];
    tableΔ1[0]++;
    fmt.Println("element", tableΔ1, p.Value);
}

internal static partial void methodsThenLocal() {
    main_package.Ꮡconf.Ꮡmu.Lock();
    var f = main_package.Ꮡconf.inc;
    f();
    Ꮡconf.self().inc();
    main_package.Ꮡconf.Ꮡmu.Unlock();
    nint confΔ1 = main_package.conf.n;
    fmt.Println("methods", confΔ1);
}

internal static void wholeThenLocal() {
    var (p, q) = (main_package.Ꮡconf, main_package.Ꮡtotal);
    p.n++;
    q.Value = 7;
    nint confΔ1 = main_package.conf.n;
    nint totalΔ1 = main_package.total + 1;
    fmt.Println("whole", confΔ1, totalΔ1, p.n, q.Value);
}

internal static partial void deferredThenLocal() { GoFrame ᒐ = default; try {
    Ꮡmu.Lock();
    defer(main_package.Ꮡmu.Unlock, ref ᒐ);
    defer(main_package.Ꮡconf.inc, ref ᒐ);
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("deferredThenLocal.func1")] (ж<nint> pΔ1) => {
        pΔ1.Value = 5;
        doneʗ1.ᐸꟷ(1);
    }, main_package.Ꮡconf.at(settings.Ꮡlist, 1));
    ᐸꟷ(done);
    var p = main_package.head.Ꮡn;
    p.Value = 9;
    nint muΔ1 = 1;
    @string confΔ1 = "s";
    var headΔ1 = main_package.head.Value.ΔClone();
    fmt.Println("deferred", muΔ1, confΔ1, headΔ1.n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void rangeTarget() {
    foreach (var iᴛ1 in range(3)) {
        main_package.conf.list[0] = iᴛ1;
    }
    var (p, q) = (main_package.Ꮡconf.Ꮡlist, main_package.Ꮡconf);
    p.Value[0]++;
    var confΔ1 = q.list.Clone();
    fmt.Println("range", confΔ1);
}

internal static void shadowedBoxes() {
    fieldThenLocal();
    elementThenLocal();
    methodsThenLocal();
    wholeThenLocal();
    deferredThenLocal();
    rangeTarget();
    fmt.Println(conf.n, conf.list, table, total, head.n);
}

} // end main_package
