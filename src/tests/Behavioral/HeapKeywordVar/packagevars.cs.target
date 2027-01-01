namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct record_in /*dyn*/ {
    internal nint @out;
}

partial struct Δrecord {
    internal nint n;
    internal array<nint> @event = new(2);
    internal record_in @in;
}

internal static void inc(this ref Δrecord r) { r.n++; }
internal static ж<Δrecord> self(this ж<Δrecord> Ꮡr) { return Ꮡr; }

internal static readonly ж<array<nint>> Ꮡparams = new StaticBox<array<nint>>(new array<nint>(3));
internal static ref array<nint> @params => ref ((StaticBox<array<nint>>)Ꮡparams).ValueSlot;
internal static readonly ж<Δrecord> Ꮡlock = new StaticBox<Δrecord>(new Δrecord());
internal static ref Δrecord @lock => ref ((StaticBox<Δrecord>)Ꮡlock).ValueSlot;
internal static readonly ж<array<Δrecord>> Ꮡevent = new StaticBox<array<Δrecord>>(new array<Δrecord>(2, () => new()));
internal static ref array<Δrecord> @event => ref ((StaticBox<array<Δrecord>>)Ꮡevent).ValueSlot;
internal static readonly ж<array<array<nint>>> Ꮡfixed = new StaticBox<array<array<nint>>>(new array<array<nint>>(2, () => new(2)));
internal static ref array<array<nint>> @fixed => ref ((StaticBox<array<array<nint>>>)Ꮡfixed).ValueSlot;
internal static readonly ж<slice<Δrecord>> Ꮡref = new StaticBox<slice<Δrecord>>(new slice<Δrecord>(2, () => new()));
internal static ref slice<Δrecord> @ref => ref ((StaticBox<slice<Δrecord>>)Ꮡref).ValueSlot;
internal static readonly ж<ж<Δrecord>> Ꮡobject = new StaticBox<ж<Δrecord>>(Ꮡ(new Δrecord()));
internal static ref ж<Δrecord> @object => ref ((StaticBox<ж<Δrecord>>)Ꮡobject).ValueSlot;

internal static ж<nint> plus(ж<nint> Ꮡp, nint n) {
    ref var p = ref Ꮡp.DerefOrNull();

    p += n;
    return Ꮡp;
}

internal static partial void packageVars() {
    var p = Ꮡparams.at<nint>(1);
    p.Value = 1;
    nint i = 2;
    plus(Ꮡparams.at<nint>(i), 5);
    var whole = Ꮡparams;
    whole.Value[0] = 9;
    fmt.Println(@params, p.Value);

    var q = Ꮡlock.Ꮡn;
    q.Value = 2;
    var @in = Ꮡlock.Ꮡin;
    @in.Value.@out = 3;
    plus(Ꮡlock.at(main_package.Δrecord.Ꮡevent, 1), 4);
    plus(Ꮡlock.Ꮡin.of(record_in.Ꮡout), 1);
    Ꮡlock.self().inc();
    var inc = Ꮡlock.inc;
    inc();
    fmt.Println(@lock, q.Value);

    var e = Ꮡevent.at<Δrecord>(1);
    e.n = 6;
    plus(Ꮡevent.at<Δrecord>(i - 1).Ꮡn, 1);
    Ꮡevent.at<Δrecord>(0).self().inc();
    var arr = Ꮡevent.at<Δrecord>(0).Ꮡevent;
    arr.Value[1] = 7;
    fmt.Println(@event);

    plus(Ꮡfixed.at<array<nint>>(1).at<nint>(1), 8);
    var row = @fixed[1][..];
    row[0] = 9;
    plus(Ꮡ(@ref, 1).Ꮡn, 10);
    plus(@object.at(main_package.Δrecord.Ꮡevent, 0), 11);
    fmt.Println(@fixed, @ref, @object.Value);
}

} // end main_package
