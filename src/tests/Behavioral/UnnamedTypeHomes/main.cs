namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using Δio = io_package;
using reflect = reflect_package;
using atomic = sync.atomic_package;
using far = UnnamedTypeHomes.far_package;
using lib = UnnamedTypeHomes.lib_package;
using next = UnnamedTypeHomes.next_package;
using UnnamedTypeHomes;
using encoding;
using sync;

partial class main_package {

partial struct impl {
    internal nint n;
}

internal static UnnamedTypeHomes.lib_package.FaceR0 Get(this impl x) { return new UnnamedTypeHomes.lib_package.FaceR0(x.n); }

partial struct Box<T> {
    public T V;
}

partial struct named {
    public nint X;
}

internal static @string which(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_x>>(out var vΔ1): {
        vΔ1.Value.X++;
        return fmt.Sprint("pointer ", (~vΔ1).X);
    }
    case {} ΔvΔ1 when ΔvΔ1._<slice<UnnamedTypeHomes.lib_package.Values_x>>(out var vΔ1): {
        return fmt.Sprint("slice ", len(vΔ1), vΔ1[0].X);
    }
    case {} ΔvΔ1 when ΔvΔ1._<map<@string, UnnamedTypeHomes.lib_package.Values_x>>(out var vΔ1): {
        return fmt.Sprint("map ", vΔ1["a"].X);
    }
    case {} ΔvΔ1 when ΔvΔ1._<channel<UnnamedTypeHomes.lib_package.Values_x>>(out var vΔ1) && vΔ1.HasDirection(GoChanDir.Both): {
        vΔ1.ᐸꟷ(new UnnamedTypeHomes.lib_package.Values_x(9));
        return fmt.Sprint("chan ", (ᐸꟷ(vΔ1)).X);
    }
    case {} ΔvΔ1 when ΔvΔ1._<array<UnnamedTypeHomes.lib_package.Values_x>>(out var vΔ1, 2): {
        vΔ1 = vΔ1.Clone();
        return fmt.Sprint("array ", vΔ1);
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_tagged>>(out var vΔ1): {
        var (text, _) = json.Marshal(vΔ1.OrTypedNil());
        return "tagged "u8 + ((sstring)text);
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_nested>>(out var vΔ1): {
        return "nested "u8 + ((sstring)(~vΔ1).In.Y);
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_type>>(out var vΔ1): {
        return fmt.Sprint("embedded ", (~vΔ1).X, (~vΔ1).Point.Y);
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_typeᴛ1>>(out var vΔ1): {
        return fmt.Sprint("alias ", (~vΔ1).Num);
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_typeᴛ2>>(out var vΔ1): {
        return fmt.Sprint("pointer embed ", (~vΔ1).Int32 == nil);
    }
    case {} ΔvΔ1 when ΔvΔ1._<slice<UnnamedTypeHomes.lib_package.Values_closer>>(out var vΔ1): {
        return fmt.Sprint("interfaces ", len(vΔ1));
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_closer>>(out var vΔ1): {
        return fmt.Sprint("interface ", vΔ1.ValueSlot == nil);
    }
    case {} ΔvΔ1 when ΔvΔ1._ᶠ<Funcꓸꓸꓸ<UnnamedTypeHomes.lib_package.Values_x, nint>>(out var vΔ1): {
        return fmt.Sprint("func ", vΔ1(new UnnamedTypeHomes.lib_package.Values_x(), new UnnamedTypeHomes.lib_package.Values_x()));
    }
    case {} ΔvΔ1 when ΔvΔ1._<ж<UnnamedTypeHomes.lib_package.Values_typeᴛ3>>(out var vΔ1): {
        return fmt.Sprint("array field ", (~vΔ1).A[1]);
    }
    case {} ΔvΔ1 when ΔvΔ1._<UnnamedTypeHomes.lib_package.Values_typeᴛ4>(out var vΔ1): {
        return fmt.Sprint("any ", vΔ1.X);
    }
    case {} ΔvΔ1 when ΔvΔ1._<slice<UnnamedTypeHomes.lib_package.Values_typeᴛ5>>(out var vΔ1): {
        return fmt.Sprint("reader ", vΔ1[0].R == nil);
    }
    case {} ΔvΔ1 when ΔvΔ1._<slice<UnnamedTypeHomes.lib_package.Values_typeᴛ6>>(out var vΔ1): {
        return fmt.Sprint("func field ", vΔ1[0].F == nil);
    }}

    return "none";
}

internal partial struct main_Local /*dyn*/ {
    public nint X;
}

internal partial struct main_type /*dyn*/ {
    internal nint x;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public main_Local L;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public @string V;
}

internal static void main() {
    foreach (var (_, v) in range(lib.Values())) {
        fmt.Printf("%s %T\n"u8, which(v), v);
    }

    foreach (var (_, v) in range(lib.Unshared())) {
        var (_, a) = v._<ж<main_type>>(ᐧ);
        var (_, b) = v._<ж<main_typeᴛ1>>(ᐧ);
        fmt.Println(a, b, which(v));
    }

    lib.Face f = new impl(5);
    fmt.Println(f.Get().A, new Box<ж<lib.P>>(Ꮡ(new lib.P(N: 6))).V.Get(), new Box<impl>(new impl(7)).V.Get().A);
    var six = new lib.P(N: 6);
    
    var sixʗ1 = six;
    var add = [GoWrapper("P.Add-fm", "UnnamedTypeHomes/lib")] (UnnamedTypeHomes.lib_package.Add_by p1) => sixʗ1.Add(p1);
    fmt.Println(six.Add(new UnnamedTypeHomes.lib_package.Add_by(1)), add(new UnnamedTypeHomes.lib_package.Add_by(2)), ((Func<lib.P, UnnamedTypeHomes.lib_package.Add_by, nint>)(global::go.UnnamedTypeHomes.libᴛP.Add))(six, new UnnamedTypeHomes.lib_package.Add_by(3)));
    var (_, ok) = ((any)new impl())._<lib.Face>(ᐧ);
    fmt.Println(ok, reflect.TypeOf(new impl()).Implements(reflect.TypeFor<lib.Face>()));

    var rows = slice<UnnamedTypeHomes.lib_package.Values_x>([new(1), new(2), new(3)]);
    fmt.Println(lib.Rows(rows), AreEqual(reflect.TypeOf(rows), reflect.TypeOf(lib.Values()[1])));
    fmt.Println(which(next.Pointer()), next.Is(lib.Values()[0]), next.Is(Ꮡ(new UnnamedTypeHomes.lib_package.Values_x())), next.Is(Ꮡ(new named())));
    var (ᴛ1, ᴛ2) = far.Is(lib.Values()[0]);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = far.Is(far.Own());
    fmt.Println(ᴛ3, ᴛ4);
    (var own, ok) = far.Own()._<ж<UnnamedTypeHomes.next_package.Own_type>>(ᐧ);
    fmt.Println((~own).Own, ok);

    var (one, two) = (new UnnamedTypeHomes.lib_package.Values_x(1), (any)new UnnamedTypeHomes.lib_package.Values_x(1));
    ref var n = ref heap<named>((named)one, out var Ꮡn);
    one = (UnnamedTypeHomes.lib_package.Values_x)n;
    fmt.Println(AreEqual(((any)one), two), (UnnamedTypeHomes.lib_package.Values_x)(lib.Values()[0]._<ж<UnnamedTypeHomes.lib_package.Values_x>>().Value) == one, new map<any, nint>{[one] = 1}[two]);
    var p = Ꮡn.Reinterpret<named, UnnamedTypeHomes.lib_package.Values_x>();
    p.Value.X = 8;
    var evalᴛ1 = which(p.OrTypedNil());
    fmt.Println(n.X, evalᴛ1);
    (_, ok) = lib.Of<nint>(1)._<ж<main_typeᴛ2>>(ᐧ);
    fmt.Println(ok);
}

} // end main_package
