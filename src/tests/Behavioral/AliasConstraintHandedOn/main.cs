global using speaker = go.AliasConstraintHandedOn.lib_package.Messagerᴛ1;
global using wide = go.main_package.wideᴛ1;

namespace go;

using fmt = fmt_package;
using lib = AliasConstraintHandedOn.lib_package;
using AliasConstraintHandedOn;

partial class main_package {

partial struct user {
    internal nint id;
}

internal static nint ID(this ref user u) { return u.id; }
internal static @string Message(this ref user u) { return fmt.Sprint("u", u.id); }

partial struct val /*num:nint*/;

internal static @string String(this ref user u) { return "S"u8 + u.Message(); }
internal static @string String(this val v) { return "S"u8 + v.Message(); }
internal static nint ID(this val v) { return (nint)v; }
internal static @string Message(this val v) { return fmt.Sprint("v", (nint)v); }

partial interface person :
    speaker
{
    nint ID();
}
partial interface wideᴛ1 /*dyn*/ :
    person,
    fmt.Stringer
{
}

internal static @string /*r*/ say<S, SΔspeaker>(slice<S> xs)
    where SΔspeaker : struct, speakerΔshape<S>
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += SΔspeaker.Message(x) + " "u8;
    }
    return r;
}
internal static @string /*r*/ each<P, PΔperson>(slice<P> ps)
    where PΔperson : struct, personΔshape<P>
{
    @string r = default;

    foreach (var (_, p) in range(ps)) {
        r += PΔperson.Message(p) + "/"u8;
    }
    return r;
}
internal static partial @string people<P, PΔperson>(slice<P> ps)
    where PΔperson : struct, personΔshape<P>
{ return fmt.Sprint(PΔperson.ID(ps[0]), " ", say<P, speakerΔshapeViaperson<P, PΔperson>>(ps)); }
internal static partial @string under<W, WΔwide>(slice<W> ws)
    where WΔwide : struct, wideΔshape<W>
{ return fmt.Sprint(WΔwide.String(ws[0]), " ", each<W, WΔwide>(ws)); }

internal static partial @string watch<P, PΔperson>(slice<P> ps, Action f)
    where PΔperson : struct, personΔshape<P>
{
    f();
    return PΔperson.Message(ps[0]);
}

internal static void main() {
    var (us, vs) = (slice<ж<user>>([Ꮡ(new user(1)), Ꮡ(new user(2))]), slice<val>([3, 4]));
    fmt.Println(people<ж<user>, userжpersonΔshape>(us), people<val, personΔshapeOf<val>>(vs), people<person, personΔshapeOf<person>>(slice<person>([new userжperson(us[1]), vs[1]])));
    fmt.Println(under<ж<user>, userжwideΔshape>(us), under<val, wideΔshapeOf<val>>(vs));
    fmt.Println(lib.List<ж<user>, lib.EntityΔshapeDyn<ж<user>>>(us), lib.List<val, lib.EntityΔshapeDyn<val>>(vs), lib.List<lib.Entity, lib.EntityΔshapeOf<lib.Entity>>(slice<lib.Entity>([vs[0], new userжEntity(us[0])])));
    fmt.Println(lib.Two<ж<user>, lib.EntityΔshapeDyn<ж<user>>>(us), lib.Two<val, lib.EntityΔshapeDyn<val>>(vs));
    fmt.Println(lib.Aliased<ж<user>, lib.WideΔshapeDyn<ж<user>>>(us), lib.Aliased<val, lib.WideΔshapeDyn<val>>(vs));
    fmt.Println(lib.Join<ж<user>, lib.MessagerΔshapeDyn<ж<user>>>(us), lib.Names<ж<user>, lib.NamedΔshapeDyn<ж<user>>>(us));
    var usʗ1 = us;

    var usʗ2 = us;
    fmt.Println(lib.Watch<ж<user>, lib.EntityΔshapeDyn<ж<user>>>(us, [GoFunc("main.func1")] () => {
        usʗ1[0] = Ꮡ(new user(7));
    }), watch<ж<user>, userжpersonΔshape>(us, [GoFunc("main.func2")] () => {
        usʗ2[0] = Ꮡ(new user(8));
    }));
}

} // end main_package
