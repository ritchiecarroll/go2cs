// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.log;

using context = context_package;
using Δslog = go.log.slog_package;
using os = os_package;
using go.log;
using io = io_package;
using static go.log.slog_internal_test_package;

partial class slog_test_package {

// A LevelHandler wraps a Handler with an Enabled method
// that returns false for levels below a minimum.
partial struct LevelHandler {
    internal Δslog.Leveler level;
    internal Δslog.Handler handler;
}

// NewLevelHandler returns a LevelHandler with the given level.
// All methods except Enabled delegate to h.
public static ж<LevelHandler> NewLevelHandler(Δslog.Leveler level, Δslog.Handler h) {
    // Optimization: avoid chains of LevelHandlers.
    var (lh, ok) = h._<ж<LevelHandler>>(ᐧ); if (ok) {
        h = lh.Handler();
    }
    return Ꮡ(new LevelHandler(level, h));
}

// Enabled implements Handler.Enabled by reporting whether
// level is at least as large as h's level.
internal static bool Enabled⁔(/*this*/ ref LevelHandler h, context.Context _, Δslog.Level level) {
    return level >= h.level.Level();
}

// Handle implements Handler.Handle.
internal static error Handle⁔(/*this*/ ref LevelHandler h, context.Context ctx, Δslog.Record r) {
    r = r.ΔClone();

    return h.handler.Handle(ctx, r);
}

// WithAttrs implements Handler.WithAttrs.
internal static Δslog.Handler WithAttrs⁔(/*this*/ ref LevelHandler h, slice<Δslog.Attr> attrs) {
    var evalᴛ1 = h.handler.WithAttrs(attrs);
    return new slog_test_package.LevelHandlerжHandler(NewLevelHandler(h.level, evalᴛ1));
}

// WithGroup implements Handler.WithGroup.
internal static Δslog.Handler WithGroup⁔(/*this*/ ref LevelHandler h, @string name) {
    var evalᴛ1 = h.handler.WithGroup(name);
    return new slog_test_package.LevelHandlerжHandler(NewLevelHandler(h.level, evalᴛ1));
}

// Handler returns the Handler wrapped by h.
internal static Δslog.Handler Handler⁔(/*this*/ ref LevelHandler h) {
    return h.handler;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string notPrintedˢ => ref notPrintedˢᵇ;
private static readonly @string notPrintedˢᵇ = "not printed"u8;
internal static ref readonly @string printedˢ => ref printedˢᵇ;
private static readonly @string printedˢᵇ = "printed"u8;

// This example shows how to Use a LevelHandler to change the level of an
// existing Handler while preserving its other behavior.
//
// This example demonstrates increasing the log level to reduce a logger's
// output.
//
// Another typical use would be to decrease the log level (to LevelDebug, say)
// during a part of the program that was suspected of containing a bug.
public static void ExampleHandler_levelHandler() {
    var removeTime = [GoFunc("ExampleHandler_levelHandler.func1")] (slice<@string> groups, Δslog.Attr a) => {
        if (a.Key == Δslog.TimeKey && len(groups) == 0) {
            return new Δslog.Attr();
        }
        return a;
    };
    var th = Δslog.NewTextHandler(new os.FileжWriter(os.Stdout), Ꮡ(new Δslog.HandlerOptions(ReplaceAttr: removeTime)));
    var logger = Δslog.New(new slog_test_package.LevelHandlerжHandler(NewLevelHandler(Δslog.LevelWarn, new Δslog.TextHandlerжHandler(th))));
    logger.Info(notPrintedˢ);
    logger.Warn(printedˢ);

    // Output:
    // level=WARN msg=printed
}

} // end slog_test_package
