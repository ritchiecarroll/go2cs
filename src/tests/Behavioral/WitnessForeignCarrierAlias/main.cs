global using PodHandlerFuncs = go.WitnessForeignCarrierAlias.cache_package.TypedResourceEventHandlerFuncs<go.ж<go.main_package.pod>, go.WitnessForeignCarrierAlias.cache_package.ObjectΔshapeDyn<go.ж<go.main_package.pod>>>;
global using PodBoxes = go.WitnessForeignCarrierAlias.lib_package.Pair<nint, go.WitnessForeignCarrierAlias.lib_package.Box<go.ж<go.main_package.pod>>>;

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using cache = WitnessForeignCarrierAlias.cache_package;
using lib = WitnessForeignCarrierAlias.lib_package;
using WitnessForeignCarrierAlias;

partial class main_package {

public partial struct pod {
    internal @string name;
}

public static @string GetName(this ref pod p) { return p.name; }

internal static void main() {
    var inf = Ꮡ(new cache.TypedInformer<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>());

    inf.AddTypedEventHandler(new cache_TypedResourceEventHandlerFuncsᴠTypedResourceEventHandler(new cache.TypedResourceEventHandlerFuncs<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(
        AddFunc: [GoFunc("main.func1")] (ж<pod> obj) => {
            fmt.Println("value add", obj.GetName());
        },
        DeleteFunc: [GoFunc("main.func2")] (ж<pod> obj) => {
            fmt.Println("value delete", obj.GetName());
        }
    )));
    inf.AddTypedEventHandler(new cache_TypedResourceEventHandlerFuncsжTypedResourceEventHandler(Ꮡ(new cache.TypedResourceEventHandlerFuncs<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(
        AddFunc: [GoFunc("main.func3")] (ж<pod> obj) => {
            fmt.Println("pointer add", obj.GetName());
        }
    ))));

    inf.Add(Ꮡ(new pod(name: "a")));
    fmt.Println("keys", strings.Join(inf.Delete(Ꮡ(new pod(name: "b"))), ","));

    var boxes = new PodBoxes(Key: 1, Value: new lib.Box<ж<pod>>(Value: Ꮡ(new pod(name: "c"))));
    fmt.Println("boxes", boxes.Key, boxes.Value.Value.GetName());
}

} // end main_package
