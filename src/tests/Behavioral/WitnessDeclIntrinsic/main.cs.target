namespace go;

using fmt = fmt_package;
using api = WitnessDeclIntrinsic.api_package;
using lib = WitnessDeclIntrinsic.lib_package;
using WitnessDeclIntrinsic;

partial class main_package {

internal static void main() {
    var c = lib.NewClient<ж<api.Pod>, lib.namedΔshapeDyn<ж<api.Pod>>>();
    var p = Ꮡ(new api.Pod(Name: "p"));
    c.Add(p);
    c.Add(Ꮡ(new api.Pod(Name: "q")));
    any x = c.OrTypedNil();
    var (_, same) = x._<ж<lib.Client<ж<api.Pod>, lib.namedΔshapeDyn<ж<api.Pod>>>>>(ᐧ);
    var (_, other) = x._<ж<lib.Client<ж<api.Node>, lib.namedΔshapeDyn<ж<api.Node>>>>>(ᐧ);
    fmt.Println(c.Names(), c.Has(p), c.Has(Ꮡ(new api.Pod(Name: "p"))), same, other);

    var l = lib.New<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>>(Ꮡ(new api.Node(ID: "n")), Ꮡ(new api.Node(ID: "m")));
    fmt.Println(l.First());
}

} // end main_package
