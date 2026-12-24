namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

public delegate (T, error) Op<T>();

public static partial (T, error) Retry<T>(Op<T> o) {
    return o();
}

partial struct Raw /*[]byte*/;

partial struct Kind /*num:nint*/;

partial struct Flag /*bool*/;

partial struct Label /*@string*/;

internal static error fill(ref Raw r) {
    r = (Raw)slice<byte>((@string)"ok"u8);
    return default;
}

internal static partial void use(Func<(slice<byte>, error)> f) {
    var (b, err) = f();
    fmt.Println("use:", (@string)b, err);
}

internal static partial void takeInt(Func<(nint, error)> f) {
    var (n, err) = f();
    fmt.Println("takeInt:", n, err);
}

internal static partial void takeNamed(Func<(Kind, error)> k, Func<(Flag, error)> f, Func<(Label, error)> l) {
    var (kv, _) = k();
    var (fv, _) = f();
    var (lv, err) = l();
    fmt.Println("takeNamed:", kv, fv, lv, err);
}

internal static partial void takeConsts(Func<(nint, error)> i, Func<(nint, error)> n, Func<(int8, error)> q, Func<(float64, error)> x, Func<(Kind, error)> k) {
    var (iv, _) = i();
    var (nv, _) = n();
    var (qv, _) = q();
    var (xv, _) = x();
    var (kv, err) = k();
    fmt.Println("takeConsts:", iv, nv, qv, xv, kv, err);
}

internal static partial void takeNamedConsts(Func<(Label, error)> l, Func<(Flag, error)> f) {
    var (lv, _) = l();
    var (fv, err) = f();
    fmt.Println("takeNamedConsts:", lv, fv, err);
}

internal static partial void takeExprs(Func<(nint, error)> i, Func<(Kind, error)> k, Func<(float64, error)> x, Func<(Kind, error)> t) {
    var (iv, _) = i();
    var (kv, _) = k();
    var (xv, _) = x();
    var (tv, err) = t();
    fmt.Println("takeExprs:", iv, kv, xv, tv, err);
}

internal static partial void takePair(Func<(nint, nint)> f) {
    var (ᴛ1, ᴛ2) = f();
    fmt.Println(ᴛ1, ᴛ2);
}

internal static partial void takeChan(/*func()(<-,)*/ Func<(/*<-*/channel<nint>, error)> f) {
    var (c, err) = f();
    fmt.Println("takeChan:", ᐸꟷ(c), err);
}

internal static error errE = errors.New("e");

internal static void backoffShape(nint n) {
    var f = [GoFunc("backoffShape.func1")] (nint, error) () => {
        if (n > 0) {
            return (42, default);
        }
        return (1, errors.New("e"));
    };
    var (ᴛ3, ᴛ4) = Retry((f is {} fnᴛ1 ? new Op<nint>(fnᴛ1) : null));
    fmt.Println(ᴛ3, ᴛ4);
}

internal static void literalOnlyArm() {
    var g = [GoFunc("literalOnlyArm.func1")] (nint, error) () => (7, errE);
    takeInt(g);
}

internal static void sqlmockShape() {
    var scan = [GoFunc("sqlmockShape.func1")] (slice<byte>, error) () => {
        ref var raw = ref heap<Raw>(out var Ꮡraw);
        var evalᴛ1 = fill(ref (Ꮡraw).DerefOrNull());
        return (raw, evalᴛ1);
    };
    use(scan);
}

internal static void namedLiteralArms() {
    var k = [GoFunc("namedLiteralArms.func1")] (Kind, error) () => (3, errE);
    var f = [GoFunc("namedLiteralArms.func2")] (Flag, error) () => (true, errE);
    var l = [GoFunc("namedLiteralArms.func3")] (Label, error) () => ((@string)"x", errE);
    takeNamed(k, f, l);
}

internal static void chanDirectionControl() {
    var ch = [GoFunc("chanDirectionControl.func1")] [return: GoSigDims("func()(<-,)")] () => {
        var c = new channel<nint>(1);
        c.ᐸꟷ(4);
        return (c.AsRecvOnly(), errE);
    };
    takeChan(ch);
}

internal static UntypedInt untypedC => 5;

internal static UntypedFloat untypedF => 2.5;

internal static readonly @string untypedS = "s"u8;

internal const bool untypedT = true;

internal static Kind typedK => 3;

internal static void untypedConstArms() {
    var i = [GoFunc("untypedConstArms.func1")] (nint, error) () => (untypedC, errE);
    var n = [GoFunc("untypedConstArms.func2")] (nint, error) () => (-untypedC, errE);
    var q = [GoFunc("untypedConstArms.func3")] (int8, error) () => (Δmath.MaxInt8, errE);
    var x = [GoFunc("untypedConstArms.func4")] (float64, error) () => (untypedF, errE);
    var k = [GoFunc("untypedConstArms.func5")] (Kind, error) () => (untypedC, errE);
    takeConsts(i, n, q, x, k);
}

internal static void untypedNamedConstArms() {
    var l = [GoFunc("untypedNamedConstArms.func1")] (Label, error) () => (untypedS, errE);
    var f = [GoFunc("untypedNamedConstArms.func2")] (Flag, error) () => (untypedT, errE);
    takeNamedConsts(l, f);
}

internal static void literalExprArms() {
    var i = [GoFunc("literalExprArms.func1")] (nint, error) () => (1 << 3, errE);
    var k = [GoFunc("literalExprArms.func2")] (Kind, error) () => (2 * 3, errE);
    var x = [GoFunc("literalExprArms.func3")] (float64, error) () => (1.5D * 2D, errE);
    var t = [GoFunc("literalExprArms.func4")] () => (typedK * 2, errE);
    takeExprs(i, k, x, t);
}

internal static void pairShape() {
    var p = [GoFunc("pairShape.func1")] (nint, nint) () => {
        nint x = 3;
        return (x, 4);
    };
    takePair(p);
}

internal static void invokedControl(nint n) {
    [GoFunc("invokedControl.func1")] (nint, error) h() {
        if (n > 0) {
            return (42, default);
        }
        return (1, errors.New("e"));
    }
    var (v, err) = h();
    fmt.Println("invoked:", v, err);
}

internal static void exactArmControl(nint n) {
    var k = [GoFunc("exactArmControl.func1")] () => {
        if (n > 0) {
            return (n, default);
        }
        return (n - 1, errE);
    };
    takeInt(k);
}

internal static void assignedControl() {
    Func<(nint, error)> a = default;
    a = [GoFunc("assignedControl.func1")] (nint, error) () => (5, errE);
    takeInt(a);
}

internal static Func<(slice<byte>, error)> returnedControl() {
    return [GoFunc("returnedControl.func1")] () => {
        ref var raw = ref heap<Raw>(out var Ꮡraw);
        var evalᴛ1 = fill(ref (Ꮡraw).DerefOrNull());
        return (raw, evalᴛ1);
    };
}

internal static void main() {
    backoffShape(1);
    backoffShape(0);
    literalOnlyArm();
    sqlmockShape();
    namedLiteralArms();
    chanDirectionControl();
    untypedConstArms();
    untypedNamedConstArms();
    literalExprArms();
    pairShape();
    invokedControl(1);
    invokedControl(0);
    exactArmControl(3);
    exactArmControl(0);
    assignedControl();
    use(returnedControl());
}

} // end main_package
