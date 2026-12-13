namespace go;

using fmt = fmt_package;
using cache = WitnessForeignPointerHome.cache_package;
using meta = WitnessForeignPointerHome.meta_package;
using deep = WitnessForeignPointerHome.nest.WitnessForeignPointerHome.deep_package;
using WitnessForeignPointerHome;
using WitnessForeignPointerHome.nest.WitnessForeignPointerHome;

partial class main_package {

internal static void main() {
    fmt.Println(cache.Run([Ꮡ(new meta.ObjectMeta(Name: "a")), Ꮡ(new meta.ObjectMeta(Name: "b", Namespace: "skip")), Ꮡ(new meta.ObjectMeta(Name: "c", Namespace: "ns"))]));
    fmt.Println(cache.RunNamed());
    fmt.Println(cache.RunMove());
    fmt.Println(deep.Run());
}

} // end main_package
