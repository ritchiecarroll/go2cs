namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Two_In /*dyn*/ {
    public nint X;
}

partial struct Two_Out /*dyn*/ {
    public @string Y;
}

partial struct Two {
    public Two_In In;
    public Two_Out Out;
}



partial struct Other {
    public Two_In In;
    public Two_Out Out;
}

partial struct Under_in_side_X /*dyn*/ {
    internal nint deep_er;
}

partial struct Under_in_side /*dyn*/ {
    public Under_in_side_X X;
}

partial struct Under {
    internal Under_in_side in_side;
}


partial struct Score {
    internal Under_in_side in_side;
}

partial struct Tagged_A /*dyn*/ {
    public nint N; /*`json:"n"`*/
}

partial struct Tagged_b_c_M /*dyn*/ {
    public @string K; /*`json:"k"`*/
}

partial struct Tagged_b_c /*dyn*/ {
    public Tagged_b_c_M M;
}

partial struct Tagged {
    public Tagged_A A;
    internal Tagged_b_c b_c;
}

partial struct Plain_A /*dyn*/ {
    public nint N;
}

partial struct Plain_b_c_M /*dyn*/ {
    public @string K;
}

partial struct Plain_b_c /*dyn*/ {
    public Plain_b_c_M M;
}

partial struct Plain {
    public Plain_A A;
    internal Plain_b_c b_c;
}

partial struct Mixed_P /*dyn*/ {
    public @string S;
}



partial struct Mixed_W /*dyn*/ {
    public nint B;
}

partial struct Mixed {
    public ж<Mixed_P> P;
    public slice<Mixed_P> L;
    public Mixed_P V;
    public array<Mixed_W> W = new(2);
}





partial struct Mixed2 {
    public ж<Mixed_P> P;
    public slice<Mixed_P> L;
    public Mixed_P V;
    public array<Mixed_W> W = new(2);
}

internal partial struct main_w /*dyn*/ {
    public Two_In In;
    public Two_Out Out;
}

internal partial struct main_l /*dyn*/ {
    public Two_In In;
}

internal partial struct main_local /*dyn*/ {
    public Two_In In;
}

internal static void main() {
    var t = new Two();
    (t.In.X, t.Out.Y) = (3, "o");
    var o = (Other)t;
    o.In.X++;
    fmt.Println("side by side:", t, o, (Two)o);

    var u = new Under();
    u.in_side.X.deep_er = 4;
    var s = (Score)u;
    s.in_side.X.deep_er++;
    fmt.Println("underscore:", u, s, (Under)s);

    var g = new Tagged();
    (g.A.N, g.b_c.M.K) = (5, "k");
    var p = (Plain)g;
    p.b_c.M.K += "+"u8;
    fmt.Println("tags:", g, p, (Tagged)p);

    var w = (main_w)t;
    w.Out.Y += "+"u8;
    main_w x = t;
    x.In.X = 9;
    fmt.Println("unnamed:", t, w, x, (Two)w, (Other)x);

    var m = new Mixed();
    m.V.S = "v";
    m.L = append(m.L, new Mixed_P("l"));
    var n = ((Mixed2)m).ΔClone();
    (n.L[0].S, n.V.S, n.W[1].B) = ("L", "V", 7);
    fmt.Println("mixed:", m, n, ((Mixed)n).V);

    var l = new main_l();
    l.In.X = 6;
    var c = (main_local)l;
    c.In.X++;
    fmt.Println("local:", l, c, (main_l)c);
}

} // end main_package
