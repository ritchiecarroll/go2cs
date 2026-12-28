// Copyright (c) 2017-2023 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using strings = strings_package;
using sync = sync_package;
using atomic = global::go.sync.atomic_package;
using global::go.sync;
using ꓸꓸꓸerror = variadic<error>;

partial class multierr_package {

internal static slice<byte> _singlelineSeparator = slice<byte>("; "u8);
internal static slice<byte> _multilinePrefix = slice<byte>("the following errors occurred:"u8);
internal static slice<byte> _multilineSeparator = slice<byte>("\n -  "u8);
internal static slice<byte> _multilineIndent = slice<byte>("    "u8);

[GoLazy] partial class lazyᴛ_bufferPool { internal static readonly ж<sync.Pool> Ꮡ_bufferPool = new StaticBox<sync.Pool>(new sync.Pool(
    New: [GoFunc("init.func1")] () => Ꮡ(new bytes.Buffer())
)); }
internal static ref sync.Pool _bufferPool => ref ((StaticBox<sync.Pool>)Ꮡ_bufferPool).ValueSlot;

partial interface errorGroup {
    slice<error> Errors();
}

public static slice<error> Errors(error err) {
    if (err == nil) {
        return default;
    }

    var (eg, ok) = err._<ж<multiError>>(ᐧ);
    if (!ok) {
        return [err];
    }

    return appendꓸꓸꓸ((slice<error>)(default), eg.Errors());
}

partial struct multiError {
    internal atomic.Bool copyNeeded;
    internal slice<error> errors;
}

internal static errorGroup _ᴛ1ʗ = new multiErrorжerrorGroup(((ж<multiError>)nil));

internal static slice<error> Errors⁔(/*this*/ ж<multiError> Ꮡmerr) {
    ref var merr = ref Ꮡmerr.DerefOrNull();

    if (Ꮡmerr == nil) {
        return default;
    }
    return merr.errors;
}

internal static @string Error⁔(/*this*/ ж<multiError> Ꮡmerr) {
    ref var merr = ref Ꮡmerr.DerefOrNull();

    if (Ꮡmerr == nil) {
        return "";
    }

    var buff = Ꮡ_bufferPool.Get()._<ж<bytes.Buffer>>();
    buff.Reset();

    merr.writeSingleline(new bytes_BufferжWriter(buff));

    @string result = buff.String();
    Ꮡ_bufferPool.Put(buff.OrTypedNil());
    return result;
}

internal static partial void Format⁔(/*this*/ ref multiError merr, fmt.State f, rune c) {
    if (c == 'v' && f.Flag('+')) {
        merr.writeMultiline(fmt_StateᴠWriter.ᐧFrom(f));
    } else {
        merr.writeSingleline(fmt_StateᴠWriter.ᐧFrom(f));
    }
}

internal static void writeSingleline⁔(/*this*/ ref multiError merr, io.Writer w) {
    var first = true;
    foreach (var (_, item) in range(merr.errors)) {
        if (first) {
            first = false;
        } else {
            w.Write(_singlelineSeparator);
        }
        io.WriteString(w, item.Error());
    }
}

internal static void writeMultiline⁔(/*this*/ ref multiError merr, io.Writer w) {
    w.Write(_multilinePrefix);
    foreach (var (_, item) in range(merr.errors)) {
        w.Write(_multilineSeparator);
        var evalᴛ1 = fmt.Sprintf("%+v"u8, item);
        writePrefixLine(w, _multilineIndent, evalᴛ1);
    }
}

internal static void writePrefixLine(io.Writer w, slice<byte> prefix, @string s) {
    var first = true;
    while (len(s) > 0) {
        if (first) {
            first = false;
        } else {
            w.Write(prefix);
        }

        nint idx = strings.IndexByte(s, (byte)'\n');
        if (idx < 0) {
            idx = len(s) - 1;
        }

        io.WriteString(w, s.slice(0, idx + 1));
        s = s.slice(idx + 1);
    }
}

partial struct inspectResult {
    public nint Count;
    public nint Capacity;
    public nint FirstErrorIdx;
    public bool ContainsMultiError;
}

internal static inspectResult /*res*/ inspect(slice<error> errors) {
    inspectResult res = default;

    var first = true;
    foreach (var (i, err) in range(errors)) {
        if (err == nil) {
            continue;
        }

        res.Count++;
        if (first) {
            first = false;
            res.FirstErrorIdx = i;
        }

        var (merr, ok) = err._<ж<multiError>>(ᐧ); if (ok) {
            res.Capacity += len(merr.errors);
            res.ContainsMultiError = true;
        } else {
            res.Capacity++;
        }
    }
    return res;
}

internal static error fromSlice(slice<error> errors) {
    switch (len(errors)) {
    case 0: {
        return default;
    }
    case 1: {
        return errors[0];
    }}

    var res = inspect(errors);
    switch (res.Count) {
    case 0: {
        return default;
    }
    case 1: {
        return errors[res.FirstErrorIdx];
    }
    case var ᴛ when ᴛ == len(errors): {
        if (!res.ContainsMultiError) {
            var @out = appendꓸꓸꓸ((slice<error>)(default), errors);
            return new multiErrorжerror(Ꮡ(new multiError(errors: @out)));
        }
        break;
    }}

    var nonNilErrs = new slice<error>(0, res.Capacity);
    foreach (var (_, err) in range(errors.slice(res.FirstErrorIdx))) {
        if (err == nil) {
            continue;
        }

        var (nested, ok) = err._<ж<multiError>>(ᐧ); if (ok) {
            nonNilErrs = appendꓸꓸꓸ(nonNilErrs, nested.errors);
        } else {
            nonNilErrs = append(nonNilErrs, err);
        }
    }

    return new multiErrorжerror(Ꮡ(new multiError(errors: nonNilErrs)));
}

public static error Combine(params ꓸꓸꓸerror errorsʗp) {
    var errors = errorsʗp.slice();

    return fromSlice(errors);
}

public static error Append(error left, error right) {
    switch (ᐧ) {
    case {} when left == nil: {
        return right;
    }
    case {} when right == nil: {
        return left;
    }}

    var (_, ok) = right._<ж<multiError>>(ᐧ); if (!ok) {
        var (l, okΔ1) = left._<ж<multiError>>(ᐧ); if (okΔ1 && !l.ᏑcopyNeeded.Swap(true)) {
            var errs = append(l.errors, right);
            return new multiErrorжerror(Ꮡ(new multiError(errors: errs)));
        } else if (!okΔ1) {
            return new multiErrorжerror(Ꮡ(new multiError(errors: [left, right])));
        }
    }

    var errors = array<error>([left, right]);
    return fromSlice(errors[0..]);
}

public static bool /*errored*/ AppendInto(ж<error> Ꮡinto, error err) {
    ref var into = ref Ꮡinto.DerefOrNull();

    if (Ꮡinto == nil) {
        throw panic("misuse of multierr.AppendInto: into pointer must not be nil");
    }

    if (err == nil) {
        return false;
    }
    into = Append(into, err);
    return true;
}

partial interface Invoker {
    error Invoke();
}

public delegate error Invoke();

internal static partial error ΔInvoke⁔(/*this*/ Invoke i) { return i(); }

public static Invoker Close(io.Closer closer) {
    return new InvokeᴠInvoker(new Invoke(closer.Close));
}

public static partial void AppendInvoke(ж<error> into, Invoker invoker) {
    AppendInto(into, invoker.Invoke());
}

public static partial void AppendFunc(ж<error> into, Func<error> fn) {
    AppendInvoke(into, new InvokeᴠInvoker((fn is {} fnᴛ1 ? new Invoke(fnᴛ1) : null)));
}

} // end multierr_package
