// livestack_impl.cs - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

// The stack as captureCallers reads it: the top first, and the rest only when the walk gets there.
//
// Go's runtime.Callers stops when its buffer is full, so runtime.Caller(1) costs the same at any depth. .NET's StackTrace always
// takes the whole stack. A log line that asks for its caller took 13 microseconds 50 calls deep and 650 at 4,000, where the top of
// the stack takes two (.NET 10.0.15, linux/amd64).
//
// .NET fills a StackTrace through an internal class whose field iFrameCount bounds the walk; StackTrace leaves it at zero, for no
// bound. This file sets it, and makes the StackFrames with the constructor StackTrace uses, so that a frame read here is the frame
// StackTrace has. The bound grows when the walk needs more.
//
// That class is not public. A .NET that lacks one of its members, a program published with Native AOT (which has no such class) and
// a process started with GO2CS_WHOLE_STACK=1 take the whole StackTrace, as all of them once did: slower, with the same frames.
// GolibTests' LiveStackTests names a .NET that no longer has the members, and compares the two ways frame by frame.

using System;
using System.Diagnostics;
using System.Reflection;
using System.Runtime.CompilerServices;

[module: go.GoManualConversion]

namespace go;

partial class runtime_package
{
    private sealed class LiveStack
    {
        private const string HelperType = "System.Diagnostics.StackFrameHelper, System.Private.CoreLib";

        // The frames a walk starts with beyond those it was asked for: the callers' own, adapters and forwarders.
        private const int Spare = 12;

        // A walk that needs more than this many takes the rest of the stack at once.
        private const int LargestBound = 1024;

        private object? m_helper;
        private int m_first;
        private int m_bound;
        private StackFrame?[] m_frames;

        // The whole stack.
        public LiveStack(StackFrame[] frames) => m_frames = frames;

        private LiveStack(object helper, int first, int bound)
        {
            m_helper = helper;
            m_first = first;
            m_bound = bound;
            m_frames = new StackFrame?[NumberOfFrames(helper) - first];
        }

        // The top of the calling goroutine's stack, whose first frame is captureCallers' own, or null when the whole is to be taken: in a
        // process that always does, and for a walk that wants more than LargestBound, which would pay for both.
        // wanted: the frames the walk is to skip and to return.
        public static LiveStack? Top(nint wanted)
        {
            if (wanted > LargestBound || !ReadsTheTop)
                return null;

            int bound = (int)wanted + Spare;

            return Capture(bound) is { } helper && FirstOf(helper) is >= 0 and int first ? new LiveStack(helper, first, bound) : null;
        }

        // Whether the stack has a frame i, reading on when it was not read that far.
        public bool Has(int i)
        {
            while (i >= m_frames.Length)
            {
                // No helper: the whole stack was given. No bound: the helper has it all.
                if (m_helper is null || m_bound == 0 || NumberOfFrames(m_helper) < m_bound)
                    return false;

                int bound = m_bound >= LargestBound ? 0 : m_bound * 4;
                object helper = Capture(bound);

                // The calls between captureCallers and here are not those of the first capture, so its frame is looked for again.
                // The frames beneath it have not moved.
                m_first = FirstOf(helper) is >= 0 and int first ? first : throw new UnreachableException("captureCallers is not on its own stack");
                m_helper = helper;
                m_bound = bound;
                Array.Resize(ref m_frames, NumberOfFrames(helper) - m_first);
            }

            return true;
        }

        public StackFrame this[int i] => m_frames[i] ??= NewFrame(m_helper!, m_first + i, needFileInfo: false);

        // The switch. GolibTests sets it (GoCallersReadTheWholeStack).
        internal static bool s_whole = Environment.GetEnvironmentVariable("GO2CS_WHOLE_STACK") == "1";

        // Native AOT compiles no method at run time, and has neither the class nor its members: the compiler drops what this guards.
        private static bool ReadsTheTop => RuntimeFeature.IsDynamicCodeSupported && !s_whole && Missing is null;

        // What this .NET does not have, in its own words, or null when it has all.
        internal static readonly string? Missing = WhatIsMissing();

        [MethodImpl(MethodImplOptions.NoInlining)]
        private static string? WhatIsMissing()
        {
            if (!RuntimeFeature.IsDynamicCodeSupported)
                return "Native AOT has no System.Diagnostics.StackFrameHelper";

            try
            {
                // One frame is asked for and there are more, so a .NET that does not heed the bound is found here too.
                object helper = Capture(1);
                int count = NumberOfFrames(helper);

                if (count != 1)
                    return $"System.Diagnostics.StackFrameHelper.iFrameCount: 1 frame was asked for, {count} came";

                return NewFrame(helper, 0, needFileInfo: false).GetMethod() is null ? "System.Diagnostics.StackFrame has no method" : null;
            }
            catch (Exception e) when (e is MissingMemberException or TypeLoadException or BadImageFormatException or NotSupportedException)
            {
                return e.Message;
            }
        }

        private static object Capture(int bound)
        {
            object helper = NewHelper();
            FrameCount(helper) = bound;
            Fill(helper, needFileInfo: false, null);
            return helper;
        }

        private static readonly RuntimeMethodHandle s_captureCallers =
            typeof(runtime_package).GetMethod(nameof(captureCallers), BindingFlags.NonPublic | BindingFlags.Static)!.MethodHandle;

        // The index of captureCallers' frame, or -1. It is NoInlining and is on this stack, beneath the calls of this class.
        private static int FirstOf(object helper)
        {
            int count = NumberOfFrames(helper);

            for (int i = 0; i < count; i++)
            {
                if (NewFrame(helper, i, needFileInfo: false).GetMethod() is { } method && method.MethodHandle == s_captureCallers)
                    return i;
            }

            return -1;
        }

        private static int NumberOfFrames(object helper) => FrameCount(helper);

        [UnsafeAccessor(UnsafeAccessorKind.Constructor)]
        [return: UnsafeAccessorType(HelperType)]
        private static extern object NewHelper();

        // Before the walk the most frames it may take, zero for all; after it the frames it took.
        [UnsafeAccessor(UnsafeAccessorKind.Field, Name = "iFrameCount")]
        private static extern ref int FrameCount([UnsafeAccessorType(HelperType)] object helper);

        [UnsafeAccessor(UnsafeAccessorKind.Method, Name = "InitializeSourceInfo")]
        private static extern void Fill([UnsafeAccessorType(HelperType)] object helper, bool needFileInfo, Exception? e);

        [UnsafeAccessor(UnsafeAccessorKind.Constructor)]
        private static extern StackFrame NewFrame([UnsafeAccessorType(HelperType)] object helper, int index, bool needFileInfo);
    }

    // TEST SEAMS (GolibTests is outside runtime's InternalsVisibleTo grant): what LiveStack misses in this .NET, null when nothing,
    // and its switch, which answers what it was.
    public static string? GoCallersTopOfStackMissing() => LiveStack.Missing;

    public static bool GoCallersReadTheWholeStack(bool whole)
    {
        bool was = LiveStack.s_whole;
        LiveStack.s_whole = whole;
        return was;
    }
}
