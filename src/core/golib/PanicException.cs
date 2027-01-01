// PanicException.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.
//
// Parts of this file are inspired by Go, whose notice they carry (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE, part by part:
// - PanicText: INSPIRED BY src/runtime/panic.go, Go 1.26.11, func preprintpanics. An error panic value prints its
//   Error(), a Stringer its String(). Its last arm, INSPIRED BY src/runtime/error.go, func printpanicval's default
//   case: any other value prints as `(type) address`.
// - the exception type, throw-site capture and the rest: original go2cs code.

using System;
using System.Diagnostics;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using System.Runtime.ExceptionServices;
using go.golib;

namespace go;

/// <summary>
/// Represents an exception for the "panic" keyword.
/// </summary>
[DebuggerNonUserCode]
public class PanicException(object? state, Exception? innerException = null) :
    Exception(null, innerException)
{
    /// <summary>
    /// The value <c>recover()</c> returns. A C# string is held as a Go string, whoever raised the panic: <c>any</c> shows
    /// its dynamic type, so <c>r.(string)</c> and <c>r == "text"</c> on golib's own panics need Go's.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    public object? State { get; } = state is string text ? (@string)text : state;

    /// <summary>
    /// Whether a <c>recover()</c> has stopped this panic — Go's <c>_panic.recovered</c>. Set by
    /// <see cref="builtin.recover"/>; cleared by <see cref="GoFrame.Capture"/>, because a panic
    /// arriving at a frame's catch is in flight and therefore unrecovered by definition. The deferred
    /// sequence that owns the panic re-raises it at its tail exactly when this is still false, so a
    /// NESTED panic recovered inside one of its deferred calls can no longer make it disappear
    /// (runtime's TestIssue43920/TestIssue43921; docs/phase4/DESIGN-recover-model.md).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool Recovered { get; set; }

    /// <summary>
    /// The <c>runtime.Goexit</c> whose deferred call raised this panic, or the panic it replaced: this panic's unwind has
    /// taken the Goexit's place. A panic does not end a Goexit, so the frame that recovers this one raises it again
    /// (<see cref="GoFrame.Run"/>). Null for a panic that overtook none, and once the Goexit goes on.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal GoexitException? Overtaken { get; set; }

    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    private string? m_message;

    // The exception rendering m_message raised, if one did (PanicText's fault), kept beside it so the value is rendered
    // once, as Go's preprintpanics renders it once, whoever reads it first.
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    private Exception? m_printFault;

    /// <summary>
    /// The panic value as Go's runtime reports it — <see cref="PanicText"/> of <see cref="State"/>.
    /// </summary>
    /// <remarks>
    /// Computed on FIRST READ, not at construction, because that is when Go computes it: Go runs
    /// <c>preprintpanics</c> only once a panic has gone unrecovered and is about to be printed. A
    /// recovered panic — <c>fmt</c>'s catchPanic, <c>text/template</c>'s errRecover, and every
    /// <c>defer func(){ recover() }()</c> in the corpus — therefore never calls a user
    /// <c>Error()</c>/<c>String()</c> at all, exactly as in Go, and pays nothing for the rule.
    /// </remarks>
    public override string Message => Rendered(out _);

    /// <summary>
    /// <see cref="Message"/>, and the exception its rendering raised, if one did, both computed once.
    /// </summary>
    internal string Rendered(out Exception? fault)
    {
        if (m_message is null)
        {
            string text = PanicText(State, out Exception? raised);
            m_printFault = raised;
            m_message = text;
        }

        fault = m_printFault;
        return m_message;
    }

    /// <summary>
    /// Renders a panic VALUE the way Go's runtime prints it.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's <c>preprintpanics</c> (runtime/panic.go) substitutes before anything is printed: an
    /// <c>error</c> panic value becomes its <c>Error()</c>, a <c>Stringer</c> its <c>String()</c>.
    /// Without that rule a converted <c>panic(err)</c> renders the managed value itself — for a
    /// pointer-held error, its ADDRESS (<c>panic: 0x211163e3340</c>) — which is not merely
    /// unlike Go, it destroys the one piece of information a panic report exists to carry. It cost
    /// the row-harvest-2 lane a diagnostic round-trip on the only defect it was chasing.
    /// </para>
    /// <para>
    /// Asking that question of the managed type system alone is not enough, and the gap is the whole
    /// corpus: a CONVERTED Go error does not implement golib's <c>error</c> interface — the converter
    /// emits <c>Error</c> as an extension method over its receiver — so <c>state is error</c> matches
    /// only golib's own carrier. <c>reflect</c>'s <c>panic(&amp;ValueError{...})</c> is the measured
    /// case: it arrives as a ж box, which implements nothing, carries no <c>String</c>, and answers
    /// <c>ToString()</c> with its address. It printed <c>panic: 0x2668d34e960</c> and cost two
    /// investigations their time. A value-held converted error was no better off — it printed the
    /// .NET type name. Both are why the method set is probed, not merely the interface.
    /// </para>
    /// <para>
    /// The <c>Stringer</c> arm is not redundant with <c>ToString()</c>, although a converted value's
    /// <c>ToString()</c> now returns the same text (<see cref="GoMethodText"/>): <c>ToString()</c> turns a
    /// panicking method into fmt's <c>%!v(PANIC=…)</c> text, where Go's runtime reports
    /// <c>panic while printing panic value</c>, and only a direct call lets the catch below see the
    /// panic. Before that forward, a named type's <c>ToString()</c> printed its underlying value, so
    /// <c>panic(2 * time.Second)</c> printed <c>2000000000</c> where Go prints <c>2s</c>. The
    /// method is found the way golib's <c>error&lt;T&gt;</c> finds <c>Error</c> — through the
    /// extension-method registry, which is where a converted Go method lives.
    /// </para>
    /// <para>
    /// Go throws a fatal <c>"panic while printing panic value"</c> if that substitution itself
    /// panics. Reproducing the FATALITY from a <see cref="Exception.Message"/> getter would be
    /// worse than the divergence it reports, so the text is returned instead of thrown, and the
    /// crash report (CrashReport, through <see cref="PanicText(object?, out Exception?)"/>) prints Go's
    /// fatal form: <c>fatal error: panic while printing panic value: </c> and the inner value.
    /// </para>
    /// </remarks>
    public static string PanicText(object? state) => PanicText(state, out _);

    /// <summary>
    /// <see cref="PanicText(object?)"/>, and the exception that faulted the rendering, if one did: Go's preprintpanics
    /// then throws a fatal error instead of printing the panic (CrashReport reports it, with
    /// <see cref="PrintFaultValue"/>).
    /// </summary>
    internal static string PanicText(object? state, out Exception? fault)
    {
        fault = null;

        try
        {
            return RenderPanicValue(state);
        }
        catch (Exception ex) when (ex is not GoexitException)
        {
            fault = ex;
            return "panic while printing panic value";
        }
    }

    /// <summary>
    /// The text after Go's <c>fatal error: panic while printing panic value: </c> (runtime/panic.go preprintpanics): the
    /// inner panic's value when it is a string, else <c>type T</c> with its dynamic type. A .NET exception that is not a
    /// Go panic is named by its .NET type.
    /// </summary>
    internal static string PrintFaultValue(Exception fault)
    {
        if (CrashReport.TryUnwrapPanic(fault, out PanicException? panic, out _) && panic is not null)
        {
            return panic.State switch
            {
                @string text => text.ToString(),
                string text => text,
                null => "type <nil>",
                object value => "type " + builtin.GetGoTypeName(value)
            };
        }

        return "type " + fault.GetType().Name;
    }

    private static string RenderPanicValue(object? state)
    {
        switch (state)
        {
            case null:
                return "nil";
            // Ahead of the method probes: this is the commonest panic value by far. Go prints a string
            // panic value, and the Error()/String() text below, through printindented.
            case @string text:
                return Indented(text.ToString());
        }

        if (state is error goError)
            return Indented(goError.Error().ToString());

        // The `error` arm above catches only what golib's own carrier holds. A CONVERTED Go
        // error implements no managed interface at all — the converter emits a Go method as an
        // extension method over its receiver — so the question has to be asked of the Go method
        // set, exactly as Go's `case error:` asks it of the dynamic type's.
        if (TryGoMethod(state, nameof(error.Error), out string errorText))
            return Indented(errorText);

        if (TryGoMethod(state, "String", out string stringer))
            return Indented(stringer);

        // printpanicval's basic arms, then printanycustomtype's: a named basic type prints as T(v).
        if (BasicText(state) is { } basic)
            return basic;

        if (GoReflect.TryUnwrapWrapperValue(state, out object? underlying))
        {
            while (GoReflect.TryUnwrapWrapperValue(underlying, out object? inner))
                underlying = inner;

            string type = GoReflect.GoTypeName(state.GetType());

            if (underlying is @string named)
                return $"{type}(\"{Indented(named.ToString())}\")";

            // printcomplex writes its own parentheses.
            if (BasicText(underlying) is { } value)
                return underlying is System.Numerics.Complex or complex64 ? type + value : $"{type}({value})";
        }

        // printpanicval's default arm (runtime/error.go): any other Go value prints as its dynamic type and its address,
        // `(main.pt) 0xc000012345`. Go's address is not this process's, so the value's identity hash stands in: the text
        // keeps Go's shape and its type, and no program could compare Go's address anyway. A value that is not a Go value
        // (a .NET object handed to panic from hand-written code) keeps its own text, faults included.
        object root = GoEqualityComparer.RootOf(state) ?? state;

        if (IsGoValue(root.GetType()) && GoReflect.KindOf(root.GetType()) is GoReflect.Struct or GoReflect.Pointer or GoReflect.Slice or
            GoReflect.Map or GoReflect.Array or GoReflect.Chan or GoReflect.Func or GoReflect.UnsafePointer)
        {
            string type = GoReflect.GoTypeName(root.GetType(), root is IArray ? GoReflect.ArrayDimsOfValue(root) : null);
            // A nil pointer or nil map has a nil data word, which Go prints as 0x0. A defined unsafe.Pointer's is the pointer
            // its wrapper holds.
            bool nil = root is INilPointer { IsNilPointer: true } or IMap { IsNil: true } ||
                       root is ValueType && GoReflect.KindOf(root.GetType()) == GoReflect.UnsafePointer && GoReflect.IsNilGoValue(root);
            return nil ? $"({type}) 0x0" : $"({type}) 0x{System.Runtime.CompilerServices.RuntimeHelpers.GetHashCode(root):x}";
        }

        return state.ToString() ?? "nil";
    }

    // A Go value's type: one of golib's own Go types (slice, map, array, channel, the pointer boxes), a type a converted
    // package declares (nested in its `<pkg>_package` class), or a func value.
    private static bool IsGoValue(Type type)
    {
        if (typeof(Delegate).IsAssignableFrom(type))
            return true;

        if (type.Assembly == typeof(PanicException).Assembly && type.Namespace == "go")
            return true;

        for (Type? declaring = type.DeclaringType; declaring is not null; declaring = declaring.DeclaringType)
        {
            if (declaring.Name.EndsWith("_package", StringComparison.Ordinal))
                return true;
        }

        return false;
    }

    // runtime/print.go's text for a value of a basic kind, or null for any other.
    private static string? BasicText(object value)
    {
        return value switch
        {
            bool flag => flag ? "true" : "false",
            sbyte or short or int or long or nint or byte or ushort or uint or ulong or nuint => ((IFormattable)value).ToString(null, System.Globalization.CultureInfo.InvariantCulture),
            uintptr address => address.Value.ToString(System.Globalization.CultureInfo.InvariantCulture),
            _ => GoPrintText.FloatText(value)
        };
    }

    // runtime/error.go's printindented: every "\n" is followed by a TAB, so a multi-line value stays inside its
    // report line's indentation.
    private static string Indented(string text)
    {
        return text.Contains('\n') ? text.Replace("\n", "\n\t") : text;
    }

    // Go's `error`/`stringer` are the structural `interface{ Error() string }` and
    // `interface{ String() string }`, so this asks the same question of the managed value: does its
    // Go method set carry the method? A converted Go method is an extension method over its
    // receiver, so the method set is the extension registry and the RECEIVER is what decides.
    //
    // Deciding on the receiver is what keeps Go's method SET honest, which matters most for `Error`: a
    // pointer-receiver `func (e *T) Error() string` converts to a `[GoRecv] this ref T` primary
    // plus go2cs-gen's ж<T> overload, and a `T&` parameter can never be an instance of a `T` value —
    // so the value shape declines and prints as a plain value, exactly as in Go, while the ж box
    // that a `panic(&T{...})` actually carries binds the pointer overload and prints its text.
    private static bool TryGoMethod(object state, string name, out string text)
    {
        text = "";

        // Every candidate is considered and the RECEIVER decides, rather than asking
        // GetExtensionMethod for its single best pick. For a ж box the registry answers the whole
        // ж<> family — every `Error(this ж<X>)` in every loaded assembly — and the precedence
        // comparer's winner is routinely some other X, which a receiver re-check can only reject,
        // never repair. Rejecting it is what left `panic(&ValueError{...})` printing its address
        // after the interface arm had already been written. Exactly one candidate can pass the
        // instance test, so the choice is unambiguous rather than merely first.
        MethodInfo? method = state.GetType().GetExtensionMethods().FirstOrDefault(candidate =>
            candidate.Name == name &&
            candidate.ReturnType == typeof(@string) &&
            candidate.GetParameters() is { Length: 1 } parameters &&
            parameters[0].ParameterType.IsInstanceOfType(state));

        if (method is null)
            return false;

        try
        {
            text = ((@string)method.Invoke(null, [state])!).ToString();
        }
        catch (TargetInvocationException ex) when (ex.InnerException is not null)
        {
            // A reflective call BOXES whatever the method threw. The caller's filter has to read the
            // real exception's type — a Goexit is the goroutine ending and must keep unwinding,
            // where anything else is only a failed substitution to report — and the wrapper hides
            // it, so the original is rethrown with its stack intact.
            ExceptionDispatchInfo.Capture(ex.InnerException).Throw();
        }

        return true;
    }

    /// <summary>
    /// Gets the stack trace of the site where this panic ORIGINALLY started, as
    /// <c>runtime.Stack</c>/<c>debug.Stack</c> must report it while the panic is being handled.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go keeps the panicking frames physically on the stack until the panic completes, so a
    /// traceback taken inside a deferred function shows the panic site. A CLR exception has already
    /// unwound those frames by the time a <c>finally</c>-based defer runs, and worse, both of the
    /// ways a panic travels DESTROY the trace: re-raising the same instance (<c>throw ex</c>) resets
    /// <see cref="Exception.StackTrace"/> to the re-raise point, and Go's own re-panic idiom
    /// (<c>defer func(){ p := recover(); panic(p) }()</c> — exactly what <c>sync.OnceFunc</c> does)
    /// creates a brand new panic in the deferred frame. This property is snapshotted ONCE, at the
    /// first catch, and inherited by any panic raised while handling this one, so the origin
    /// survives both.
    /// </para>
    /// <para>
    /// Cost is zero on the non-panicking path: the CLR fills <see cref="Exception.StackTrace"/> at
    /// throw time regardless, and nothing here is computed unless a panic is actually caught.
    /// </para>
    /// </remarks>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    public StackTrace? PanicTrace { get; private set; }

    /// <summary>
    /// Reports the panic SITE first, then the frames the panic unwound through to reach the reader —
    /// the closest a CLR exception can come to Go's single, uninterrupted panic traceback.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The base property cannot answer this on its own. A panic reaches its reporter by being
    /// re-raised from <c>GoFunc.HandleFinally</c> (<c>throw CapturedPanic.Value</c>, after the
    /// deferred sequence declined to recover it), and re-raising a stored instance RESETS
    /// <see cref="Exception.StackTrace"/> to the re-raise point. Worse, a runtime-error panic — a nil
    /// dereference, a divide by zero — is SYNTHESIZED by <see cref="golib.RuntimeErrorPanic"/> from
    /// the .NET exception and was never thrown at the fault site at all, so its base trace can only
    /// ever name the re-raise. Both cases print the same useless frame: every panic in the corpus
    /// appears to originate inside the defer machinery, and the real fault site — the whole reason a
    /// traceback is read — is gone.
    /// </para>
    /// <para>
    /// <see cref="PanicTrace"/> already holds the origin, snapshotted once at the first catch, and is
    /// how <c>runtime.Stack</c> reproduces Go's traceback. This makes every OTHER reader — the
    /// Phase-4 test host, an unhandled-exception dump, a debugger — see it too, without any of them
    /// having to know the panic machinery exists.
    /// </para>
    /// </remarks>
    public override string? StackTrace
    {
        get
        {
            string? unwound = base.StackTrace;

            if (PanicTrace is null || PanicTrace.FrameCount == 0)
                return unwound;

            // StackTrace.ToString() terminates its final frame with a newline; Exception.StackTrace
            // does not — so the origin concatenates onto the unwind cleanly, and trims to match the
            // base property's shape when there is no unwind to append.
            string origin = PanicTrace.ToString();

            return unwound is null ? origin.TrimEnd() : origin + unwound;
        }
    }

    /// <summary>
    /// Gets this panic's OWN site: the trace of the raised exception as its first catching frame saw
    /// it, from the throw site to that frame. Unlike <see cref="PanicTrace"/>, a re-panic's inheritance
    /// never overwrites it.
    /// </summary>
    /// <remarks>
    /// runtime's <c>captureCallers</c> splices it beneath <c>runtime.gopanic</c> when a
    /// <c>Callers</c> runs inside this panic's deferred sequence, which is where Go's unwinder still
    /// finds the panicking frames (docs/phase4/DESIGN-panic-stack-frames.md §3.B, [P2-2]).
    /// </remarks>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal StackTrace? SiteTrace { get; private set; }

    // The frames below SiteTrace's last, one stretch for each deferring function the panic was raised past (ExtendSite), and
    // how many of the array's places hold one. It grows by doubling: a panic that leaves a recursion passes a deferring function
    // at each level, and a copy of the whole tail at each made a panic from a depth of a hundred thousand take many minutes.
    private StackFrame[] m_siteTail = [];
    private int m_siteTailLength;

    // The trace of the last re-raise, from the Run that made it to the frame that caught it, until that frame's Run takes it.
    private StackTrace? m_reRaise;

    /// <summary>
    /// Gets the activation of the <see cref="GoFrame.Run"/> that is raising this panic again past a function whose site it owns,
    /// or 0. The next catch is then the next deferring function, and the frames between the two are known.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal long ReRaisedBy { get; set; }

    /// <summary>Gets the frames of the panic's site: from the throw to the function whose Run owns it (<see cref="SiteOwner"/>).</summary>
    internal StackFrame[] SiteFrames()
    {
        StackFrame[] frames = SiteTrace?.GetFrames() ?? [];
        return m_siteTailLength == 0 ? frames : [.. frames, .. m_siteTail.AsSpan(0, m_siteTailLength)];
    }

    // The last of SiteFrames, without making the list.
    private StackFrame? LastSiteFrame => m_siteTailLength > 0 ? m_siteTail[m_siteTailLength - 1] : SiteTrace is { FrameCount: > 0 } site ? site.GetFrame(site.FrameCount - 1) : null;

    private void AppendSiteTail(ReadOnlySpan<StackFrame> frames)
    {
        int length = m_siteTailLength + frames.Length;

        if (length > m_siteTail.Length)
            Array.Resize(ref m_siteTail, Math.Max(length, m_siteTail.Length * 2));

        frames.CopyTo(m_siteTail.AsSpan(m_siteTailLength));
        m_siteTailLength = length;
    }

    /// <summary>
    /// Moves the site on to the next deferring function, whose Run is <paramref name="activation"/>. The panic went from the
    /// Run that owned the site to this one: Go's stack still holds what lies between them.
    /// </summary>
    /// <remarks>
    /// Nothing moves unless every step is known: the Run that raised the panic again owned the site of each panic of the chain
    /// (<see cref="Beneath"/>), and the re-raise's trace starts with that Run and its function. A trace names that function
    /// twice, its finally and then the function itself. Where the site ended at that function, what follows the two names is
    /// added; where it ended at its Run, a deferred call having raised the panic, the function is added too, once.
    /// Either this Run caught the panic from its own body, so the trace ends at this Run's function, which the site then ends
    /// at, or it caught it from a deferred call of its own (<paramref name="deferredFunction"/>, the function it invoked): the
    /// site then ends at this Run, above the deferring function, and <paramref name="running"/>, the panic this Run's calls
    /// were running, lies beneath. The trace must still name that function: a call that the JIT made a tail call has no frame,
    /// and a site without it would leave a function out.
    /// </remarks>
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Compares frame methods by identity. Without their metadata (Native AOT) the site stays where it was, and a trace omits the frames.")]
    internal void ExtendSite(long activation, object thread, System.Reflection.MethodBase? deferredFunction = null, PanicException? running = null)
    {
        bool fromDeferredCall = deferredFunction is not null;
        StackTrace? reRaise = m_reRaise;
        long owner = ReRaisedBy;

        m_reRaise = null;
        ReRaisedBy = 0;

        if (reRaise is null || owner == 0)
            return;

        // The chain's panics sit on one stack: the oldest one's frames reach down to the function that owned them all.
        PanicException oldest = this;

        for (int links = 0; ; links++)
        {
            if (links > 64 || oldest.SiteOwner != owner || !ReferenceEquals(oldest.SiteOwnerThread, thread))
                return;

            if (!oldest.SiteEndsAtRun || oldest.Beneath is not { } beneath)
                break;

            oldest = beneath;
        }

        StackFrame[] frames = reRaise.GetFrames();
        int first = 0;

        while (first < frames.Length && frames[first].GetMethod() == GoFrame.RunMethod)
            first++;

        // A trace that reaches a Run ends at that Run, which is not a part of the site.
        int end = frames.Length;

        if (fromDeferredCall)
        {
            while (end > first && frames[end - 1].GetMethod() == GoFrame.RunMethod)
                end--;
        }

        // Where this Run's function caught the panic itself, the last frame is that function, the new owner: it stays, also
        // where it is the same method as the one before it.
        int last = fromDeferredCall ? end : end - 1;

        if (first == 0 || first >= last || frames[first].GetMethod() is not { } function)
            return;

        if (deferredFunction is not null && Array.FindIndex(frames, first, end - first, frame => IsFrameOf(frame, deferredFunction)) < 0)
            return;

        int after = first;

        while (after < last && frames[after].GetMethod() == function)
            after++;

        if (oldest.SiteEndsAtRun)
            oldest.AppendSiteTail(frames.AsSpan(first, 1));
        else if (oldest.LastSiteFrame?.GetMethod() != function)
            return;

        oldest.AppendSiteTail(frames.AsSpan(after, end - after));
        oldest.SiteEndsAtRun = fromDeferredCall;

        if (fromDeferredCall && running is not null && !ReferenceEquals(running, oldest))
            oldest.Beneath = running;

        for (PanicException link = this; ; link = link.Beneath!)
        {
            link.SiteOwner = activation;

            if (ReferenceEquals(link, oldest))
                return;
        }
    }

    // A generic function's frame may name its definition where a delegate names the instance, so the two are compared as one
    // definition. Not by MetadataToken: under Native AOT its getter throws, out of GoFrame.Run.
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Compares frame methods by identity. Without their metadata (Native AOT) the site stays where it was, and a trace omits the frames.")]
    private static bool IsFrameOf(StackFrame frame, System.Reflection.MethodBase function) =>
        frame.GetMethod() is { } method && method.HasSameMetadataDefinitionAs(function);

    /// <summary>
    /// Gets the runtime frames Go's unwinder shows between <c>runtime.gopanic</c> and the panic site:
    /// a hardware fault adds <c>panicmem</c> and <c>sigpanic</c>, an integer divide adds
    /// <c>panicdivide</c>, an index out of range <c>panicBounds64</c> and <c>panicBounds</c>, and an explicit
    /// <c>panic(v)</c> adds none. Tagged where the panic is RAISED (builtin.panic and RuntimeErrorPanic's
    /// factories); every other panic golib raises keeps the default, <see cref="PanicFaultKind.Unmodelled"/>, which runtime's
    /// captureCallers refuses to splice.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal PanicFaultKind FaultKind { get; init; }

    /// <summary>
    /// Gets Go's throw text when this panic is one of <c>panicCheck1</c>'s -- an index, slice, slice3 or
    /// slice-convert bounds check, or a negative shift -- and <see langword="null"/> otherwise. Raised by
    /// code in package <c>runtime</c>, such a panic is Go's FATAL error with this text; anywhere else it is
    /// an ordinary panic. Tagged where the panic is raised (<see cref="golib.RuntimeErrorPanic"/>'s
    /// factories), and read where the panic is recovered or reported (<see cref="golib.RuntimePanicCheck"/>).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal string? RuntimeThrowText { get; init; }

    /// <summary>
    /// Gets the panic whose deferred sequence raised this one, when a deferred call panicked while that
    /// panic was being handled. Go's stack still holds it beneath: the deferred call's frame sits on
    /// the older panic's <c>runtime.gopanic</c>, until a recovery completes. Set by
    /// <see cref="GoFrame.Run"/>'s own catch; runtime's <c>captureCallers</c> splices down the chain.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal PanicException? Beneath { get; set; }

    /// <summary>
    /// Gets the panic this one was raised beneath — Go's <c>_panic.link</c>: the panic whose deferred call was running
    /// when this one was raised, recovered or not, until that recovery completes. Unlike <see cref="Beneath"/> it does not
    /// depend on which frame owns the site. Set once, by the innermost <see cref="GoFrame.Run"/> catch with a panic
    /// running; <see cref="golib.CrashReport"/> prints the chain (Go's <c>printpanics</c>).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal PanicException? Link { get; set; }

    /// <summary>
    /// Gets the C# string a Go string panic value arrived as, or <see langword="null"/>. A string LITERAL is interned, so
    /// two panics of one constant hold the same reference here, as Go's two interface words share the constant's
    /// deduplicated read-only data. The crash report compares it (Go's <c>preprintpanics</c>).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal string? StringSource { get; init; }

    /// <summary>
    /// Gets how many catches have adopted this panic (each <c>IsPanic</c> filter that caught it). One
    /// means the catch now running is the FIRST, so <see cref="SiteTrace"/> ends at it.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal int Catches { get; private set; }

    /// <summary>
    /// Gets the deferring <see cref="GoFrame.Run"/> ACTIVATION that owns this panic's site, or 0 when
    /// none provably does. It is stamped only at the first catch: by the Run of the frame whose catch
    /// that was, or by the Run whose own catch caught a deferred call's panic, and moves on with a panic
    /// that goes from one deferring function straight to the next (<see cref="ExtendSite"/>). Any other
    /// panic re-raised past its first catcher keeps its stamp, so a later Run never matches it: its site
    /// does not reach that Run, and runtime's <c>captureCallers</c> then splices nothing rather than a wrong list.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal long SiteOwner { get; set; }

    /// <summary>
    /// Gets whether the site ends at the owning <see cref="GoFrame.Run"/>, not at the deferring
    /// function: a deferred call raised this panic with no deferring frame of its own. Every Go frame
    /// of the site then stays on Go's stack, above the deferring function.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool SiteEndsAtRun { get; set; }

    /// <summary>
    /// Gets whether the panic was caught first by a Run, a deferred call of which raised it: <see cref="SiteTrace"/> then ends at
    /// that call, not at a Go function, also after <see cref="ExtendSite"/> has moved the site on. runtime's splice judges
    /// which function that call is (spliceableSite).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool CaughtFirstByARun { get; set; }

    /// <summary>
    /// Gets the THREAD whose Run activation <see cref="SiteOwner"/> numbers: activation numbers are unique
    /// only within a thread, and a panic can cross threads (range-over-func re-raises a seq's panic on the
    /// ranging goroutine). runtime's captureCallers requires both to match.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal object? SiteOwnerThread { get; set; }

    /// <summary>
    /// Gets whether this panic's site ends at a Run because the deferred delegate that Run invoked IS the
    /// frame that caught the panic first, re-raised straight to it (checked by the popped delegate's own
    /// method, never inferred from missing stack frames).
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool SiteIsTheDeferredCall { get; set; }

    /// <summary>
    /// The deferred call <see cref="GoFrame.Run"/> last invoked while running this panic: the one function that may
    /// recover it (see <see cref="GoFrame.IsTheDeferredCall"/>).
    /// </summary>
    internal object? DeferredCall { get; set; }

    /// <summary>
    /// Gets whether a converter-emitted method-expression WRAPPER raised this panic itself, on a nil
    /// receiver (builtin.wrapperRecv / builtin.panicwrapRecv). It is the emitter's marker that the
    /// wrapper's frame is the panic site: runtime's captureCallers keeps a wrapper frame only then,
    /// because Go keeps one only when its callee is the panic machinery.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool RaisedByWrapper { get; init; }

    /// <summary>
    /// Gets whether this panic unwound through a range-over-func loop that stopped early: the loop BODY's
    /// frame (Go's rangefunc closure) and seq's lie between the site and the ranging function, and are
    /// not modelled, so runtime's captureCallers splices nothing for it.
    /// </summary>
    [DebuggerBrowsable(DebuggerBrowsableState.Never)]
    internal bool CrossedRangeFunc { get; set; }

    // The panic this thread's catches adopted last (CaptureThrowSite): the one a range-over-func loop's
    // early stop is unwinding for, when it is unwinding for one. Read only on that path.
    [ThreadStatic] private static PanicException? t_lastAdopted;

    // A range-over-func loop stopped early. If it stopped for a panic, the filters already adopted it
    // (first pass) before the loop's Dispose runs (second pass), so the last adopted panic is it; a break
    // marks an older panic instead, which only refuses that panic's splices (the safe direction).
    internal static void MarkLastAdoptedCrossedRangeFunc()
    {
        if (t_lastAdopted is { } panic)
            panic.CrossedRangeFunc = true;
    }

    // The panic of a loop body whose loop caught it first (RangeFuncLoop): it is not adopted yet, and a mapped .NET
    // exception becomes a new panic at each adoption, so the next one on this thread takes the mark.
    [ThreadStatic] private static bool t_nextCrossed;

    internal static void MarkNextAdoptedCrossedRangeFunc() => t_nextCrossed = true;

    internal static void ResetThread() => (t_lastAdopted, t_nextCrossed) = (null, false);

    // M:N: exchanges this thread's last adopted panic with a goroutine's saved one (Goroutine.Mount / Unmount).
    internal static void SwapMounted(ref PanicException? saved) => (saved, t_lastAdopted) = (t_lastAdopted, saved);

    // Snapshot the throw site the first time this panic is caught. `thrown` is the exception that
    // actually travelled: for a mapped .NET runtime error (nil deref, divide by zero) THIS instance
    // was synthesized by RuntimeErrorPanic and was never thrown, so only the original carries frames.
    // One capture serves both properties: the first catch is the panic's own site, and PanicTrace
    // takes the same snapshot unless a re-panic's inheritance has already set it.
    internal void CaptureThrowSite(Exception thrown)
    {
        Catches++;
        t_lastAdopted = this;

        if (t_nextCrossed)
        {
            CrossedRangeFunc = true;
            t_nextCrossed = false;
        }

        if (SiteTrace is not null)
        {
            m_reRaise = ReRaisedBy != 0 ? new StackTrace(thrown, fNeedFileInfo: false) : null;
            return;
        }

        SiteTrace = new StackTrace(thrown, fNeedFileInfo: false);
        PanicTrace ??= SiteTrace;
    }

    // Adopt the origin of the panic being handled when this one is raised from a deferred call —
    // Go's traceback there still shows the original panic's frames. Deliberately UNCONDITIONAL,
    // overriding CaptureThrowSite's first-adoption snapshot: the drain's own IsPanic filter adopts
    // the new panic (at the deferred call's site) before the drain can express the inheritance, and
    // an explicit re-panic inheritance is the stronger semantic at this method's one call site.
    internal void InheritThrowSite(PanicException origin)
    {
        PanicTrace = origin.PanicTrace ?? PanicTrace;
    }
}

