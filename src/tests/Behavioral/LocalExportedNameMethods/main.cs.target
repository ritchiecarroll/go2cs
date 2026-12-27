namespace go;

using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using sort = sort_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;
using encoding;
using Δio = io_package;

partial class main_package {

partial struct Meta {
    public @string Kind;
}

public static @string Describe(this Meta m) { return "kind "u8 + m.Kind; }
public static void SetKind(this ref Meta m, @string k) { m.Kind = k; }
internal static nint @private(this Meta m) { return len(m.Kind); }

partial struct Event {
    /*embed*/ public Meta Meta;
    public nint ID;
    public time.Duration When;
}

internal partial struct MarshalJSON_Alias /*Event*/;

// Go method set entry for 'Alias.Describe()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Describe(this MarshalJSON_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Alias, Event>(ref recvᴛ).Meta.Describe();

// Go method set entry for 'Alias.SetKind()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void SetKind(this ref MarshalJSON_Alias recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Alias, Event>(ref recvᴛ).Meta.SetKind(k);

// Go method set entry for 'Alias.private()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint @private(this MarshalJSON_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Alias, Event>(ref recvᴛ).Meta.@private();

internal partial struct MarshalJSON_v /*dyn*/ {
    /*embed*/ public MarshalJSON_Alias Alias;
    public @string When;
}

public static (slice<byte>, error) MarshalJSON(this Event e) {
    return json.Marshal(new MarshalJSON_v((MarshalJSON_Alias)e, e.When.String()));
}

internal partial struct UnmarshalJSON_Alias /*Event*/;

// Go method set entry for 'Alias.Describe()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Describe(this UnmarshalJSON_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<UnmarshalJSON_Alias, Event>(ref recvᴛ).Meta.Describe();

// Go method set entry for 'Alias.SetKind()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void SetKind(this ref UnmarshalJSON_Alias recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<UnmarshalJSON_Alias, Event>(ref recvᴛ).Meta.SetKind(k);

// Go method set entry for 'Alias.private()', which Event promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint @private(this UnmarshalJSON_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<UnmarshalJSON_Alias, Event>(ref recvᴛ).Meta.@private();

internal partial struct UnmarshalJSON_aux /*dyn*/ {
    /*embed*/ public ж<UnmarshalJSON_Alias> Alias;
    public @string When;
}

public static error UnmarshalJSON(this ж<Event> Ꮡe, slice<byte> data) {
    ref var e = ref Ꮡe.DerefOrNull();

    ref var aux = ref heap<UnmarshalJSON_aux>(new UnmarshalJSON_aux(Alias: Ꮡe.Reinterpret<Event, UnmarshalJSON_Alias>()), out var Ꮡaux);
    var errΔ1 = json.Unmarshal(data, Ꮡaux); if (errΔ1 != nil) {
        return errΔ1;
    }
    var (d, err) = time.ParseDuration(aux.When);
    e.When = d;
    return err;
}

partial struct Stamp {
    /*embed*/ public time_package.Time Time;
    public @string Zone;
}

internal partial struct Text_Plain /*Stamp*/;

// Go method set entry for 'Plain.Add()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time Add(this Text_Plain recvᴛ, time.Duration d) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Add(d);

// Go method set entry for 'Plain.AddDate()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time AddDate(this Text_Plain recvᴛ, nint years, nint months, nint days) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.AddDate(years, months, days);

// Go method set entry for 'Plain.After()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool After(this Text_Plain recvᴛ, time.Time u) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.After(u);

// Go method set entry for 'Plain.AppendBinary()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) AppendBinary(this Text_Plain recvᴛ, slice<byte> b) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.AppendBinary(b);

// Go method set entry for 'Plain.AppendFormat()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static slice<byte> AppendFormat(this Text_Plain recvᴛ, slice<byte> b, @string layout) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.AppendFormat(b, layout);

// Go method set entry for 'Plain.AppendText()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) AppendText(this Text_Plain recvᴛ, slice<byte> b) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.AppendText(b);

// Go method set entry for 'Plain.Before()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool Before(this Text_Plain recvᴛ, time.Time u) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Before(u);

// Go method set entry for 'Plain.Clock()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, nint, nint) Clock(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Clock();

// Go method set entry for 'Plain.Compare()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Compare(this Text_Plain recvᴛ, time.Time u) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Compare(u);

// Go method set entry for 'Plain.Date()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, time.Month, nint) Date(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Date();

// Go method set entry for 'Plain.Day()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Day(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Day();

// Go method set entry for 'Plain.Equal()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool Equal(this Text_Plain recvᴛ, time.Time u) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Equal(u);

// Go method set entry for 'Plain.Format()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Format(this Text_Plain recvᴛ, @string layout) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Format(layout);

// Go method set entry for 'Plain.GoString()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string GoString(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.GoString();

// Go method set entry for 'Plain.GobDecode()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static error GobDecode(this ref Text_Plain recvᴛ, slice<byte> data) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.GobDecode(data);

// Go method set entry for 'Plain.GobEncode()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) GobEncode(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.GobEncode();

// Go method set entry for 'Plain.Hour()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Hour(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Hour();

// Go method set entry for 'Plain.ISOWeek()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, nint) ISOWeek(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.ISOWeek();

// Go method set entry for 'Plain.In()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time In(this Text_Plain recvᴛ, ж<time.Location> loc) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.In(loc);

// Go method set entry for 'Plain.IsDST()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool IsDST(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.IsDST();

// Go method set entry for 'Plain.IsZero()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool IsZero(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.IsZero();

// Go method set entry for 'Plain.Local()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time Local(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Local();

// Go method set entry for 'Plain.Location()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static ж<time.Location> Location(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Location();

// Go method set entry for 'Plain.MarshalBinary()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) MarshalBinary(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.MarshalBinary();

// Go method set entry for 'Plain.MarshalJSON()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) MarshalJSON(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.MarshalJSON();

// Go method set entry for 'Plain.MarshalText()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (slice<byte>, error) MarshalText(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.MarshalText();

// Go method set entry for 'Plain.Minute()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Minute(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Minute();

// Go method set entry for 'Plain.Month()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Month Month(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Month();

// Go method set entry for 'Plain.Nanosecond()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Nanosecond(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Nanosecond();

// Go method set entry for 'Plain.Round()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time Round(this Text_Plain recvᴛ, time.Duration d) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Round(d);

// Go method set entry for 'Plain.Second()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Second(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Second();

// Go method set entry for 'Plain.String()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.String();

// Go method set entry for 'Plain.Sub()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Duration Sub(this Text_Plain recvᴛ, time.Time u) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Sub(u);

// Go method set entry for 'Plain.Truncate()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time Truncate(this Text_Plain recvᴛ, time.Duration d) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Truncate(d);

// Go method set entry for 'Plain.UTC()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Time UTC(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UTC();

// Go method set entry for 'Plain.Unix()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static int64 Unix(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Unix();

// Go method set entry for 'Plain.UnixMicro()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static int64 UnixMicro(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnixMicro();

// Go method set entry for 'Plain.UnixMilli()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static int64 UnixMilli(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnixMilli();

// Go method set entry for 'Plain.UnixNano()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static int64 UnixNano(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnixNano();

// Go method set entry for 'Plain.UnmarshalBinary()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static error UnmarshalBinary(this ref Text_Plain recvᴛ, slice<byte> data) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnmarshalBinary(data);

// Go method set entry for 'Plain.UnmarshalJSON()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static error UnmarshalJSON(this ref Text_Plain recvᴛ, slice<byte> data) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnmarshalJSON(data);

// Go method set entry for 'Plain.UnmarshalText()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static error UnmarshalText(this ref Text_Plain recvᴛ, slice<byte> data) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.UnmarshalText(data);

// Go method set entry for 'Plain.Weekday()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static time.Weekday Weekday(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Weekday();

// Go method set entry for 'Plain.Year()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Year(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.Year();

// Go method set entry for 'Plain.YearDay()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint YearDay(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.YearDay();

// Go method set entry for 'Plain.ZoneBounds()', which Stamp promotes from an embedded field; Plain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (time.Time, time.Time) ZoneBounds(this Text_Plain recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Text_Plain, Stamp>(ref recvᴛ).Time.ZoneBounds();

public static @string Text(this Stamp s) {
    var p = (Text_Plain)s;
    return fmt.Sprint(p.Time.Year(), " ", p.Zone, " ", p.Time.Equal(s.Time));
}

partial struct inner {
    internal nint id;
}

internal static nint ID(this inner i) { return i.id; }

partial struct @base {
    /*embed*/ internal inner inner;
    internal @string name;
}

partial struct guarded {
    /*embed*/ public sync_package.Mutex Mutex;
    internal nint n;
}

partial struct Box<T> {
    /*embed*/ public Meta Meta;
    public T V;
}

internal partial struct Lit_Alias<T> /*Box<T>*/;

// Go method set entry for 'Alias.Describe()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Describe<T>(this Lit_Alias<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Lit_Alias<T>, Box<T>>(ref recvᴛ).Meta.Describe();

// Go method set entry for 'Alias.SetKind()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void SetKind<T>(this ref Lit_Alias<T> recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<Lit_Alias<T>, Box<T>>(ref recvᴛ).Meta.SetKind(k);

// Go method set entry for 'Alias.private()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint @private<T>(this Lit_Alias<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Lit_Alias<T>, Box<T>>(ref recvᴛ).Meta.@private();

public static @string Lit<T>(this Box<T> b) {
    b = b.ΔClone();

    var a = (Lit_Alias<T>)b;
    return fmt.Sprint((a.V.ΔCopy()).OrTypedNilOf(), " ", a.Meta.Describe(), " ", a.Describe());
}

internal partial struct MarshalJSON_Aliasᴛ1<T> /*Box<T>*/;

// Go method set entry for 'Alias.Describe()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Describe<T>(this MarshalJSON_Aliasᴛ1<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Aliasᴛ1<T>, Box<T>>(ref recvᴛ).Meta.Describe();

// Go method set entry for 'Alias.SetKind()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void SetKind<T>(this ref MarshalJSON_Aliasᴛ1<T> recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Aliasᴛ1<T>, Box<T>>(ref recvᴛ).Meta.SetKind(k);

// Go method set entry for 'Alias.private()', which Box promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint @private<T>(this MarshalJSON_Aliasᴛ1<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<MarshalJSON_Aliasᴛ1<T>, Box<T>>(ref recvᴛ).Meta.@private();

public static (slice<byte>, error) MarshalJSON<T>(this ж<Box<T>> Ꮡb) {
    return json.Marshal(Ꮡb.Reinterpret<Box<T>, MarshalJSON_Aliasᴛ1<T>>().OrTypedNil());
}

partial struct failure {
    /*embed*/ internal error error;
    public nint Code;
}

partial struct set {
    /*embed*/ public sort_package.Interface Interface;
    internal nint n;
}

partial struct builder {
    /*embed*/ public ж<strings_package.Builder> Builder;
    internal nint n;
}

internal partial struct generic_Pair<K, V> /*dyn*/ {
    /*embed*/ internal inner inner;
    internal K k;
    internal V v;
}

internal partial struct generic_Alias<K, V> /*generic_Pair<K, V>*/;

// Go method set entry for 'Alias.ID()', which Pair promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint ID<K, V>(this generic_Alias<K, V> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<generic_Alias<K, V>, generic_Pair<K, V>>(ref recvᴛ).inner.ID();

internal static (@string, V) generic<K, V>(K k, V v) {
    var a = new generic_Alias<K, V>(new generic_Pair<K, V>(new inner(4), k.ΔCopy(), v.ΔCopy()));
    return (fmt.Sprint(a.ID(), (a.k.ΔCopy()).OrTypedNilOf()), ((generic_Pair<K, V>)a).v.ΔCopy());
}

internal partial struct locals_D /*Event*/;

// Go method set entry for 'D.Describe()', which Event promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Describe(this locals_D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_D, Event>(ref recvᴛ).Meta.Describe();

// Go method set entry for 'D.SetKind()', which Event promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void SetKind(this ref locals_D recvᴛ, @string k) => global::System.Runtime.CompilerServices.Unsafe.As<locals_D, Event>(ref recvᴛ).Meta.SetKind(k);

// Go method set entry for 'D.private()', which Event promotes from an embedded field; D is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint @private(this locals_D recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_D, Event>(ref recvᴛ).Meta.@private();

internal partial struct locals_E /*@base*/;

// Go method set entry for 'E.ID()', which base promotes from an embedded field; E is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint ID(this locals_E recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_E, @base>(ref recvᴛ).inner.ID();

internal partial struct locals_G /*guarded*/;

// Go method set entry for 'G.Lock()', which guarded promotes from an embedded field; G is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock(this ж<locals_G> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<locals_G, guarded>().of(guarded.ᏑMutex).Lock();

// Go method set entry for 'G.TryLock()', which guarded promotes from an embedded field; G is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock(this ж<locals_G> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<locals_G, guarded>().of(guarded.ᏑMutex).TryLock();

// Go method set entry for 'G.Unlock()', which guarded promotes from an embedded field; G is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock(this ж<locals_G> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<locals_G, guarded>().of(guarded.ᏑMutex).Unlock();

internal partial struct locals_F /*failure*/;

// Go method set entry for 'F.Error()', which failure promotes from an embedded field; F is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Error(this locals_F recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_F, failure>(ref recvᴛ).error.Error();

internal partial struct locals_S /*set*/;

// Go method set entry for 'S.Len()', which set promotes from an embedded field; S is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Len(this locals_S recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_S, set>(ref recvᴛ).Interface.Len();

// Go method set entry for 'S.Less()', which set promotes from an embedded field; S is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool Less(this locals_S recvᴛ, nint i, nint j) => global::System.Runtime.CompilerServices.Unsafe.As<locals_S, set>(ref recvᴛ).Interface.Less(i, j);

// Go method set entry for 'S.Swap()', which set promotes from an embedded field; S is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Swap(this locals_S recvᴛ, nint i, nint j) => global::System.Runtime.CompilerServices.Unsafe.As<locals_S, set>(ref recvᴛ).Interface.Swap(i, j);

internal partial struct locals_B /*builder*/;

// Go method set entry for 'B.Cap()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Cap(this locals_B recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Value.Cap();

// Go method set entry for 'B.Grow()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Grow(this locals_B recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Grow(n);

// Go method set entry for 'B.Len()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Len(this locals_B recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Value.Len();

// Go method set entry for 'B.Reset()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Reset(this locals_B recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Value.Reset();

// Go method set entry for 'B.String()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string String(this locals_B recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Value.String();

// Go method set entry for 'B.Write()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) Write(this locals_B recvᴛ, slice<byte> p) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.Write(p);

// Go method set entry for 'B.WriteByte()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static error WriteByte(this locals_B recvᴛ, byte c) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.WriteByte(c);

// Go method set entry for 'B.WriteRune()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) WriteRune(this locals_B recvᴛ, rune r) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.WriteRune(r);

// Go method set entry for 'B.WriteString()', which builder promotes from an embedded field; B is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static (nint, error) WriteString(this locals_B recvᴛ, @string s) => global::System.Runtime.CompilerServices.Unsafe.As<locals_B, builder>(ref recvᴛ).Builder.WriteString(s);

internal partial struct locals_ID /*@base*/;

// Go method set entry for 'ID.ID()', which base promotes from an embedded field; ID is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint ID(this locals_ID recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<locals_ID, @base>(ref recvᴛ).inner.ID();

internal partial interface locals_n /*dyn*/ {
    @string Describe();
}

internal static partial void locals() {
    ref var d = ref heap<locals_D>(new locals_D(new Event(new Meta("d"), 1, 0)), out var Ꮡd);
    var e = new locals_E(new @base(new inner(1), "e"));
    var evalᴛ1 = d.Describe();
    var evalᴛ2 = e.inner.ID();
    var evalᴛ3 = e.ID();
    var evalᴛ4 = ((@base)e).ID();
    fmt.Println(d.ID, evalᴛ1, e.name, evalᴛ2, evalᴛ3, evalᴛ4);
    ref var g = ref heap<locals_G>(new locals_G(new guarded(n: 1)), out var Ꮡg);
    Ꮡg.of(locals_G.ᏑMutex).Lock();
    fmt.Println(Ꮡg.of(locals_G.ᏑMutex).TryLock(), g.n);
    var f = new locals_F(new failure(errors.New("no"), 3));
    fmt.Println(f, f.error.Error(), ((failure)f).Code);
    var s = new locals_S(new set(new sort.StringSlice(new @string[]{"b", "a"}.slice()), 2));
    sort.Sort(s);
    fmt.Println(s.Interface.Len(), s.Interface);
    var b = new locals_B(new builder(Ꮡ(new strings.Builder()), 0));
    b.Builder.WriteString("text");
    fmt.Fprint(b, "!");
    fmt.Println(b.Builder.String(), new locals_ID(new @base(new inner(8), "i")).ID());
    var k = Ꮡd.SetKind;
    k("changed");
    locals_n n = d;
    fmt.Println(n.Describe(), d.@private(), ((any)d)._<locals_n>().Describe());
}


internal partial struct Literal_Alias /*@base*/;

// Go method set entry for 'Alias.ID()', which base promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint ID(this Literal_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Literal_Alias, @base>(ref recvᴛ).inner.ID();
public static @string Literal = func([GoFunc("init.func1")] @string () => {
    return fmt.Sprint(new Literal_Alias(new @base(new inner(6), "l")).ID());
})();

internal partial struct init_Alias /*@base*/;

// Go method set entry for 'Alias.ID()', which base promotes from an embedded field; Alias is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint ID(this init_Alias recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<init_Alias, @base>(ref recvᴛ).inner.ID();

internal static void init() {
    if ((new init_Alias(new @base(new inner(7), ""))).ID() != 7) {
        throw panic("init");
    }
}

internal static void exported() {
    var e = new Event(new Meta("click"), 7, 1500 * time.Millisecond);
    var (data, err) = json.Marshal(e);
    fmt.Println((@string)data, err);
    ref var back = ref heap(new Event(), out var Ꮡback);
    var evalᴛ1 = json.Unmarshal(data, Ꮡback);
    var evalᴛ2 = back.Describe();
    fmt.Println(evalᴛ1, back.ID, back.When, evalᴛ2);
    fmt.Println(new Stamp(time.Unix(0, 0).UTC(), "utc").Text());
    fmt.Println(new Box<nint>(new Meta("box"), 3).Lit(), new Box<@string>(V: "s").Lit());
    (data, err) = json.Marshal(Ꮡ(new Box<slice<nint>>(new Meta("b"), [1])));
    fmt.Println((@string)data, err);
    var (ᴛ1, ᴛ2) = generic((@string)"k", 1.5D);
    fmt.Println(ᴛ1, ᴛ2);
    locals();
    fmt.Println(Literal);
}

internal static void main() { exported(); }

} // end main_package
