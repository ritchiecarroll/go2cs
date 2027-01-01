namespace go;

using fmt = fmt_package;
using Δruntime = runtime_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial void whereAt(@string tag) {
    var (pc, @file, line, _) = Δruntime.Caller(1);
    fmt.Println(tag, Δruntime.FuncForPC(pc).Name(), @file.slice(strings.LastIndexByte(@file, (byte)'/') + 1), line);
}

internal static partial void twice(Func<nint, bool> yield) {
    foreach (var i in range(2)) {
        if (!yield(i)) {
            return;
        }
    }
}

internal static partial void plainLoop() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(twice, loopᴛ1)) {
        defer(ᴛ1 => fmt.Println("end", ᴛ1), i, ref ᒐ);
        whereAt("plain");
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void namedLoops() { GoFrame ᒐ = default; try {
    whereAt("before");
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(twice, loopᴛ1)) {
        defer(ᴛ1 => fmt.Println("end", ᴛ1), i, ref ᒐ);
        whereAt("in the grammar");
        whereAt("further");
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    whereAt("behind the loop");
    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(twice, loopᴛ2)) {
        defer(() => fmt.Println("back"), ref ᒐ);
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("namedLoops.func1")] () => { GoFrame ᒐ = default; try {
            // range over func on a coroutine: defer in body
            var loopᴛ3 = new golib.RangeFuncLoop();
            try { foreach (var _ᴛ2 in range<nint>(twice, loopᴛ3)) {
                defer(() => whereAt("deferred"), ref ᒐ);
                whereAt("nested");
            } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void loopInThisFile() { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<nint>(twice, loopᴛ1)) {
        defer([GoFunc("loopInThisFile.func1")] () => {
        }, ref ᒐ);
        whereAt("after");
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void loops() {
    plainLoop();
    namedLoops();
    loopInThisFile();
}

} // end main_package