/// <summary>
/// The runtime frames between <c>runtime.gopanic</c> and a panic's site in Go's traceback: a hardware
/// fault reaches gopanic through <c>sigpanic</c> and <c>panicmem</c>, an integer divide through
/// <c>panicdivide</c>, and an explicit <c>panic(v)</c> directly.
/// </summary>
internal enum PanicFaultKind
{
    /// <summary>The default: a panic raised through a runtime frame that is not modelled (typehash, efaceeq, growslice, ...).</summary>
    Unmodelled,

    /// <summary>An explicit <c>panic(v)</c> (builtin.panic): no runtime frame between gopanic and the site.</summary>
    Explicit,

    /// <summary>A nil dereference: sigpanic and panicmem.</summary>
    Memory,

    /// <summary>An integer divide by zero: panicdivide.</summary>
    Divide,

    /// <summary>A value method called through a nil *T by Go's autogenerated `(*T).M` wrapper: panicwrap.</summary>
    Panicwrap,

    /// <summary>An index, a slice bound or a slice-to-array conversion out of range: panicBounds and panicBounds64.</summary>
    Bounds,

    /// <summary>A negative shift amount: panicshift.</summary>
    Shift,

    /// <summary>A failed assertion of an empty interface to a concrete type: panicdottypeE.</summary>
    AssertEmpty,

