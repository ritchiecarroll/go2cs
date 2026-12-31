// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.time;

using sync = sync_package;
using time = time_package;

partial class rate_package {

partial struct Sometimes {
    public nint First;
    public nint Every;
    public time.Duration Interval;
    internal sync.Mutex mu;
    internal nint count;
    internal time.Time last;
}

internal static void Do⁔(/*this*/ ж<Sometimes> Ꮡs, Action f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    /* defer s.mu.Unlock() */ ᒐd1 = true;
    if (s.count == 0 || (s.First > 0 && s.count < s.First) || (s.Every > 0 && rem(s.count, s.Every) == 0) || (s.Interval > 0 && time.Since(s.last) >= s.Interval)) {
        f();
        if (s.Interval > 0) {
            s.last = time.Now();
        }
    }
    s.count++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡs.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

} // end rate_package
