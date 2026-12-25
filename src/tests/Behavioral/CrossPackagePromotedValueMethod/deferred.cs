namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Record {
    internal array<nint> id = new(2);
    /*embed*/ public time_package.Time Time;
}

partial struct Entry {
    /*embed*/ public Record Record;
    internal nint n;
}

partial struct stampPtr {
    internal array<nint> id = new(2);
    /*embed*/ public ж<time_package.Time> Time;
}

partial struct sums {
    internal array<nint> n = new(2);
}

internal static void show(this sums s, @string what) {
    s = s.ΔClone();

    fmt.Println(what, s.n);
}

partial struct holder {
    internal array<nint> id = new(2);
    /*embed*/ internal sums sums;
}

internal static time.Time next = time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC);

internal static @string seen(slice<byte> b) { return (@string)(b[..4]); }

internal static slice<byte> /*b*/ deferredValue() { slice<byte> b = default; GoFrame ᒐ = default; try {
    b = new slice<byte>(0, 40);
    var bʗ1 = b;
    defer([GoFunc("deferredValue.func1")] () => {
        fmt.Println("value", seen(bʗ1[..40]), seen(bʗ1[10..40]));
    }, ref ᒐ);
    ref var r = ref heap<Record>(new Record(Time: @base), out var Ꮡr);
    ref var e = ref heap<Entry>(new Entry(Record: r.ΔClone()), out var Ꮡe);
    var rʗ1 = r;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), rʗ1.Time, b, (@string)"2006", ref ᒐ);
    var eʗ1 = e;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), eʗ1.Record.Time, b[10..10], (@string)"2006", ref ᒐ);
    (r.Time, e.Time) = (next, next);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return b; }

internal static slice<byte> /*b*/ deferredParameter(Record r, ж<Record> Ꮡp) { slice<byte> b = default; GoFrame ᒐ = default; try {
    r = r.ΔClone();
    ref var p = ref Ꮡp.DerefOrNull();

    b = new slice<byte>(0, 40);
    var bʗ1 = b;
    defer([GoFunc("deferredParameter.func1")] () => {
        fmt.Println("parameter", seen(bʗ1[..40]), seen(bʗ1[10..40]));
    }, ref ᒐ);
    var rʗ1 = r;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), rʗ1.Time, b, (@string)"2006", ref ᒐ);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), Ꮡp.Value.Time, b[10..10], (@string)"2006", ref ᒐ);
    (r.Time, p.Time) = (next, next);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return b; }

internal static slice<byte> /*b*/ deferredReceiver(this Record r) { slice<byte> b = default; GoFrame ᒐ = default; try {
    r = r.ΔClone();

    b = new slice<byte>(0, 40);
    var bʗ1 = b;
    defer([GoFunc("Record.deferredReceiver.func1")] () => {
        fmt.Println("receiver", seen(bʗ1[..40]));
    }, ref ᒐ);
    var rʗ1 = r;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), rʗ1.Time, b, (@string)"2006", ref ᒐ);
    r.Time = next;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return b; }

internal static slice<byte> /*b*/ deferredElement() { slice<byte> b = default; GoFrame ᒐ = default; try {
    b = new slice<byte>(0, 40);
    var bʗ1 = b;
    defer([GoFunc("deferredElement.func1")] () => {
        fmt.Println("element", seen(bʗ1[..40]), seen(bʗ1[10..40]), seen(bʗ1[20..40]));
    }, ref ᒐ);
    var s = slice<Record>([new(Time: @base)]);
    var m = new map<@string, Entry>{["a"] = new(Record: s[0].ΔClone())};
    ref var t = ref heap<time.Time>(@base, out var Ꮡt);
    ref var x = ref heap<stampPtr>(new stampPtr(Time: Ꮡt), out var Ꮡx);
    var sʗ1 = s;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), sʗ1[0].Time, b, (@string)"2006", ref ᒐ);
    var mʗ1 = m;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), mʗ1["a"].Record.Time, b[10..10], (@string)"2006", ref ᒐ);
    var xʗ1 = x;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), xʗ1.Time.Value, b[20..20], (@string)"2006", ref ᒐ);
    (s[0].Time, t) = (next, next);
    m["a"] = new Entry();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return b; }

internal static partial void spawned() {
    var b = new slice<byte>(40);
    ref var r = ref heap<Record>(new Record(Time: @base), out var Ꮡr);
    var rʗ1 = r;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), rʗ1.Time, b[..0], (@string)"2006");
    r.Time = next;
    time.Sleep(20 * time.Millisecond);
    fmt.Println("spawned", r.Time.Year());
}

internal static partial void methodValue() {
    var r = new Record(Time: @base);
    var recvʗ1 = r.ΔClone();
    
    var rʗ1 = r;
    var year = () => recvʗ1.Time.Year();
    r.Time = next;
    fmt.Println("method value", year(), r.Time.Year());
}

internal static void control() { GoFrame ᒐ = default; try {
    ref var h = ref heap<holder>(new holder(sums: new sums(array<nint>([1, 2]))), out var Ꮡh);
    var hʗ1 = h;
    defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), hʗ1.ΔClone(), (@string)"control", ref ᒐ);
    h.n[0] = 9;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferredCalls() {
    deferredValue();
    ref var r = ref heap<Record>(new Record(Time: @base), out var Ꮡr);
    deferredParameter(r, Ꮡr);
    new Record(Time: @base).deferredReceiver();
    deferredElement();
    spawned();
    methodValue();
    control();
}

} // end main_package
