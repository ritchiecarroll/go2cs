// Copyright (c) 2016 Uber Technologies, Inc.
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

using fmt = fmt_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using multierr = global::go.go.uber.org.multierr_package;
using global::go.go.uber.org;
using global::go.go.uber.org.zap;
using ꓸꓸꓸOption = variadic<zap_package.Option>;
using ꓸꓸꓸany = variadic<any>;

partial class zap_package {

internal static readonly @string _oddNumberErrMsg = "Ignored key without a value."u8;
internal static readonly @string _nonStringKeyErrMsg = "Ignored key-value pairs with non-string keys."u8;
internal static readonly @string _multipleErrMsg = "Multiple errors without a key."u8;

partial struct SugaredLogger {
    internal ж<Logger> @base;
}

internal static ж<Logger> Desugar⁔(/*this*/ ref SugaredLogger s) {
    var @base = s.@base.clone();
    @base.callerSkip -= 2;
    return @base;
}

internal static ж<SugaredLogger> Named⁔(/*this*/ ref SugaredLogger s, @string name) {
    return Ꮡ(new SugaredLogger(@base: s.@base.Named(name)));
}

internal static ж<SugaredLogger> WithOptions⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸOption optsʗp) {
    var opts = optsʗp.sslice();

    var @base = s.@base.clone();
    foreach (var (_, opt) in range(opts)) {
        opt.apply(@base);
    }
    return Ꮡ(new SugaredLogger(@base: @base));
}

internal static partial ж<SugaredLogger> With⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    var evalᴛ1 = s.sweetenFields(args);
    return Ꮡ(new SugaredLogger(@base: s.@base.With(evalᴛ1.ꓸꓸꓸ)));
}

internal static partial ж<SugaredLogger> WithLazy⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    var evalᴛ1 = s.sweetenFields(args);
    return Ꮡ(new SugaredLogger(@base: s.@base.WithLazy(evalᴛ1.ꓸꓸꓸ)));
}

internal static zapcore.Level Level⁔(/*this*/ ref SugaredLogger s) {
    return zapcore.LevelOf(s.@base.core);
}

internal static partial void Log⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(lvl, "", args, default);
}

internal static partial void Debug⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(DebugLevel, "", args, default);
}

internal static partial void Info⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(InfoLevel, "", args, default);
}

internal static partial void Warn⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(WarnLevel, "", args, default);
}

internal static partial void Error⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(ErrorLevel, "", args, default);
}

internal static partial void DPanic⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(DPanicLevel, "", args, default);
}

internal static partial void Panic⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(PanicLevel, "", args, default);
}

internal static partial void Fatal⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(FatalLevel, "", args, default);
}

internal static partial void Logf⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(lvl, template, args, default);
}

internal static partial void Debugf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(DebugLevel, template, args, default);
}

internal static partial void Infof⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(InfoLevel, template, args, default);
}

internal static partial void Warnf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(WarnLevel, template, args, default);
}

internal static partial void Errorf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(ErrorLevel, template, args, default);
}

internal static partial void DPanicf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(DPanicLevel, template, args, default);
}

internal static partial void Panicf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(PanicLevel, template, args, default);
}

internal static partial void Fatalf⁔(/*this*/ ref SugaredLogger s, @string template, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.log(FatalLevel, template, args, default);
}

internal static partial void Logw⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(lvl, msg, default, keysAndValues);
}

internal static partial void Debugw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(DebugLevel, msg, default, keysAndValues);
}

internal static partial void Infow⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(InfoLevel, msg, default, keysAndValues);
}

internal static partial void Warnw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(WarnLevel, msg, default, keysAndValues);
}

internal static partial void Errorw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(ErrorLevel, msg, default, keysAndValues);
}

internal static partial void DPanicw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(DPanicLevel, msg, default, keysAndValues);
}

internal static partial void Panicw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(PanicLevel, msg, default, keysAndValues);
}

internal static partial void Fatalw⁔(/*this*/ ref SugaredLogger s, @string msg, params ꓸꓸꓸany keysAndValuesʗp) {
    var keysAndValues = keysAndValuesʗp.slice();

    s.log(FatalLevel, msg, default, keysAndValues);
}

internal static partial void Logln⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(lvl, args, default);
}

internal static partial void Debugln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(DebugLevel, args, default);
}

internal static partial void Infoln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(InfoLevel, args, default);
}

