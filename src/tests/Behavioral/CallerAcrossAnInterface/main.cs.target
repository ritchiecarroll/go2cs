namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using front = CallerAcrossAnInterface.front_package;
using sink = CallerAcrossAnInterface.sink_package;
using CallerAcrossAnInterface;
using System.Runtime.CompilerServices;

partial class main_package {

internal static front.Sink s = new sink_TextжSink(Ꮡ(new sink.Text()));
internal static slice<front.Sink> ss = [s];

internal static @string usePlain() {
    @string r = front.Plain(s, "x");
    return r;
}

internal static @string useLoop() {
    @string r = front.Loop(ss, "x");
    return r;
}

internal static @string useSwitch() {
    @string r = front.Switch(s, 0, "x");
    return r;
}

internal static @string useFrontExpression() {
    @string r = front.Expression(s, "x");
    return r;
}

internal static @string useEmbedded() {
    @string r = front.Embedded(new front.Wrap(Sink: s), "x");
    return r;
}

internal static @string useDeferred() {
    @string r = front.Deferred(s, "x");
    return r;
}

internal static Func<@string> literal() {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literal.func1")] () => {
        @string r = s.Info("x");
        return r;
    };
}

internal static Func<@string> loopLiteral() {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("loopLiteral.func1")] () => {
        @string r = "";
        foreach (var (_, s) in range(ss)) {
            r = s.Info("x");
        }
        return r;
    };
}

internal static Func<@string> lit = literal();
internal static Func<@string> loopLit = loopLiteral();

internal static partial @string useLiteral() {
    @string r = lit();
    return r;
}

internal static partial @string useLoopLiteral() {
    @string r = loopLit();
    return r;
}

internal static partial @string useInPlace() {
    @string r = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("useInPlace.func1")] @string () => {
        @string rΔ1 = s.Info("x");
        return rΔ1;
    })();
    return r;
}

internal static partial @string useExpression() {
    var f = ((Func<front.Sink, @string, @string>)([GoWrapper("Sink.Info", "go2cs/CallerAcrossAnInterface/front")] (p0, p1) => builtin.wrapperRecv(p0).Info(p1)));
    @string r = f(s, "x");
    return r;
}

internal static partial @string where() {
    nint n = 0;
    [GoFunc("where.func1")] void add() {
        n++;
    }
    add();
    @string r = s.Info("x");
    return r;
}

internal static @string useWhere() {
    @string r = where();
    return r;
}

internal static partial @string above(nint skip) {
    var (pc, _, _, _) = runtime.Caller(skip + 1);
    return runtime.FuncForPC(pc).Name();
}

internal static @string useEach() {
    @string r = "";
    front.Each(1, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("useEach.func1")] (nint i) => {
        r = above(1) + " "u8 + above(2);
    });
    return r;
}

internal partial struct main_type /*dyn*/ {
    internal @string name;
    internal Func<@string> use;
}

internal static partial void main() {
    foreach (var (_, u) in range(slice<main_type>([new("plain", usePlain), new("loop", useLoop), new("switch", useSwitch), new("deferred", useDeferred), new("literal", useLiteral), new("literal with a loop", useLoopLiteral), new("in place", useInPlace), new("expression", useExpression), new("closure beside", useWhere), new("each", useEach),
        new("expression in the front end", useFrontExpression), new("embedded interface", useEmbedded)]))) {
        var seen = new map<@string, nint>{};
        foreach (var _ᴛ1 in range(30000)) {
            seen[u.use()]++;
        }
        fmt.Println(u.name, seen);
    }
}

} // end main_package
