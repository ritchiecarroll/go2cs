namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate void releaser(error _);

internal delegate (@string path, bool ok) lookup(@string _);

internal static releaser makeReleaser(@string tag, ж<slice<@string>> log) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("makeReleaser.func1")] (error err) => {
        if (err != nil) {
            var evalᴛ1 = err.Error();
            log.ValueSlot = append(log.ValueSlot, tag + ":"u8 + evalᴛ1);
        } else {
            log.ValueSlot = append(log.ValueSlot, tag + ":ok"u8);
        }
    };
}

internal static partial void consume(Action<error> r, error err) {
    r(err);
}

partial struct holder {
    internal releaser release;
    internal @string name;
}

internal static (nint, releaser, error) grab(@string tag, ж<slice<@string>> log) {
    return (len(tag), makeReleaser(tag, log), default);
}

internal static partial void main() {
    ref var log = ref heap<slice<@string>>(out var Ꮡlog);

    var (n, rel, err) = grab("a", Ꮡlog);
    consume((rel is {} fnᴛ1 ? new Action<error>(fnᴛ1) : null), default);
    fmt.Println("n:", n, "err:", err == nil);

    var h = new holder(release: makeReleaser("field", Ꮡlog), name: "h");
    h.release(fmt.Errorf("boom"u8));
    consume((h.release is {} fnᴛ2 ? new Action<error>(fnᴛ2) : null), default);

    releaser r = makeReleaser("direct", Ꮡlog);
    r(default);
    consume((r is {} fnᴛ3 ? new Action<error>(fnᴛ3) : null), fmt.Errorf("late"u8));

    lookup find = default;
    find = [GoFunc("main.func1")] (@string s) => (s + "!", len(s) > 0);
    var (p, okp) = find("q");
    fmt.Println("lookup:", p, okp);

    foreach (var (_, line) in range(log)) {
        fmt.Println(line);
    }
}

} // end main_package
