global using Empty = object;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δio = io_package;
using fs = go.io.fs_package;
using big = math.big_package;
using netip = net.netip_package;
using os = os_package;
using strconv = strconv_package;
using strings = strings_package;
using syscall = syscall_package;
using time = time_package;
using go.io;
using math;
using net;

partial class main_package {

partial struct Name /*@string*/;
partial struct Kind /*num:nuint*/;
partial struct Flags /*[]@string*/;
partial struct Table /*map[@string, nint]*/;
public delegate @string Hook();

partial struct Point {
    public nint X, Y;
}

public static @string String(this Point p) { return fmt.Sprint(p.X, "-", p.Y); }

partial struct Node {
    internal @string name;
}

public static @string String(this ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (Ꮡn == nil) {
        return "no node";
    }
    return n.name;
}
public static @string Error(this ж<Node> Ꮡn) { return "node "u8 + Ꮡn.String(); }

public static @string String(this Name n) { return "name "u8 + ((@string)n); }
public static @string String(this Hook h) { return "a hook"; }

internal static partial @string find(any v) {
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case nint x: {
        return "int "u8 + strconv.Itoa(x);
    }
    case @string x: {
        return "string "u8 + x;
    }
    case Name x: {
        return "Name "u8 + ((@string)x);
    }
    case Kind x: {
        return "Kind "u8 + strconv.Itoa((nint)x);
    }
    case bool _:
    case float64 _: {
        var x = v;
        return fmt.Sprint("bool or float64 ", x);
    }
    case Flags x: {
        return fmt.Sprint("Flags ", len(x));
    }
    case slice<@string> x: {
        return fmt.Sprint("[]string ", len(x));
    }
    case Table x: {
        return fmt.Sprint("Table ", len(x));
    }
    case array<nint> x when x.Length == 2: {
        x = x.Clone();
        return fmt.Sprint("[2]int ", x[1]);
    }
    case {} Δx when Δx._ᶠ<Hook>(out var x): {
        return fmt.Sprint("Hook, nil: ", x == nil);
    }
    case {} Δx when Δx._ᶠ<Func<@string>>(out var x): {
        return fmt.Sprint("func() string, nil: ", x == nil);
    }
    case Point x: {
        return "Point "u8 + x.String();
    }
    case ж<Point> x: {
        return fmt.Sprint("*Point, nil: ", x == nil);
    }
    case ж<Node> x: {
        return "*Node "u8 + x.String();
    }
    case ж<ж<Node>> x: {
        return "**Node "u8 + (x.ValueSlot).String();
    }
    case ж<fs.PathError> x: {
        return "*fs.PathError "u8 + x.Op;
    }
    case ж<strconv.NumError> x: {
        return fmt.Sprint("*strconv.NumError, nil: ", x == nil);
    }
    case syscall.Errno x: {
        return fmt.Sprint("syscall.Errno ", (uintptr)x);
    }
    case time.Duration x: {
        return "time.Duration "u8 + x.String();
    }
    case time.Time x: {
        return fmt.Sprint("time.Time ", x.IsZero());
    }
    case netip.Addr x: {
        return "netip.Addr "u8 + x.String();
    }
    case ж<big.Int> x: {
        return "*big.Int "u8 + x.String();
    }
    case ж<strings.Reader> x: {
        return fmt.Sprint("*strings.Reader ", x.Len());
    }
    case channel<nint> x when x.HasDirection(GoChanDir.Both): {
        return fmt.Sprint("chan int ", cap(x));
    }
    case {} Δx when Δx._<fmt.Stringer>(out var x): {
        return "a Stringer: "u8 + x.String();
    }
    case {} Δx when Δx._<error>(out var x): {
        return "an error: "u8 + x.Error();
    }}
    return "none";
}

internal static partial @string through(fmt.Stringer s) { return find(s); }
internal static partial @string failed(error e) { return find(e); }
internal static @string both(error e) {
    any v = e;
    Empty m = v;
    var (s, ok) = m._<fmt.Stringer>(ᐧ); if (ok) {
        return find(s);
    }
    return "no Stringer, "u8 + find(m);
}

internal partial interface able_type /*dyn*/ {
    bool Timeout();
}

internal static @string /*r*/ able(any v) {
    @string r = default;

    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<Δio.Seeker>(out var _): {
        r = "Seeker";
        break;
    }
    case {} ᴛ0 when ᴛ0._<Δio.Reader>(out var _): {
        r = "Reader";
        break;
    }
    case {} ᴛ0 when ᴛ0._<able_type>(out var _): {
        r = "Timeout";
        break;
    }
    case {} ᴛ0 when ᴛ0._<error>(out var _): {
        r = "error";
        break;
    }
    case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _): {
        r = "Stringer";
        break;
    }
    default: {
        r = "none";
        break;
    }}

    var (_, ok) = v._<comparable1>(ᐧ); if (ok) {
        r += ", comparable1"u8;
    }
    return r;
}

