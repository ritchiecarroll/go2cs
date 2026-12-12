// HAND-WRITTEN PROBE (DESIGN-shape-witness-scout section 11): y.go as the converter would emit it under the Dyn
// placement. Every pair (*z.Cfg, I) is placed by no assembly, so each use site names x's Dyn witness.
namespace go.WitnessCrossModule;

using fmt = go.fmt_package;
using x = x_package;
using z = z_package;

partial class y_package {

public static @string Run() {
    ref var a = ref heap<@string>(out var Ꮡa);
    a = "a"u8;
    ref var b = ref heap<@string>(out var Ꮡb);
    b = "b"u8;
    x.Store<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>> s = default;
    s.Add(Ꮡ(new z.Cfg(Name: Ꮡa)));
    s.Add(Ꮡ(new z.Cfg(Name: Ꮡb)));
    any any1 = s;
    var (_, same) = any1._<x.Store<ж<z.Cfg>, x.ObjectΔshapeDyn<ж<z.Cfg>>>>(ᐧ);
    x.Applier<ж<z.Cfg>, x.namedΔshapeDyn<ж<z.Cfg>>> ap = default;
    var c = Ꮡ(new z.Cfg(Name: Ꮡa));
    return fmt.Sprint(ap.Apply(nil), " ", ap.Apply(c), " ", ap.Same(c), " ", ap.Same(Ꮡ(new z.Cfg(Name: Ꮡa))), " ", s.Names(), " ", same, " ", x.Local());
}

} // end y_package
