namespace go;

using fmt = fmt_package;
using kinds = ForeignAdapterNameCollision.kinds_package;
using meta = ForeignAdapterNameCollision.meta_package;
using objs = ForeignAdapterNameCollision.objs_package;
using ForeignAdapterNameCollision;

partial class main_package {

internal static partial @string describe(kinds.Object k, meta.Object m) {
    return k.Kind() + "/"u8 + m.Name();
}

internal static partial void main() {
    var item = objs.New("Pod", "web");

    kinds.Object k = new objs.Itemжkinds_Object(item);
    meta.Object m = new objs.Itemжmeta_Object(item);
    fmt.Println(describe(k, m));
    fmt.Println(describe(new objs.Itemжkinds_Object(item), new objs.Itemжmeta_Object(item)));

    fmt.Println(describe(objs.AsKinds(item), objs.AsMeta(item)));

    kinds.Object s = new objs.SoloжObject(objs.NewSolo("Node"));
    fmt.Println(s.Kind(), objs.SoloAsKinds(objs.NewSolo("Service")).Kind());
}

} // end main_package
