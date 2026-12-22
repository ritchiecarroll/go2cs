namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Pool {
    internal @string name;
}

public static @string Drain() { return "Drain()"; }
public static @string Notify() { return "Notify()"; }
public static @string Merge() { return "Merge()"; }
public static @string Last() { return "Last()"; }

internal static @string Drain⁔(/*this*/ ref Pool p, /*<-*/channel<EmptyStruct> done, nint deadline) {
    nint n = 0;

    foreach (var _ᴛ1 in done) {
        n++;
    }

    return fmt.Sprintf("%s drained %d by %d"u8, p.name, n, deadline);
}

internal static void Notify⁔(/*this*/ ref Pool p, channel/*<-*/<@string> c, nint timeout) {
    c.ᐸꟷ(fmt.Sprintf("%s notified within %d"u8, p.name, timeout));
}

internal static nint Merge⁔(/*this*/ Pool p, map<@string, channel/*<-*/<nint>> m, nint n) {
    foreach (var (_, c) in m) {
        c.ᐸꟷ(n);
    }

    return len(m) * n;
}

internal static @string Last⁔(/*this*/ Pool p, nint n, channel/*<-*/<nint> c) {
    c.ᐸꟷ(n * 2);
    return fmt.Sprintf("%s sent %d"u8, p.name, n * 2);
}

internal static void main() {
    var p = Ꮡ(new Pool(name: "pool"));

    var done = new channel<EmptyStruct>(3);
    done.ᐸꟷ(new EmptyStruct());
    done.ᐸꟷ(new EmptyStruct());
    close(done);
    fmt.Println(p.Drain(done.AsRecvOnly(), 7));

    var notes = new channel<@string>(1);
    p.Notify(notes.AsSendOnly(), 30);
    fmt.Println(ᐸꟷ(notes));

    var (a, b) = (new channel<nint>(1), new channel<nint>(1));
    fmt.Println(p.Merge(new map<@string, channel/*<-*/<nint>>{["a"] = a.AsSendOnly(), ["b"] = b.AsSendOnly()}, 5), ᐸꟷ(a), ᐸꟷ(b));

    var last = new channel<nint>(1);
    fmt.Println(p.Last(4, last.AsSendOnly()), ᐸꟷ(last));

    fmt.Println(Drain(), Notify(), Merge(), Last());
}

} // end main_package