    /// <summary>A failed assertion of an interface with methods to a concrete type: panicdottypeI and panicdottypeE.</summary>
    AssertMethods,

    /// <summary>A failed assertion to an interface: typeAssert and getitab.</summary>
    AssertInterface,

    /// <summary>An assertion of a nil interface to an interface: panicnildottype.</summary>
    AssertNil,

    /// <summary>A write to a nil map through the general path: mapassign.</summary>
    MapAssign,

    /// <summary>A write to a nil map keyed by a four-byte integer: mapassign_fast32.</summary>
    MapAssignFast32,

    /// <summary>A write to a nil map keyed by an eight-byte integer: mapassign_fast64.</summary>
    MapAssignFast64,

    /// <summary>A write to a nil map keyed by a pointer or a channel: mapassign_fast64ptr.</summary>
    MapAssignFast64Ptr,

    /// <summary>A write to a nil map keyed by a string: mapassign_faststr.</summary>
    MapAssignFastStr,

    /// <summary>A close of a nil channel: closechan.</summary>
    CloseNil,

    /// <summary>A close of a closed channel: closechan.</summary>
    CloseClosed,

    /// <summary>A send on a closed channel: chansend1 and chansend.</summary>
    Send,

    /// <summary>A send that waited as its channel was closed: chansend1 and chansend.</summary>
    SendWoken,

    /// <summary>A select of one send and a default, on a closed channel: selectnbsend and chansend.</summary>
    SelectOneSend,

    /// <summary>Any other select that sends on a closed channel: selectgo.</summary>
    Select,

    /// <summary>A make with a length out of range: makeslice and panicmakeslicelen.</summary>
    MakeSliceLen,

    /// <summary>A make with a capacity out of range: makeslice and panicmakeslicecap.</summary>
    MakeSliceCap,

    /// <summary>A make of a channel with a size out of range: makechan.</summary>
    MakeChan
}