partial interface comparable1 {
    bool IsValid();
}

internal static @string kind<T>(any v) {
    switch (v.type()) {
    case {} ᴛ0 when ᴛ0._<T>(out var _, []): {
        return "T";
    }
    case {} ᴛ0 when ᴛ0._<ж<T>>(out var _, []): {
        return "*T";
    }
    case {} ᴛ0 when ᴛ0._<slice<T>>(out var _, []): {
        return "[]T";
    }
    case {} ᴛ0 when ᴛ0._<error>(out var _): {
        return "error";
    }}

    return "none";
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static void main() {
    ref var node = ref heap<ж<Node>>(out var Ꮡnode);
    node = Ꮡ(new Node("a"));
    ref var point = ref heap<Point>(out var Ꮡpoint);
    point = new Point(1, 2);
    ж<Node> noNode = default;
    ж<Point> noPoint = default;
    ж<strconv.NumError> noNumber = default;
    Hook noHook = default;
    Func<@string> noFunc = default;
    var (_, openErr) = os.Open("no/such/file");
    var (_, numErr) = strconv.Atoi("x");

    var evalᴛ1 = array<nint>([1, 2]);
    var evalᴛ2 = new time.Time();
    var evalᴛ3 = netip.MustParseAddr("::2");
    var evalᴛ4 = big.NewInt(12);
    var evalᴛ5 = strings.NewReader("abc");
    var evalᴛ6 = new channel<nint>(3);
    var evalᴛ7 = errors.New("plain");
    foreach (var (_, v) in range(new any[]{default, (nint)7, textˢ, (Name)(@string)"n", (Kind)3, true, 2.5D, new Flags(new @string[]{"a"}.slice()), slice<@string>(["a", "b"]), new Table(new map<@string, nint>{["a"] = 1}), evalᴛ1,
        new Hook([GoFunc("main.func1")] () => ""), (noHook).OrTypedNilFunc(), [GoFunc("main.func2")] @string () => "", (noFunc).OrTypedNilFunc(), point, Ꮡpoint, noPoint.OrTypedNil(), node.OrTypedNil(), noNode.OrTypedNil(), Ꮡnode,
        (syscall.Errno)2, (time.Duration)(90000000000L), evalᴛ2, evalᴛ3, evalᴛ4.OrTypedNil(), evalᴛ5.OrTypedNil(),
        evalᴛ6, (int32)4, evalᴛ7, numErr, noNumber.OrTypedNil(), new EmptyStruct(), os.Stdin.Name}.slice())) {
        fmt.Println(find(v), "|", able(v));
    }
    fmt.Println(through(point), "|", through(new PointжStringer(Ꮡpoint)), "|", through(new NodeжStringer(node)), "|", through(new NodeжStringer(noNode)), "|", through((Name)(@string)"s"), "|", through(new HookᴠStringer(noHook)));
    fmt.Println(through(new time_DurationᴠStringer(time.Minute)), "|", through(new netip_AddrᴠStringer(netip.MustParseAddr("::1"))), "|", through(new big_IntжStringer(big.NewInt(5))), "|", through(new fs_FileModeᴠStringer(((fs.FileMode)420))));
    fmt.Println(failed(new Nodeжerror(node)), "|", failed(new Nodeжerror(noNode)), "|", failed(new strconv.NumErrorжerror(noNumber)), "|", failed((syscall.Errno)5), "|", failed(default), "|", failed(Δio.EOF));
    fmt.Println(both(new Nodeжerror(node)), "|", both(new Nodeжerror(noNode)), "|", both(numErr), "|", both((syscall.Errno)1));

    ref var perr = ref heap<ж<fs.PathError>>(out var Ꮡperr);
    fmt.Println(errors.As(openErr, Ꮡperr), failed(openErr), "|", able(openErr));
    fmt.Println(kind<nint>((nint)1), kind<nint>(slice<nint>([1])), kind<Node>(node.OrTypedNil()), kind<Node>(noNode.OrTypedNil()), kind<Point>(point), kind<Name>((Name)(@string)"a"), kind<Name>((@string)"a"),
        kind<time.Duration>(time.Second), kind<fs.PathError>(openErr), kind<@string>(openErr));
}

} // end main_package
