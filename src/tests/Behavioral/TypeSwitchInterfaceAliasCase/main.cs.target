global using Local = go.TypeSwitchInterfaceAliasCase.lib_package.Messagerᴛ1;
global using Foreign = go.TypeSwitchInterfaceAliasCase.lib_package.Messagerᴛ1;
global using Setter = go.main_package.Setterᴛ1;
global using Whatever = object;
global using inner_hereᴛ1 = go.main_package.inner_here;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using lib = TypeSwitchInterfaceAliasCase.lib_package;
using TypeSwitchInterfaceAliasCase;

partial class main_package {

partial interface Setterᴛ1 /*dyn*/ :
    Local
{
    void Set(@string s);
}

partial struct note {
    internal @string text;
}

internal static @string Message(this ref note n) { return "note "u8 + n.text; }
internal static void Set(this ref note n, @string s) { n.text = s; }

partial struct text /*@string*/;

internal static @string Message(this text t) { return "text "u8 + ((@string)t); }

partial struct stop {
}

internal static @string Error(this stop _) { return "stop"; }
internal static bool Temporary(this stop _) { return true; }

internal static partial @string bound(any v) {
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case {} ΔvΔ1 when ΔvΔ1._<Setter>(out var vΔ1): {
        vΔ1.Set("set");
        return "setter "u8 + vΔ1.Message();
    }
    case {} ΔvΔ1 when ΔvΔ1._<Local>(out var vΔ1): {
        return "local "u8 + vΔ1.Message();
    }}
    return "other";
}

internal static partial @string foreign(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<Foreign>(out var vΔ1): {
        return "foreign "u8 + vΔ1.Message();
    }
    default: {
        var vΔ1 = v;
        return fmt.Sprintf("default %T"u8, vΔ1);
    }}
}

internal static @string unbound(any v) {
    switch (v.type()) {
    case nint _:
    case {} ᴛ1 when ᴛ1._<Setter>(out var _): {
        return "int or setter";
    }
    case @string _:
    case {} ᴛ1 when ᴛ1._<libꓸMessager>(out var _): {
        return "string or messager";
    }}

    return "other";
}

internal partial interface inner_here /*dyn*/ {
    bool Temporary();
}

internal static partial @string inner(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<inner_hereᴛ1>(out var vΔ1): {
        return fmt.Sprint("here ", vΔ1.Temporary());
    }}
    return "other";
}

internal static @string every(any v) {
    switch (v.type()) {
    case Whatever: {
        return "whatever";
    }}

    return "nil";
}

internal static partial @string fromError(error err) {
    switch (err.type()) {
    case {} Δe when Δe._<libꓸTemporary>(out var e): {
        return fmt.Sprint(e.Error(), " ", e.Temporary());
    }
    case null: {
        return "no error";
    }}
    return err.Error();
}

internal static partial @string generic<T>(T v) {
    v = v.ΔCopy();

    switch (((any)(v).OrTypedNilOf()).type()) {
    case {} ΔvΔ1 when ΔvΔ1._<Local>(out var vΔ1): {
        return "generic "u8 + vΔ1.Message();
    }}
    return "other";
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string twoˢ = "two"u8;
private static readonly object fourˢ = (@string)"four"u8;
private static readonly @string sixˢ = "six"u8;

internal static void main() {
    foreach (var (_, v) in range(slice<any>([Ꮡ(new note("one")), (text)(@string)twoˢ, new stop(), (nint)3, fourˢ, default, (ж<note>)nil, new note("value")]))) {
        var (n, isNote) = v._<ж<note>>(ᐧ); if (isNote && n == nil) {
            fmt.Println(unbound(v), "|", inner(v), "|", every(v));
            continue;
        }
        fmt.Println(bound(v), "|", foreign(v), "|", unbound(v), "|", inner(v), "|", every(v), "|", lib.Kind(v));
    }
    fmt.Println(fromError(new stop()), "|", fromError(default), "|", fromError(errors.New("plain")));
    fmt.Println(generic(Ꮡ(new note("five"))), "|", generic((text)(@string)sixˢ), "|", generic<nint>(7));
}

} // end main_package
