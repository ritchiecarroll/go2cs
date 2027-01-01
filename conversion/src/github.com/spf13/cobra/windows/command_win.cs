// Copyright 2013-2023 The Cobra Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Converted from Go source: "command_win.go" in module github.com/spf13/cobra@v1.10.2.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.github.com.spf13;

using fmt = fmt_package;
using os = os_package;
using time = time_package;
using mousetrap = go.github.com.inconshreveable.mousetrap_package;
using go.github.com.inconshreveable;

partial class cobra_package {

internal static Action<ж<Command>> preExecHookFn;
internal static void initᴛpreExecHookFn() { preExecHookFn = preExecHook; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object pressReturnToContinueˢ = (@string)"Press return to continue..."u8;

internal static void preExecHook(ж<Command> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (MousetrapHelpText != ""u8 && mousetrap.StartedByExplorer()) {
        c.Print(MousetrapHelpText);
        if (MousetrapDisplayDuration > 0) {
            time.Sleep(MousetrapDisplayDuration);
        } else {
            c.Println(pressReturnToContinueˢ);
            fmt.Scanln();
        }
        os.Exit(1);
    }
}

} // end cobra_package
