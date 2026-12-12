namespace go;

using fmt = fmt_package;
using api = WitnessCrossFamily.api_package;
using check = WitnessCrossFamily.check_package;
using lib = WitnessCrossFamily.lib_package;
using wrap = WitnessCrossFamily.wrap_package;
using WitnessCrossFamily;

partial class main_package {

internal static void main() {
    lib.Client<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>, check.apiꓸNodeжapiꓸObjectΔshape> c = default;
    c.Put(Ꮡ(new api.Node(Name: "a")));
    check.Store<ж<api.Node>, check.apiꓸNodeжapiꓸObjectΔshape> s = c.Store();
    fmt.Println(s.Names(), check.Default().Names());

    lib.Client<api.Object, lib.apiꓸObjectΔshapeOf<api.Object>, check.apiꓸObjectΔshapeOf<api.Object>> c2 = default;
    c2.Put(new api.Item(ID: "i"));
    check.Store<api.Object, check.apiꓸObjectΔshapeOf<api.Object>> s2 = c2.Store();
    fmt.Println(s2.Names());

    var (_, ok) = c.Boxed()._<check.Store<ж<api.Node>, check.apiꓸNodeжapiꓸObjectΔshape>>(ᐧ);
    var (_, ok2) = c2.Boxed()._<check.Store<api.Object, check.apiꓸObjectΔshapeOf<api.Object>>>(ᐧ);
    fmt.Println(ok, ok2);

    var (m, ok3) = lib.Make<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>, check.apiꓸNodeжapiꓸObjectΔshape>(Ꮡ(new api.Node(Name: "m")))._<check.Store<ж<api.Node>, check.apiꓸNodeжapiꓸObjectΔshape>>(ᐧ);
    fmt.Println(m.Names(), ok3);

    wrap.Holder<ж<api.Node>, wrap.apiꓸObjectΔshapeDyn<ж<api.Node>>, check.apiꓸNodeжapiꓸObjectΔshape, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>> h = default;
    h.Put(Ꮡ(new api.Node(Name: "h")));
    lib.Client<ж<api.Node>, lib.apiꓸObjectΔshapeDyn<ж<api.Node>>, check.apiꓸNodeжapiꓸObjectΔshape> c3 = h.Client();
    check.Store<ж<api.Node>, check.apiꓸNodeжapiꓸObjectΔshape> s3 = c3.Store();
    fmt.Println(s3.Names());
}

} // end main_package
