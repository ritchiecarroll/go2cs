namespace go.NestedNamespaceForwarder;

using http = net.http_package;
using osexec = os.exec_package;
using strings = strings_package;
using exec = os.exec_package;
using net;

partial class lib_package {

partial interface ExitError {
    @string String();
    @string Error();
    bool Exited();
    nint ExitStatus();
}

partial struct ExitErrorWrapper {
    /*embed*/ public ж<os.exec_package.ExitError> ExitError;
}

internal static ExitError _ᴛ1ʗ = new ExitErrorWrapper();

internal static nint ExitStatus⁔(/*this*/ ExitErrorWrapper eew) {
    return eew.ExitCode();
}

partial struct ValueWrapper {
    /*embed*/ public os.exec_package.ExitError ExitError;
}

partial struct RequestWrapper {
    /*embed*/ public ж<net.http_package.Request> Request;
}

partial interface ExitCoder {
    nint ExitCode();
    @string String();
}

partial interface Requester {
    bool ProtoAtLeast(nint major, nint minor);
}

partial interface Lengther {
    nint Len();
    @string String();
}

partial struct BuilderWrapper {
    /*embed*/ public ж<strings_package.Builder> Builder;
}

public static partial slice<@string> Probe() {
    var w = new ExitErrorWrapper(Ꮡ(new osexec.ExitError()));
    ExitError e = w;
    ExitCoder v = new ValueWrapper();
    Requester r = new RequestWrapper(Ꮡ(new http.Request(ProtoMajor: 1, ProtoMinor: 1)));
    var builder = new BuilderWrapper(Ꮡ(new strings.Builder()));
    builder.Builder.WriteString("gopher");
    Lengther b = builder;

    ExitCoder foreignValue = new exec_ExitErrorᴠExitCoder(new osexec.ExitError());
    ExitCoder foreignPointer = new exec_ExitErrorжExitCoder(Ꮡ(new osexec.ExitError()));

    return slice<@string>([
        e.Error(), e.String(),
        intText(e.ExitStatus()),
        intText(v.ExitCode()), v.String(),
        boolText(r.ProtoAtLeast(1, 1)), boolText(r.ProtoAtLeast(2, 0)),
        intText(b.Len()), b.String(),
        intText(foreignValue.ExitCode()), foreignValue.String(),
        intText(foreignPointer.ExitCode()), foreignPointer.String()
    ]);
}

internal static @string boolText(bool b) {
    if (b) {
        return "true";
    }

    return "false";
}

internal static @string intText(nint n) {
    if (n < 0) {
        return "-"u8 + intText(-n);
    }

    if (n < 10) {
        return (@string)(rune)('0' + n);
    }

    return intText(n / 10) + ((@string)(rune)('0' + n % 10));
}

} // end lib_package
