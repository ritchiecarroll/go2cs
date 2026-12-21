namespace go;

using fmt = fmt_package;
using api = WitnessKeptBody.api_package;
using lib = WitnessKeptBody.lib_package;
using WitnessKeptBody;

partial class main_package {

internal static partial void main() {
    var (p, q) = (Ꮡ(new api.Pod(Name: "p")), Ꮡ(new api.Pod(Name: "q")));
    var c = lib.NewClient<ж<api.Pod>, ж<api.PodList>, lib.namedΔshapeDyn<ж<api.Pod>>, lib.apiꓸObjectΔshapeDyn<ж<api.PodList>>>(Ꮡ(new api.PodList()), p, q);
    var objs = c.Objects();
    var (_, isPod) = objs[0]._<ж<api.Pod>>(ᐧ);
    fmt.Println(c.ListName(), len(objs), objs[1].GetName(), isPod, AreEqual(c.First(), ((api.Object)new api.PodжObject(p))));
    fmt.Println(c.Views(), lib.NewClient<ж<api.Pod>, ж<api.PodList>, lib.namedΔshapeDyn<ж<api.Pod>>, lib.apiꓸObjectΔshapeDyn<ж<api.PodList>>>(Ꮡ(new api.PodList()), (ж<api.Pod>)nil).First() != nil);
    fmt.Println(lib.PodNames([p, q]), lib.ObjectNames(objs));
}

} // end main_package
