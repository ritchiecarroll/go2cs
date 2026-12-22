namespace go.SystemTypeNameShadows;

using fmt = fmt_package;
using static go.SystemTypeNameShadows.names_package;
using go.SystemTypeNameShadows;
using names = go.SystemTypeNameShadows.names_package;

partial class dotted_package {

public static slice<@string> /*out*/ Each(names.Action a, params variadic<System.Action> fsʗp) { slice<@string> @out = default; GoFrame ᒐ = default; try {
    var fs = fsʗp.sslice();

    defer([GoFunc("Each.func1")] () => {
        var r = recover(); if (r != nil) {
            var evalᴛ1 = fmt.Sprint("each ", r);
            @out = append(@out, evalᴛ1);
        }
    }, ref ᒐ);
    foreach (var (_, f) in range(fs)) {
        System.Action g = f;
        var evalᴛ2 = a.Run(g);
        @out = append(@out, evalᴛ2);
    }
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return @out; }

} // end dotted_package
