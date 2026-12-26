namespace go.ForeignUnexportedPromotion;

using errors = errors_package;
using fmt = fmt_package;
using ꓸꓸꓸCallOption = variadic<lib_package.CallOption>;
using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

public partial struct callInfo {
    internal slice<@string> log;
}

partial interface CallOption {
    error before(ж<callInfo> _);
    void after(ж<callInfo> c, @string tag);
}

partial struct EmptyCallOption {
}

internal static error before⁔(/*this*/ EmptyCallOption _Δp0, ж<callInfo> _Δp1) { return default; }
internal static void after⁔(/*this*/ EmptyCallOption _Δp0, ж<callInfo> _Δp1, @string _Δp2) { }

partial struct Quiet {
}

internal static error before⁔(/*this*/ ref Quiet _, ж<callInfo> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.log = append(c.log, (@string)"quiet");
    return default;
}

internal static void after⁔(/*this*/ ref Quiet _, ж<callInfo> Ꮡc, @string tag) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.log = append(c.log, "still quiet"u8 + tag);
}

partial struct NamedOption {
    public @string Name;
}

internal static error before⁔(/*this*/ NamedOption o, ж<callInfo> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (o.Name == ""u8) {
        return errors.New("lib: unnamed option");
    }

    c.log = append(c.log, "before "u8 + o.Name);
    return default;
}

internal static void after⁔(/*this*/ NamedOption o, ж<callInfo> Ꮡc, @string tag) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.log = append(c.log, "after "u8 + o.Name + tag);
}

partial struct CountingOption {
    public nint Calls;
}

internal static error before⁔(/*this*/ ref CountingOption o, ж<callInfo> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    o.Calls++;
    var evalᴛ1 = fmt.Sprint("call ", o.Calls);
    c.log = append(c.log, evalᴛ1);
    return default;
}

internal static void after⁔(/*this*/ ref CountingOption o, ж<callInfo> c, @string tag) { o.Calls += 10; }

public static (slice<@string>, error) Invoke(params ꓸꓸꓸCallOption optionsʗp) {
    var options = optionsʗp.sslice();

    var c = Ꮡ(new callInfo());

    foreach (var (_, option) in range(options)) {
        var err = option.before(c); if (err != nil) {
            return (c.log, err);
        }
    }

    foreach (var (_, option) in range(options)) {
        option.after(c, "!");
    }

    return (c.log, default);
}

partial interface Preparer {
    error before(ж<callInfo> info);
}

public static partial (slice<@string>, error) Prepare(Preparer p) {
    var c = Ꮡ(new callInfo());
    var err = p.before(c);

    return (c.log, err);
}

public static (slice<@string>, error) InvokeAs<T>(T option)
    where T : CallOption
{
    option = option.ΔCopy();

    return Invoke(option.ΔCopy());
}

partial interface Shape {
    @string Name();
    nint sides();
    (@string left, @string right) split(nint at);
    @string join(@string separator, params ꓸꓸꓸstring partsʗp);
    @string @string();
}

partial struct Square {
    public @string Label;
}

internal static @string Name⁔(/*this*/ Square s) { return s.Label; }
internal static nint sides⁔(/*this*/ Square s) { return 4; }

internal static (@string left, @string right) split⁔(/*this*/ Square s, nint at) { return (s.Label.slice(0, at), s.Label.slice(at)); }

internal static @string join⁔(/*this*/ Square s, @string separator, params ꓸꓸꓸstring partsʗp) {
    var parts = partsʗp.sslice();

    @string text = s.Label;

    foreach (var (_, part) in range(parts)) {
        text += separator + part;
    }

    return text;
}

internal static @string string⁔(/*this*/ Square s) { return "square "u8 + s.Label; }

public static partial @string Describe(Shape shape) {
    var (left, right) = shape.split(1);

    return fmt.Sprint(shape.Name(), " ", shape.sides(), " ", left, "|", right, " ", shape.join("-", "x", "y"), " ", shape.join("+"), " ", shape.@string());
}

partial struct Sides {
    public nint Count;
}

internal static nint sides⁔(/*this*/ Sides s) { return s.Count; }

partial struct Labels {
    public @string Label;
}

internal static @string label⁔(/*this*/ ref Labels l) {
    l.Label += "'"u8;
    return l.Label;
}

partial interface Sided {
    nint sides();
    @string label();
}

public static partial @string Side(Sided s) { return fmt.Sprint(s.sides(), s.label()); }

partial struct Box<T> {
    public T Value;
}

internal static any get⁔<T>(/*this*/ Box<T> b) { return (b.Value.ΔCopy()).OrTypedNilOf(); }

internal static bool set⁔<T>(/*this*/ ref Box<T> b, any v) {
    var (value, ok) = v._<T>(ᐧ);
    global::go.golib.GoValueAssign.CopyInto(ref b.Value, value);
    return ok;
}

partial interface Getter {
    any get();
}

partial interface Cell :
    Getter
{
    bool set(any v);
}

public static partial any Get(Getter g) { return g.get(); }

public static partial @string Store(Cell c, any v) { return fmt.Sprint(c.set(v), " ", c.get()); }

} // end lib_package
