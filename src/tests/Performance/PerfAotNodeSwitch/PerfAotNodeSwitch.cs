namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Node {
    public nint Kind;
    public nint Pos;
    public nint End;
    public ж<Node> Parent;
}

internal static ж<Node> @base(this ж<Node> Ꮡn) { return Ꮡn; }

partial interface Expr {
    ж<Node> @base();
}

partial interface Stmt {
    ж<Node> @base();
    void isStmt();
}

partial struct Ident {
    /*embed*/ public Node Node;
    public @string Name;
}

partial struct Num {
    /*embed*/ public Node Node;
    public nint Val;
}

partial struct Binary {
    /*embed*/ public Node Node;
    public nint Op;
    public Expr L, R;
}

partial struct Unary {
    /*embed*/ public Node Node;
    public nint Op;
    public Expr X;
}

partial struct Paren {
    /*embed*/ public Node Node;
    public Expr X;
}

partial struct Call {
    /*embed*/ public Node Node;
    public Expr Fn;
    public slice<Expr> Args;
}

partial struct ExprStmt {
    /*embed*/ public Node Node;
    public Expr X;
}

partial struct Return {
    /*embed*/ public Node Node;
    public Expr X;
}

internal static void isStmt(this ref ExprStmt _) { }
internal static void isStmt(this ref Return _) { }

internal static slice<@string> names = ["a", "bb", "ccc", "dddd", "ee", "f"];

internal static Expr build(nint depth, nint seed) {
    if (depth == 0) {
        if (seed % 2 == 0) {
            return new NumжExpr(Ꮡ(new Num(Node: new Node(Kind: 1, Pos: seed, End: seed + 1), Val: seed % 97)));
        }
        return new IdentжExpr(Ꮡ(new Ident(Node: new Node(Kind: 2, Pos: seed, End: seed + 2), Name: names[seed % len(names)])));
    }
    switch (seed % 4) {
    case 0: {
        return new BinaryжExpr(Ꮡ(new Binary(Node: new Node(Kind: 3, Pos: seed), Op: seed % 3, L: build(depth - 1, seed * 3 + 1), R: build(depth - 1, seed * 5 + 2))));
    }
    case 1: {
        return new UnaryжExpr(Ꮡ(new Unary(Node: new Node(Kind: 4, Pos: seed), Op: 1, X: build(depth - 1, seed + 7))));
    }
    case 2: {
        return new ParenжExpr(Ꮡ(new Paren(Node: new Node(Kind: 5, Pos: seed), X: build(depth - 1, seed * 7 + 3))));
    }
    default: {
        return new CallжExpr(Ꮡ(new Call(Node: new Node(Kind: 6, Pos: seed), Fn: build(0, seed + 1), Args: slice<Expr>([build(depth - 1, seed + 11), build(depth - 1, seed + 13)]))));
    }}

}

internal static nint eval(Expr e) {
    switch (e.type()) {
    case ж<Num> x: {
        return x.Val + x.Node.Kind;
    }
    case ж<Ident> x: {
        return len(x.Name) + x.Pos;
    }
    case ж<Binary> x: {
        nint l = eval(x.L);
        nint r = eval(x.R);
        switch (x.Op) {
        case 0: {
            return l + r;
        }
        case 1: {
            return l - r;
        }
        default: {
            return l ^ r;
        }}

        break;
    }
    case ж<Unary> x: {
        return -eval(x.X);
    }
    case ж<Paren> x: {
        return eval(x.X) + x.of(Paren.ᏑNode).@base().Kind;
    }
    case ж<Call> x: {
        nint s = eval(x.Fn);
        foreach (var (_, a) in range(x.Args)) {
            s += eval(a);
        }
        return s;
    }}
    return 0;
}

internal static nint run(nint rounds) {
    slice<any> stmts = default;
    for (nint i = 0; i < 16; i++) {
        var e = build(7, i * 31 + 5);
        if (i % 3 == 0) {
            stmts = append(stmts, (any)(Ꮡ(new Return(Node: new Node(Kind: 9, Pos: i), X: e))));
        } else {
            stmts = append(stmts, (any)(Ꮡ(new ExprStmt(Node: new Node(Kind: 8, Pos: i), X: e))));
        }
    }

    nint total = 0;
    for (nint r = 0; r < rounds; r++) {
        foreach (var (_, s) in range(stmts)) {
            var (st, ok) = s._<Stmt>(ᐧ);
            if (!ok) {
                continue;
            }
            var (ret, okΔ1) = st._<ж<Return>>(ᐧ); if (okΔ1) {
                total += eval(ret.X) + ret.End;
            } else if (st._<ж<ExprStmt>>(out var es)) {
                total ^= (nint)(eval(es.X) + es.of(ExprStmt.ᏑNode).@base().Kind);
            }
        }
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(100000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
