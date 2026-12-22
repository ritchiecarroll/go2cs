// GoFrame.Mounted.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// GoFrame.Mounted.cs - M:N scheduler, experimental and opt-in (GoTwins=true + GO2CS_MN=1); inert otherwise.
//
// GoFrame's share of Goroutine.Mount / Unmount. It sits in its own file so that no line of GoFrame.cs
// moves under the documents that cite it.

namespace go;

public partial struct GoFrame
{
    // Exchanges this thread's activation counter, token and refusal with a goroutine's saved ones.
    internal static void SwapMounted(ref long activation, ref object? token, ref bool refused)
    {
        (activation, t_lastActivation) = (t_lastActivation, activation);
        (token, t_threadToken) = (t_threadToken, token);
        (refused, t_splicesRefused) = (t_splicesRefused, refused);
    }
}
