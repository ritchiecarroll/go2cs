namespace go;

using fmt = fmt_package;
using lib = PromotedThroughExportedForeignEmbed.lib_package;
using PromotedThroughExportedForeignEmbed;

partial class main_package {

partial struct week {
    /*embed*/ public PromotedThroughExportedForeignEmbed.lib_package.DayBuilder DayBuilder;
}

partial interface counter {
    nint Len();
}

internal static partial void chains() {
    var days = lib.NewDayBuilder();
    days.Append(1).Append(2);
    var last = days.Append(3);
    counter c = new lib_DayBuilderᴠcounter(days);
    fmt.Println(days.Len(), last.Len(), c.Len(), new week(days).Append(4).Len());

    lib.Value v = new(nil);
    var w = v.With(3);
    v.Set(v.With(4).Unit());
    fmt.Println(v.Unit(), w.Unit().Text(), ((Func<lib.Value, nint, lib.inner>)(global::go.PromotedThroughExportedForeignEmbed.libᴛValueᴛpkg.With))(v, 5).Unit().Text(), v.Unit() == w.With(4).Unit());

    fmt.Println(new lib.List().With(1).With(2));

    var words = lib.NewWords();
    words.Push((@string)"a").Push((@string)"b");
    var (top, all) = words.Top();
    fmt.Println(top, all.Items);
    ref var numbers = ref heap(new lib.Pile<nint>(), out var Ꮡnumbers);
    Ꮡnumbers.Push(7).Push(8);
    var (number, rest) = numbers.Top();
    fmt.Println(number, rest.Items);
}

} // end main_package
