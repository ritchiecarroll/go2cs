namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct spot {
    public nint N, M;
    public array<nint> A = new(2);
}

internal static void add(this ref spot s, nint d) { s.N += d; }

internal static readonly ж<nint> Ꮡtally = new StaticBox<nint>(default(nint));
internal static ref nint tally => ref ((StaticBox<nint>)Ꮡtally).ValueSlot;
internal static readonly ж<spot> Ꮡplace = new StaticBox<spot>(new spot());
internal static ref spot place => ref ((StaticBox<spot>)Ꮡplace).ValueSlot;
internal static readonly ж<@string> Ꮡword = new StaticBox<@string>("package");
internal static ref @string word => ref ((StaticBox<@string>)Ꮡword).ValueSlot;

internal static void addressBeforeLocal() {
    var (p, q, r, w) = (Ꮡtally, Ꮡplace.ᏑM, Ꮡplace.at(spot.ᏑA, 1), Ꮡword);
    (p.Value, q.Value, r.Value) = (4, 5, 6);
    main_package.place.add(1);
    fmt.Println(main_package.tally, main_package.place, w.Value);
    ref var tallyΔ1 = ref heap<nint>(1, out var ᏑtallyΔ1);
    var t = ᏑtallyΔ1;
    t.Value++;
    var placeΔ1 = new spot(N: 9);
    placeΔ1.add(1);
    var wordΔ1 = slice<@string>([w.Value, "local"]);
    fmt.Println(tallyΔ1, p.Value, placeΔ1, q.Value, r.Value, wordΔ1);
}

internal static void addressAndRange() {
    var (p, q) = (Ꮡtally, Ꮡplace);
    foreach (var iᴛ1 in range(3)) {
        main_package.tally = iᴛ1;
    }
    foreach (var (iᴛ2, vᴛ1) in range(slice<nint>([7, 8, 9]))) {
        main_package.tally = iᴛ2;
        main_package.place.A[0] = vᴛ1;

    }
    foreach (var (_, vᴛ2) in range(array<nint>([20, 30]))) {
        main_package.place.N = vᴛ2;

    }
    foreach (var (kᴛ1, _) in new map<@string, nint>{["key"] = 1}) {
        main_package.word = kᴛ1;

    }
    main_package.place.add(1);
    fmt.Println(p.Value, q.Value, (Ꮡword).Value);
}

internal static void addressInClosure() {
    [GoFunc("addressInClosure.func1")] ж<nint> f() => Ꮡtally;
    foreach (var iᴛ1 in range(6)) {
        main_package.tally = iᴛ1;
    }
    {
        nint tallyΔ1 = 100;
        tallyΔ1++;
    }
    f().Value++;
    fmt.Println(main_package.tally);
}

internal static void methodBeforeLocal() { GoFrame ᒐ = default; try {
    var f = Ꮡplace.add;
    defer([GoFunc("methodBeforeLocal.func1")] () => {
        fmt.Println(f0().Value.ΔClone(), word);
    }, ref ᒐ);
    defer(Ꮡplace.add, (nint)1000, ref ᒐ);
    f(100);
    @string placeΔ1 = "local";
    fmt.Println(placeΔ1, f0().Value.ΔClone());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<spot> f0() { return Ꮡplace; }

internal static void addresses() {
    addressBeforeLocal();
    addressAndRange();
    addressInClosure();
    methodBeforeLocal();
}

} // end main_package
