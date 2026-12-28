// GoLayoutFacts.Shared.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Reflection;
using System.Runtime.InteropServices;

namespace go.golib;

/// <summary>
/// The walk of <see cref="GoLayoutFacts{T}"/>, here so that it is compiled once (GenericSharedCodeTests).
/// </summary>
internal static class GoLayoutFacts
{
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    internal static bool Diverges(Type type, int depth)
    {
        if (depth > 16 || !type.IsValueType || type.IsPrimitive || type.IsEnum || type.IsPointer)
            return false;

        FieldInfo[] fields = type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);

        // A wholly zero-size struct: Go's stride is 0, C#'s is at least 1.
        if (GoZeroSizeFacts.Classify(type))
            return true;

        bool explicitLayout = type.StructLayoutAttribute?.Value == LayoutKind.Explicit;

        foreach (FieldInfo field in fields)
        {
            // A zero-size field under the arc's explicit layout takes no Go bytes; without it, it takes one.
            if (GoZeroSizeFacts.Classify(field.FieldType))
            {
                if (!explicitLayout)
                    return true;

                continue;
            }

            if (Diverges(field.FieldType, depth + 1))
                return true;
        }

        return false;
    }
}
