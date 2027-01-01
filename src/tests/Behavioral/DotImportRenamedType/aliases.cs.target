namespace go;

using fmt = fmt_package;
using static DotImportRenamedType.renamedlib_package;
using DotImportRenamedType;

partial class main_package {

internal static partial @string kind(any x) {
    switch (x.type()) {
    case {} Δv when Δv._<fmt.Stringer>(out var v): {
        return "speaker "u8 + v.String();
    }
    case renamedlibꓸNames v: {
        return fmt.Sprint("names ", len(v));
    }
    case {} Δv when Δv._ᶠ<renamedlibꓸTransform>(out var v): {
        return fmt.Sprint("transform ", v(4));
    }
    case renamedlibꓸPlainRef v: {
        return "ref "u8 + v.Note;
    }
    case renamedlibꓸPlainAlias v: {
        return "plain "u8 + v.Note;
    }
    case renamedlibꓸMarkerAlias v: {
        return "marker "u8 + v.Marker();
    }}

    return "other";
}

internal static partial void aliases() {
    ref var p = ref heap<renamedlibꓸPlainAlias>(new renamedlibꓸPlainAlias(Note: "kappa"), out var Ꮡp);
    var m = new renamedlibꓸMarkerAlias(Name: "lambda", Size: 15);
    var n = slice<@string>(["mu", "nu"]);

    foreach (var (_, x) in range(new any[]{Voice("xi"), n, (renamedlibꓸTransform)([GoFunc("aliases.func1")] (nint i) => i * i), Ꮡp, p, m, (nint)17}.slice())) {
        fmt.Println("alias:", kind(x));
    }

    var (s, ok) = Voice("omicron")._<fmt.Stringer>(ᐧ); if (ok) {
        fmt.Println("alias-assert-ok:", s);
    }

    var (_, notSpeaker) = ((any)(nint)19)._<fmt.Stringer>(ᐧ);
    fmt.Println("alias-assert-miss:", notSpeaker);
    var evalᴛ1 = ((any)p)._<renamedlibꓸPlainAlias>();
    var evalᴛ2 = ((any)n)._<renamedlibꓸNames>();
    var evalᴛ3 = Voice("pi");
    var evalᴛ4 = evalᴛ3._<fmt.Stringer>();
    var evalᴛ5 = evalᴛ4.String();
    fmt.Println("alias-assert-one:", evalᴛ1.Note, evalᴛ2[1], evalᴛ5);
}

} // end main_package
