// RuntimeFallbackErrors.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Diagnostics.CodeAnalysis;

// ---------------------------------------------------------------------------------------------
// THE PANIC VALUES OF A PROGRAM THAT NEVER LOADS THE RUNTIME PACKAGE
//
// golib raises Go's run-time panics and sits below the converted `runtime`, whose module initializer registers the
// constructors of their values (RuntimeErrorPanic's hooks). A program that imports nothing, or only packages that do not
// reach runtime (math, math/bits, unicode, unicode/utf8, cmp, unsafe), loads no runtime.dll. Its panics carried the text as
// a string, so `err, ok := recover().(error)` answered false and `case error:` was not taken, where Go recovers a
// runtime.Error in every program. These types stand in there. Each is a value that implements `error` itself, so an
// assertion needs no generated shell, and has Go's `RuntimeError()` for an interface that asks for it.
//
// The class is named as the package is, so a type prints with its Go name (`runtime.boundsError`). It is in a namespace of
// its own because the converted package is `go.runtime_package`. The two pointer types of the real package
// (*TypeAssertionError, *PanicNilError) are values here and print without the star.
// ---------------------------------------------------------------------------------------------
namespace go.golib.fallback;

internal static class runtime_package
{
    // What the extension-method scan reads from this class, kept through a trim. The scan skips golib's other classes:
    // their extension methods are C# helpers, not Go methods.
    [DynamicallyAccessedMembers(GoExtensionHostAttribute.HostMembers)]
    internal static readonly System.Type Host = typeof(runtime_package);

    // runtime.errorString: Error() puts the prefix before the message.
    internal readonly record struct errorString(string Message) : error
    {
        @string error.Error() => this.Error();
    }

    // runtime.plainError: no prefix.
    internal readonly record struct plainError(string Message) : error
    {
        @string error.Error() => this.Error();
    }

    // runtime.boundsError, with its text already formatted.
    internal readonly record struct boundsError(string Text) : error
    {
        @string error.Error() => this.Error();
    }

    // *runtime.TypeAssertionError, with its text already formatted. Go compares the pointers, so no two are equal.
    internal readonly record struct TypeAssertionError(string Text, object Identity) : error
    {
        public TypeAssertionError(string text) : this(text, new object())
        {
        }

        @string error.Error() => this.Error();
    }

    // *runtime.PanicNilError, the value of panic(nil); a pointer in Go too.
    internal readonly record struct PanicNilError(object Identity) : error
    {
        public PanicNilError() : this(new object())
        {
        }

        @string error.Error() => this.Error();
    }

    public static @string Error(this errorString e) => "runtime error: " + e.Message;

    public static @string Error(this plainError e) => e.Message;

    public static @string Error(this boundsError e) => e.Text;

    public static @string Error(this TypeAssertionError e) => e.Text;

    public static @string Error(this PanicNilError _) => "panic called with nil argument";

    public static void RuntimeError(this errorString _)
    {
    }

    public static void RuntimeError(this plainError _)
    {
    }

    public static void RuntimeError(this boundsError _)
    {
    }

    public static void RuntimeError(this TypeAssertionError _)
    {
    }

    public static void RuntimeError(this PanicNilError _)
    {
    }
}
