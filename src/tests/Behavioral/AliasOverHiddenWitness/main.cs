global using Tag = go.AliasOverHiddenWitness.lib_package.FlagBase<go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<go.AliasOverHiddenWitness.lib_package.SliceBase<go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig, go.AliasOverHiddenWitness.lib_package.stringValue, go.AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<go.AliasOverHiddenWitness.lib_package.stringValue, go.@string, go.AliasOverHiddenWitness.lib_package.StringConfig>>, go.slice<go.@string>, go.AliasOverHiddenWitness.lib_package.StringConfig>>;

namespace go;

using fmt = fmt_package;
using lib = AliasOverHiddenWitness.lib_package;
using AliasOverHiddenWitness;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct command {
    internal slice<lib.Flag> flags;
    internal ж<libꓸIntFlag> level;
    internal libꓸStringFlag name;
}

internal static partial void set(lib.Flag f, params ꓸꓸꓸstring valuesʗp) {
    var values = valuesʗp.sslice();

    foreach (var (_, v) in range(values)) {
        var err = f.Set(v); if (err != nil) {
            fmt.Println("error:", err);
        }
    }
    fmt.Println(f.Names(), f.Show());
}

internal static nint twice(ж<libꓸIntFlag> Ꮡf) {
    ref var f = ref Ꮡf.DerefOrNull();

    return f.Get() * 2;
}

internal static @string kind(lib.Flag f) {
    switch (f.type()) {
    case ж<libꓸStringFlag> fΔ1: {
        return "string "u8 + fΔ1.Get();
    }
    case ж<libꓸIntFlag> fΔ1: {
        return fmt.Sprint("int ", fΔ1.Get() + 1);
    }
    case ж<Tag> fΔ1: {
        return fmt.Sprint("slice ", len(fΔ1.Get()));
    }}
    return "other";
}

internal static partial void main() {
    ref var c = ref heap<command>(new command(
        flags: [new lib_FlagBaseжFlag<@string, AliasOverHiddenWitness.lib_package.StringConfig, AliasOverHiddenWitness.lib_package.stringValue, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<AliasOverHiddenWitness.lib_package.stringValue, @string, AliasOverHiddenWitness.lib_package.StringConfig>>(Ꮡ(new lib.FlagBase<@string, lib.StringConfig, lib.stringValue, lib.ValueCreatorΔshapeOf<lib.stringValue, @string, lib.StringConfig>>(Name: "name", Value: "you", Config: new lib.StringConfig(TrimSpace: true)))), new lib_FlagBaseжFlag<nint, AliasOverHiddenWitness.lib_package.IntegerConfig, AliasOverHiddenWitness.lib_package.intValue<nint>, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<AliasOverHiddenWitness.lib_package.intValue<nint>, nint, AliasOverHiddenWitness.lib_package.IntegerConfig>>(Ꮡ(new lib.FlagBase<nint, lib.IntegerConfig, lib.intValue<nint>, lib.ValueCreatorΔshapeDyn<lib.intValue<nint>, nint, lib.IntegerConfig>>(Name: "times", Value: 1))), new lib_FlagBaseжFlag<int8, AliasOverHiddenWitness.lib_package.IntegerConfig, AliasOverHiddenWitness.lib_package.intValue<int8>, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<AliasOverHiddenWitness.lib_package.intValue<int8>, int8, AliasOverHiddenWitness.lib_package.IntegerConfig>>(Ꮡ(new lib.FlagBase<int8, lib.IntegerConfig, lib.intValue<int8>, lib.ValueCreatorΔshapeDyn<lib.intValue<int8>, int8, lib.IntegerConfig>>(Name: "small", Config: new lib.IntegerConfig(Base: 16)))), new lib_FlagBaseжFlag<slice<@string>, AliasOverHiddenWitness.lib_package.StringConfig, libꓸStringSlice, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<libꓸStringSlice, slice<@string>, AliasOverHiddenWitness.lib_package.StringConfig>>(Ꮡ(new lib.FlagBase<slice<@string>, lib.StringConfig, libꓸStringSlice, lib.ValueCreatorΔshapeDyn<libꓸStringSlice, slice<@string>, lib.StringConfig>>(Name: "tag", Value: ["none"])))
        ],
        level: Ꮡ(new lib.FlagBase<nint, lib.IntegerConfig, lib.intValue<nint>, lib.ValueCreatorΔshapeDyn<lib.intValue<nint>, nint, lib.IntegerConfig>>(Name: "level", Value: 4))
    ), out var Ꮡc);
    foreach (var (_, f) in range(c.flags)) {
        fmt.Println(f.Show(), "/", kind(f));
    }
    set(c.flags[0], "  Go ");
    set(c.flags[1], "12", "x");
    set(c.flags[2], "7f", "80");
    set(c.flags[3], "a", "b");
    foreach (var (_, f) in range(c.flags)) {
        fmt.Println(kind(f));
    }

    c.name.Name = "field";
    var before = c.name;
    set(new lib_FlagBaseжFlag<@string, AliasOverHiddenWitness.lib_package.StringConfig, AliasOverHiddenWitness.lib_package.stringValue, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeOf<AliasOverHiddenWitness.lib_package.stringValue, @string, AliasOverHiddenWitness.lib_package.StringConfig>>(Ꮡc.Ꮡname), "x");
    fmt.Println(before.Show(), c.name.Show());

    set(new lib_FlagBaseжFlag<nint, AliasOverHiddenWitness.lib_package.IntegerConfig, AliasOverHiddenWitness.lib_package.intValue<nint>, AliasOverHiddenWitness.lib_package.ValueCreatorΔshapeDyn<AliasOverHiddenWitness.lib_package.intValue<nint>, nint, AliasOverHiddenWitness.lib_package.IntegerConfig>>(c.level), "21");
    fmt.Println(twice(c.level));

    var byName = new map<@string, ж<libꓸStringFlag>>{["a"] = Ꮡ(new libꓸStringFlag(Name: "a", Value: "1"))};
    fmt.Println(byName["a"].Show(), byName["a"].Get() == "1"u8);

    pairs();
}

} // end main_package