internal static partial void Warnln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(WarnLevel, args, default);
}

internal static partial void Errorln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(ErrorLevel, args, default);
}

internal static partial void DPanicln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(DPanicLevel, args, default);
}

internal static partial void Panicln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(PanicLevel, args, default);
}

internal static partial void Fatalln⁔(/*this*/ ref SugaredLogger s, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.slice();

    s.logln(FatalLevel, args, default);
}

internal static partial error Sync⁔(/*this*/ ref SugaredLogger s) {
    return s.@base.Sync();
}

internal static partial void log⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, @string template, slice<any> fmtArgs, slice<any> context) {
    if (lvl < DPanicLevel && !s.@base.Core().Enabled(lvl)) {
        return;
    }

    @string msg = getMessage(template, fmtArgs);
    var ce = s.@base.Check(lvl, msg); if (ce != nil) {
        ce.Write(s.sweetenFields(context).ꓸꓸꓸ);
    }
}

internal static partial void logln⁔(/*this*/ ref SugaredLogger s, zapcore.Level lvl, slice<any> fmtArgs, slice<any> context) {
    if (lvl < DPanicLevel && !s.@base.Core().Enabled(lvl)) {
        return;
    }

    @string msg = getMessageln(fmtArgs);
    var ce = s.@base.Check(lvl, msg); if (ce != nil) {
        ce.Write(s.sweetenFields(context).ꓸꓸꓸ);
    }
}

internal static @string getMessage(@string template, slice<any> fmtArgs) {
    if (len(fmtArgs) == 0) {
        return template;
    }

    if (template != ""u8) {
        return fmt.Sprintf(template, fmtArgs.ꓸꓸꓸ);
    }

    if (len(fmtArgs) == 1) {
        var (str, ok) = fmtArgs[0]._<@string>(ᐧ); if (ok) {
            return str;
        }
    }
    return fmt.Sprint(fmtArgs.ꓸꓸꓸ);
}

internal static @string getMessageln(slice<any> fmtArgs) {
    @string msg = fmt.Sprintln(fmtArgs.ꓸꓸꓸ);
    return msg.slice(0, len(msg) - 1);
}

internal static slice<Field> sweetenFields⁔(/*this*/ ref SugaredLogger s, slice<any> args) {
    if (len(args) == 0) {
        return default;
    }

    slice<Field> fields = new slice<Field>(0, len(args));
    invalidPairs invalid = default;
    bool seenError = default;

    for (nint i = 0; i < len(args); ) {
        if (args[i]._<Field>(out var f)) {
            fields = append(fields, f);
            i++;
            continue;
        }

        if (args[i]._<error>(out var err)) {
            if (!seenError) {
                seenError = true;
                fields = append(fields, Error(err));
            } else {
                var evalᴛ1 = Error(err);
                s.@base.Error(_multipleErrMsg, evalᴛ1);
            }
            i++;
            continue;
        }

        if (i == len(args) - 1) {
            var evalᴛ2 = Any("ignored", args[i]);
            s.@base.Error(_oddNumberErrMsg, evalᴛ2);
            break;
        }

        var (key, val) = (args[i], args[i + 1]);
        if (!key._<@string>(out var keyStr)) {
            if (cap(invalid) == 0) {
                invalid = new invalidPairs(0, len(args) / 2);
            }
            invalid = append(invalid, new invalidPair(i, key, val));
        } else {
            fields = append(fields, Any(keyStr, val));
        }
        i += 2;
    }

    if (len(invalid) > 0) {
        var evalᴛ3 = Array("invalid", invalid);
        s.@base.Error(_nonStringKeyErrMsg, evalᴛ3);
    }
    return fields;
}

partial struct invalidPair {
    internal nint position;
    internal any key, value;
}

internal static partial error MarshalLogObject⁔(/*this*/ invalidPair p, zapcore.ObjectEncoder enc) {
    enc.AddInt64("position", (int64)p.position);
    Any("key", p.key).AddTo(enc);
    Any("value", p.value).AddTo(enc);
    return default;
}

partial struct invalidPairs /*[]invalidPair*/;

internal static error MarshalLogArray⁔(/*this*/ invalidPairs ps, zapcore.ArrayEncoder enc) {
    error err = default;
    foreach (var i in range(len(ps))) {
        err = multierr.Append(err, enc.AppendObject(ps[i]));
    }
    return err;
}

} // end zap_package
