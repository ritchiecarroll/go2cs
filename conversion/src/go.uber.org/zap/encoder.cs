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

using errors = errors_package;
using fmt = fmt_package;
using sync = sync_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;

partial class zap_package {

internal static error errNoEncoderNameSpecified = errors.New("no encoder name specified");
[GoLazy] partial class lazyᴛ_encoderNameToConstructor { internal static map<@string, Func<zapcore.EncoderConfig, (zapcore.Encoder, error)>> _encoderNameToConstructor = new map<@string, Func<zapcore.EncoderConfig, (zapcore.Encoder, error)>>{
    ["console"] = [GoFunc("init.func1")] (zapcore.EncoderConfig encoderConfig) => (zapcore.NewConsoleEncoder(encoderConfig), default),
    ["json"] = [GoFunc("init.func2")] (zapcore.EncoderConfig encoderConfig) => (zapcore.NewJSONEncoder(encoderConfig), default)
}; }
internal static readonly ж<sync.RWMutex> Ꮡ_encoderMutex = new StaticBox<sync.RWMutex>(default(sync.RWMutex));
internal static ref sync.RWMutex _encoderMutex => ref ((StaticBox<sync.RWMutex>)Ꮡ_encoderMutex).ValueSlot;

public static error RegisterEncoder(@string name, Func<zapcore.EncoderConfig, (zapcore.Encoder, error)> constructor) { GoFrame ᒐ = default; try {
    Ꮡ_encoderMutex.Lock();
    defer(Ꮡ_encoderMutex.Unlock, ref ᒐ);
    if (name == ""u8) {
        return errNoEncoderNameSpecified;
    }
    var (_, ok) = _encoderNameToConstructor[name, ꟷ]; if (ok) {
        return fmt.Errorf("encoder already registered for name %q"u8, name);
    }
    _encoderNameToConstructor[name] = constructor;
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (zapcore.Encoder, error) newEncoder(@string name, zapcore.EncoderConfig encoderConfig) { GoFrame ᒐ = default; try {
    if (encoderConfig.TimeKey != ""u8 && encoderConfig.EncodeTime == nil) {
        return (default, errors.New("missing EncodeTime in EncoderConfig"));
    }

    Ꮡ_encoderMutex.RLock();
    defer(Ꮡ_encoderMutex.RUnlock, ref ᒐ);
    if (name == ""u8) {
        return (default, errNoEncoderNameSpecified);
    }
    var (constructor, ok) = _encoderNameToConstructor[name, ꟷ];
    if (!ok) {
        return (default, fmt.Errorf("no encoder registered for name %q"u8, name));
    }
    return constructor(encoderConfig);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

} // end zap_package
