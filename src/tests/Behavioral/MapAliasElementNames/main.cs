global using signals = go.map<go.@string, go.os_package.Signal>;
global using keyed = go.map<go.os_package.Signal, go.main_package.Local>;
global using anon = go.map<go.@string, go.main_package.anonᴛ1>;
global using pointers = go.map<go.@string, go.ж<go.sync.atomic_package.Pointer<go.main_package.Local>>>;
global using nested = go.slice<go.map<go.@string, go.os_package.Signal>>;
global using deep = go.map<go.@string, go.map<go.@string, go.main_package.deepᴛ1>>;
global using locals = go.map<go.@string, go.main_package.Local>;

namespace go;

using fmt = fmt_package;
using os = os_package;
using sort = sort_package;
using atomic = sync.atomic_package;
using syscall = syscall_package;
using sync;

partial class main_package {

partial struct Local /*num:nint*/;

partial struct anonᴛ1 /*dyn*/ {
    internal nint n;
}

partial struct deepᴛ1 /*dyn*/ {
    internal @string label;
}

internal static void main() {
    signals s = new signals{["int"] = new syscall_SignalᴠSignal(syscall.SIGINT)};
    fmt.Println("signals:", len(s), s["int"]);

    keyed k = new keyed{};
    k[new syscall_SignalᴠSignal(syscall.SIGTERM)] = 7;
    fmt.Println("keyed:", k[new syscall_SignalᴠSignal(syscall.SIGTERM)]);

    anon a = new anon{["x"] = new(n: 3)};
    fmt.Println("anon:", a["x"].n);

    ref var l = ref heap<Local>((Local)42, out var Ꮡl);
    pointers p = new pointers{["p"] = Ꮡ(new atomic.Pointer<Local>())};
    p["p"].Store(Ꮡl);
    fmt.Println("pointers:", p["p"].Load().Value);

    nested ns = slice<map<@string, os.Signal>>([new map<@string, os.Signal>{["hup"] = new syscall_SignalᴠSignal(syscall.SIGHUP)}]);
    fmt.Println("nested:", len(ns), ns[0]["hup"]);

    deep d = new deep{["outer"] = new map<@string, deepᴛ1>{["inner"] = new(label: "ok")}};
    fmt.Println("deep:", d["outer"]["inner"].label);

    locals m = new locals{["b"] = 2, ["a"] = 1};
    var keys = new slice<@string>(0, len(m));
    foreach (var (key, _) in m) {
        keys = append(keys, key);
    }
    sort.Strings(keys);
    foreach (var (_, key) in range(keys)) {
        fmt.Println("locals:", key, m[key]);
    }
}

} // end main_package
