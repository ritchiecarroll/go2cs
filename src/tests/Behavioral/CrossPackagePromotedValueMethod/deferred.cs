namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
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

partial struct Keyed<K> {
    internal array<K> id = new(2);
    /*embed*/ public time_package.Time Time;
}

partial struct slot {
    internal array<nint> id = new(2);
    /*embed*/ public reflect_package.Value Value;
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

internal static slice<byte> /*b*/ deferredGeneric<K>(K k) { slice<byte> b = default; GoFrame ᒐ = default; try {
    k = k.ΔCopy();

    b = new slice<byte>(0, 40);
    var bʗ1 = b;
    defer([GoFunc("deferredGeneric[...].func1")] () => {
        fmt.Println("generic", seen(bʗ1[..40]), seen(bʗ1[10..40]));
    }, ref ᒐ);
    ref var x = ref heap<Keyed<K>>(new Keyed<K>(id: array<K>([k.ΔCopy(), k.ΔCopy()]), Time: @base), out var Ꮡx);
    var p = Ꮡx;
    var xʗ1 = x;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), xʗ1.Time, b, (@string)"2006", ref ᒐ);
    var pʗ1 = p;
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), pʗ1.Value.Time, b[10..10], (@string)"2006", ref ᒐ);
    x.Time = next;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return b; }

internal static void noResult() {
    ref var first = ref heap<nint>(out var Ꮡfirst);
    first = 1;
    ref var second = ref heap<nint>(out var Ꮡsecond);
    second = 2;
    ref var third = ref heap<nint>(out var Ꮡthird);
    third = 3;
    func([GoFunc("noResult.func1")] () => { GoFrame ᒐ = default; try {
        ref var s = ref heap<slot>(new slot(Value: reflect.ValueOf(Ꮡfirst).Elem()), out var Ꮡs);
        var p = Ꮡs;
        var sʗ1 = s;
        defer((ᴛ0, ᴛ1) => ᴛ0.SetInt(ᴛ1), sʗ1.Value, (int64)10, ref ᒐ);
        s.Value = reflect.ValueOf(Ꮡsecond).Elem();
        var pʗ1 = p;
        defer((ᴛ0, ᴛ1) => ᴛ0.SetInt(ᴛ1), pʗ1.Value.Value, (int64)20, ref ᒐ);
        s.Value = reflect.ValueOf(Ꮡthird).Elem();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println("no result", first, second, third);
}

internal static partial void spawned() {
    ref var r = ref heap<Record>(new Record(Time: @base), out var Ꮡr);
    var p = Ꮡr;
    ref var k = ref heap<Keyed<@string>>(new Keyed<@string>(Time: @base), out var Ꮡk);
    ref var years = ref heap(new array<nint>(3), out var Ꮡyears);
    array<reflect.Value> saved = new(3, () => new(nil));

    foreach (var i in range(len(years))) {
        saved[i] = reflect.ValueOf(Ꮡyears.at<nint>(i)).Elem();
    }

    var rʗ1 = r;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), rʗ1.Time, (slice<byte>)(default), (@string)"2006");
    var pʗ1 = p;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), pʗ1.Value.Time, (slice<byte>)(default), (@string)"2006");
    var kʗ1 = k;
    goǃ((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.AppendFormat(ᴛ1, ᴛ2), kʗ1.Time, (slice<byte>)(default), (@string)"2006");

    ref var s = ref heap<slot>(new slot(Value: saved[0]), out var Ꮡs);
    var sʗ1 = s;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.SetInt(ᴛ1), sʗ1.Value, (int64)2026);
    s.Value = saved[1];
    var q = Ꮡs;
    var qʗ1 = q;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.SetInt(ᴛ1), qʗ1.Value.Value, (int64)2027);
    s.Value = saved[2];

    (r.Time, k.Time) = (next, next);
    time.Sleep(50 * time.Millisecond);
    var evalᴛ1 = r.Time.Year();
    var evalᴛ2 = k.Time.Year();
    fmt.Println("spawned", years.Clone(), evalᴛ1, evalᴛ2);
}

internal static partial void methodValue() {
    var r = new Record(Time: @base);
    var recvʗ1 = r.ΔClone();
    
    var rʗ1 = r;
    var year = [GoWrapper("Time.Year-fm", "time")] () => recvʗ1.Time.Year();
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
    deferredGeneric<nint>(1);
    deferredGeneric((@string)"k");
    noResult();
    spawned();
    methodValue();
    control();
}

} // end main_package
