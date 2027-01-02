namespace go;

using fmt = fmt_package;
using http = net.http_package;
using os = os_package;
using time = time_package;
using System.Runtime.CompilerServices;
using io;
using net;
using Δfs = io.fs_package;
using Δio = io_package;
using Δurl = net.url_package;

partial class main_package {

partial struct url /*@string*/;

partial interface io {
    error Close();
}

partial struct user {
    /*embed*/ internal io io;
    internal time.Time at;
}

partial struct sync /*num:nint*/;

internal static (any, url) addr(ref http.Request r) { return (r.URL.Path, (url)r.URL.Host); }

internal static map<@string, Δfs.FileMode> walk() {
    var m = new map<@string, Δfs.FileMode>{};
    m["d"] = os.ModeDir;
    return m;
}

internal static partial slice<Δfs.FileMode> /*out*/ modes(Func<Δfs.FileInfo, Δfs.FileMode> f, params variadic<Δfs.FileInfo> fiʗp) {
    slice<Δfs.FileMode> @out = default;
    var fi = fiʗp.sslice();

    foreach (var (_, x) in range(fi)) {
        @out = append(@out, f(x));
    }
    return @out;
}

internal static sync add(this sync s, sync n) { return s + n; }

internal static partial void others() {
    var (r, _) = http.NewRequest("GET", "http://h/p", default);
    var (ᴛ1, ᴛ2) = addr(ref (r).DerefOrNull());
    fmt.Println(ᴛ1, ᴛ2);
    var (fi, _) = os.Stat(".");
    fmt.Println(walk(), modes([MethodImpl(MethodImplOptions.NoInlining), GoFunc("others.func1")] (Δfs.FileInfo fiΔ1) => fiΔ1.Mode().Type(), fi, fi), ((sync)1).add(2));
    io c = io_ReadCloserᴠio.ᐧFrom(r.Body);
    var u = new user(io: c);
    fmt.Println(u.io == nil, u.at.IsZero(), r.URL.OrTypedNil());
    var b = r.Body;
    fmt.Printf("%T %T\n"u8, b, fi.Mode());
    var x = r.URL;
    x.Path = "/q";
    Action<ж<http.Request>> hook = [GoFunc("others.func2")] (ж<http.Request> rΔ1) => {
        fmt.Println(rΔ1.URL.String());
    };
    hook(r);
}

} // end main_package
