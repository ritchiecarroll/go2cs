namespace go.PointerUnderConstraintsOfOneName;

using api = go.PointerUnderConstraintsOfOneName.api_package;
using meta = go.PointerUnderConstraintsOfOneName.meta_package;
using go.PointerUnderConstraintsOfOneName;

partial class gen_package {

partial struct Pod {
    internal @string s;
}

public static ж<Pod> NewPod(@string s) { return Ꮡ(new Pod(s)); }
internal static @string Name⁔(/*this*/ ref Pod p) { return "pod "u8 + p.s; }
internal static @string Kind⁔(/*this*/ ref Pod p) { return "pod kind "u8 + p.s; }

public static partial @string Both<T, U>(T t, U u)
    where T : api.Object
    where U : meta.Object
{
    u = u.ΔCopy();

    return t.Name() + "/"u8 + u.Kind();
}

public static @string Here(ж<Pod> p) { return api.Own<PodжapiꓸObjectᴾ>(p) + meta.Own<PodжmetaꓸObjectᴾ>(p) + Both<PodжapiꓸObjectᴾ, PodжmetaꓸObjectᴾ>(p, p); }

} // end gen_package
