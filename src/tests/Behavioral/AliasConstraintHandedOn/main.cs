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

internal static @string /*r*/ say<S>(slice<S> xs)
    where S : speaker
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += x.Message() + " "u8;
    }
    return r;
}
internal static @string /*r*/ each<P>(slice<P> ps)
    where P : person
{
    @string r = default;

    foreach (var (_, p) in range(ps)) {
        r += p.Message() + "/"u8;
    }
    return r;
}
internal static partial @string people<P>(slice<P> ps)
    where P : person
{ return fmt.Sprint(ps[0].ID(), " ", say(ps)); }
internal static partial @string under<W>(slice<W> ws)
    where W : wide
{ return fmt.Sprint(ws[0].String(), " ", each(ws)); }

internal static partial @string watch<P, PΔperson>(slice<P> ps, Action f)
    where PΔperson : struct, personΔshape<P>
{
    f();
    return PΔperson.Message(ps[0]);
}

internal static void main() {
    var (us, vs) = (slice<ж<user>>([Ꮡ(new user(1)), Ꮡ(new user(2))]), slice<val>([3, 4]));
    fmt.Println(people(builtin.widen<ж<user>, person>(us, elemᴛ0 => new userжperson(elemᴛ0))), people(vs), people(slice<person>([new userжperson(us[1]), vs[1]])));
    fmt.Println(under(builtin.widen<ж<user>, wideᴛ1>(us, elemᴛ0 => new userжwideᴛ1(elemᴛ0))), under(vs));
    fmt.Println(lib.List(builtin.widen<ж<user>, lib.Entity>(us, elemᴛ0 => new userжEntity(elemᴛ0))), lib.List(vs), lib.List(slice<lib.Entity>([vs[0], new userжEntity(us[0])])));
    fmt.Println(lib.Two(builtin.widen<ж<user>, lib.Entity>(us, elemᴛ0 => new userжEntity(elemᴛ0))), lib.Two(vs));
    fmt.Println(lib.Aliased(builtin.widen<ж<user>, libꓸWide>(us, elemᴛ0 => new userжWideᴛ1(elemᴛ0))), lib.Aliased(vs));
    fmt.Println(lib.Join(builtin.widen<ж<user>, libꓸMessager>(us, elemᴛ0 => new userжMessagerᴛ1(elemᴛ0))), lib.Names(builtin.widen<ж<user>, lib.Named>(us, elemᴛ0 => new userжNamed(elemᴛ0))));
    var usʗ1 = us;

    var usʗ2 = us;
    fmt.Println(lib.Watch<ж<user>, lib.EntityΔshapeDyn<ж<user>>>(us, [GoFunc("main.func1")] () => {
        usʗ1[0] = Ꮡ(new user(7));
    }), watch<ж<user>, userжpersonΔshape>(us, [GoFunc("main.func2")] () => {
        usʗ2[0] = Ꮡ(new user(8));
    }));
}

} // end main_package
