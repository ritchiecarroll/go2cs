namespace go;

using fmt = fmt_package;
using lib = WitnessTypeOwnConstraint.lib_package;
using models = WitnessTypeOwnConstraint.models_package;
using System.Runtime.CompilerServices;
using WitnessTypeOwnConstraint;

partial class main_package {

partial interface creator<T> {
    bool Create(lib.Event<T> _);
    bool Update(lib.Event<T> _);
}

internal static partial void promotedLower() {
    var named = new lib.Named<lib.HasID, lib.HasIDΔshapeOf<lib.HasID>>();
    var e = new lib.Event<lib.HasID>(Obj: new models_TagᴠHasID(new models.Tag(Name: "v1")));
    fmt.Println(named.Create(e), named.Update(e));
    named.CreateFunc = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("promotedLower.func1")] (lib.Event<lib.HasID> eΔ1) => eΔ1.Obj.ID() == "none"u8;
    
    var namedʗ1 = named;
    var create = [GoWrapper("Funcs[...].Create-fm", "WitnessTypeOwnConstraint/lib", TypeArguments = "WitnessTypeOwnConstraint/lib.HasID")] (lib.Event<lib.HasID> p1) => namedʗ1.Create(p1);
    fmt.Println(create(e), ((creator<lib.HasID>)new lib_Namedᴠcreator(named)).Create(e));

    ref var numbers = ref heap<lib.Any<nint>>(new lib.Any<nint>(), out var Ꮡnumbers);
    Ꮡnumbers.of(lib.Any<nint>.ᏑFuncs).Record(1, 2).Record(3);
    var (last, ok) = numbers.Last(-1);
    fmt.Println(last, ok, numbers.Update(new lib.Event<nint>()), numbers.Funcs.Update(new lib.Event<nint>()));

    ref var lists = ref heap<lib.Lists<@string>>(new lib.Lists<@string>(), out var Ꮡlists);
    Ꮡlists.of(lib.Lists<@string>.ᏑFuncs).Record(slice<@string>(["a"]), slice<@string>(["b", "c"]));
    var (ᴛ1, ᴛ2) = lists.Last((slice<@string>)(default));
    fmt.Println(ᴛ1, ᴛ2);

    ref var n = ref heap<nint>(7, out var Ꮡn);
    var held = new lib.Held<@string, nint>(Any: Ꮡ(new lib.Any<map<@string, ж<nint>>>()));
    held.Any.of(lib.Any<map<@string, ж<nint>>>.ᏑFuncs).Record(new map<@string, ж<nint>>{["n"] = Ꮡn});
    (var m, ok) = held.Last((map<@string, ж<nint>>)(default));
    var evalᴛ1 = held.Create(new lib.Event<map<@string, ж<nint>>>());
    fmt.Println(m["n"].Value, ok, evalᴛ1);

    creator<map<@string, ж<nint>>> c = new lib_Heldᴠcreator(held);
    fmt.Println(c.Create(new lib.Event<map<@string, ж<nint>>>()), c.Update(new lib.Event<map<@string, ж<nint>>>()));

    fmt.Println(new lib.Concealed<nint>(It: 1).Count());
}

} // end main_package
