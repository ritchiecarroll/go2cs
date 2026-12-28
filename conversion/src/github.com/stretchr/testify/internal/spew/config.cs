/*
 * Copyright (c) 2013-2016 Dave Collins <dave@davec.name>
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */

namespace go.github.com.stretchr.testify.@internal;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using os = os_package;
using ꓸꓸꓸany = variadic<any>;

partial class spew_package {

partial struct ConfigState {
    public @string Indent;
    public nint MaxDepth;
    public bool DisableMethods;
    public bool DisablePointerMethods;
    public bool DisablePointerAddresses;
    public bool DisableCapacities;
    public bool ContinueOnMethod;
    public bool SortKeys;
    public bool SpewKeys;
}

public static readonly ж<ConfigState> ᏑConfig = new StaticBox<ConfigState>(new ConfigState(Indent: " "));
public static ref ConfigState Config => ref ((StaticBox<ConfigState>)ᏑConfig).ValueSlot;

internal static error /*err*/ Errorf⁔(/*this*/ ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Errorf(format, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Fprint⁔(/*this*/ ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprint(w, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Fprintf⁔(/*this*/ ж<ConfigState> Ꮡc, io.Writer w, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprintf(w, format, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Fprintln⁔(/*this*/ ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprintln(w, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Print⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Print(Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Printf⁔(/*this*/ ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Printf(format, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static (nint n, error err) Println⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Println(Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static @string Sprint⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprint(Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static @string Sprintf⁔(/*this*/ ж<ConfigState> Ꮡc, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprintf(format, Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static @string Sprintln⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprintln(Ꮡc.convertArgs(a).ꓸꓸꓸ);
}

internal static fmt.Formatter NewFormatter⁔(/*this*/ ж<ConfigState> Ꮡc, any v) {
    return newFormatter(Ꮡc, v);
}

internal static void Fdump⁔(/*this*/ ж<ConfigState> Ꮡc, io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fdump(Ꮡc, w, a.ꓸꓸꓸ);
}

internal static void Dump⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fdump(Ꮡc, new os.FileжWriter(os.Stdout), a.ꓸꓸꓸ);
}

internal static @string Sdump⁔(/*this*/ ж<ConfigState> Ꮡc, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    fdump(Ꮡc, new bytes_BufferжWriter(Ꮡbuf), a.ꓸꓸꓸ);
    return Ꮡbuf.String();
}

internal static slice<any> /*formatters*/ convertArgs⁔(/*this*/ ж<ConfigState> Ꮡc, slice<any> args) {
    slice<any> formatters = default;

    formatters = new slice<any>(len(args));
    foreach (var (index, arg) in range(args)) {
        formatters[index] = newFormatter(Ꮡc, arg);
    }
    return formatters;
}

public static ж<ConfigState> NewDefaultConfig() {
    return Ꮡ(new ConfigState(Indent: " "));
}

} // end spew_package
