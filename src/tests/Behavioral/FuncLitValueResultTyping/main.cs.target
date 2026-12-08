namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

public delegate (T, error) Op<T>();

public static (T, error) Retry<T>(Op<T> o) {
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

internal static void use(Func<(slice<byte>, error)> f) {
    var (b, err) = f();
    fmt.Println("use:", (@string)b, err);
}

internal static void takeInt(Func<(nint, error)> f) {
    var (n, err) = f();
    fmt.Println("takeInt:", n, err);
}

internal static void takeNamed(Func<(Kind, error)> k, Func<(Flag, error)> f, Func<(Label, error)> l) {
    var (kv, _) = k();
    var (fv, _) = f();
    var (lv, err) = l();
    fmt.Println("takeNamed:", kv, fv, lv, err);
}

internal static void takeChan(Func<(/*<-*/channel<nint>, error)> f) {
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
    var (ᴛ1, ᴛ2) = Retry((f is {} fnᴛ1 ? new Op<nint>(fnᴛ1) : null));
    fmt.Println(ᴛ1, ᴛ2);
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
    var ch = [GoFunc("chanDirectionControl.func1")] () => {
        var c = new channel<nint>(1);
        c.ᐸꟷ(4);
        return (c.AsRecvOnly(), errE);
    };
    takeChan(ch);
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
    invokedControl(1);
    invokedControl(0);
    exactArmControl(3);
    exactArmControl(0);
    assignedControl();
    use(returnedControl());
}

} // end main_package
