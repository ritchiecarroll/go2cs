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

using fmt = fmt_package;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;

partial class spew_package {

public static error /*err*/ Errorf(@string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Errorf(format, convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Fprint(io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprint(w, convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Fprintf(io.Writer w, @string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprintf(w, format, convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Fprintln(io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Fprintln(w, convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Print(params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Print(convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Printf(@string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Printf(format, convertArgs(a).ꓸꓸꓸ);
}

public static (nint n, error err) Println(params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Println(convertArgs(a).ꓸꓸꓸ);
}

public static @string Sprint(params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprint(convertArgs(a).ꓸꓸꓸ);
}

public static @string Sprintf(@string format, params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprintf(format, convertArgs(a).ꓸꓸꓸ);
}

public static @string Sprintln(params ꓸꓸꓸany aʗp) {
    var a = aʗp.slice();

    return fmt.Sprintln(convertArgs(a).ꓸꓸꓸ);
}

internal static slice<any> /*formatters*/ convertArgs(slice<any> args) {
    slice<any> formatters = default;

    formatters = new slice<any>(len(args));
    foreach (var (index, arg) in range(args)) {
        formatters[index] = NewFormatter(arg);
    }
    return formatters;
}

} // end spew_package
