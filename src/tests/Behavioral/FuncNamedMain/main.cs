namespace go;

using fmt = fmt_package;
using os = os_package;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct app {
    internal @string name;
}

internal static nint ΔMain⁔(/*this*/ ref app a, nint code) {
    fmt.Println("app", a.name);
    return code + depth;
}

internal static nint depth;

internal static Funcꓸꓸꓸ<@string, nint> code = ΔMain;

public static nint ΔMain(params ꓸꓸꓸstring argsʗp) {
    var args = argsʗp.slice();

    depth++;
    fmt.Println("Main", depth, args);
    if (depth < 3) {
        return ΔMain(append(args, (@string)"again").ꓸꓸꓸ);
    }
    return depth;
}

internal static partial nint /*total*/ each(nint n, Funcꓸꓸꓸ<@string, nint> f) {
    nint total = default;

    foreach (var _ᴛ1 in range(n)) {
        total += f("each");
    }
    return total;
}

internal static partial @string shadow() {
    [GoFunc("shadow.func1")] @string Main(@string s) => "local "u8 + s;
    return Main("x");
}

internal static partial void main() { GoFrame ᒐ = default; try {
    defer(() => ΔMain("not reached: os.Exit runs no defers"), ref ᒐ);
    fmt.Println(ΔMain());
    Funcꓸꓸꓸ<@string, nint> f = ΔMain;
    fmt.Println(f("value"), code("var"), each(2, ΔMain));
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(() => ΔMain("deferred"), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var done = new channel<nint>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("main.func2")] () => {
        doneʗ1.ᐸꟷ(ΔMain("goroutine"));
    });
    fmt.Println(ᐸꟷ(done), shadow());
    var a = Ꮡ(new app("a"));
    
    var aʗ1 = a;
    var run = [GoWrapper("(*app).Main-fm")] (nint p1) => aʗ1.ΔMain(p1);
    fmt.Println(a.ΔMain(1), run(2), ((Func<ж<app>, nint, nint>)(mainᴛapp.ΔMain))(a, 3));
    os.Exit(ΔMain("exit"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
