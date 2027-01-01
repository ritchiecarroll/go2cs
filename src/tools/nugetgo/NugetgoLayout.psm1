# NugetgoLayout.psm1 - Gbtc
# Copyright (c) 2026 The go2cs Authors. All rights reserved.
#
# SPDX-License-Identifier: AGPL-3.0-only
# Use of this source code is governed by the GNU Affero General Public License
# version 3 only, which can be found in the LICENSE file.

# THE SOURCE OF A MODULE THAT DIFFERS BY SYSTEM (owner's find, 2026-12-29; COORD's J614).
#
# A -recurse conversion emits one target, and a conversion repository held that one: mousetrap-cs had trap_others.cs, which does
# nothing, and no trap_windows.cs, so a build of it on Windows compiled the wrong file with no message. The package was right: the
# pack converts and builds every flavor (NugetgoFlavors.psm1). This module joins those conversions into one tree, in the layout of the
# converted standard library (docs/phase4/DESIGN-multiplatform-corpus.md):
#
#   * a file that every flavor has with the same bytes stays where it is;
#   * any other goes into a folder beside it: <goos>/ when the flavors of that system agree, else <goos>-<goarch>/. What differs is
#     read from the converted C#, never from Go's file lists: runtime.GOOS and runtime.GOARCH are constants, so go-sql-driver/mysql's
#     const.go is one file for every target and five different const.cs;
#   * the project of such a package names its files one by one, in the order of their names, whatever folder each is in. That is the order
#     Go gives a package's init functions, and C# runs them in the order it compiles the files: a wildcard for the folders would run
#     those of one system after all others. A reference or a digest that some targets have alone gets a condition;
#   * the root Directory.Build.props says the target: the machine's own, or -p:GoTargetOS= with -p:GoTargetArch=.
#
# A package that only some flavors have (mousetrap under cobra's pkg/) is joined from those that have it.

# Without -Force, which would take the module away from a caller that has it.
Import-Module (Join-Path $PSScriptRoot 'NugetgoFlavors.psm1')

# .git too: .NET writes the commit of a clone into an assembly it builds there.
$script:SkippedFolders = @('bin', 'obj', '.artifacts', 'Generated', '.git')
$script:Utf8 = [System.Text.UTF8Encoding]::new($false)

# Every file under a folder that a repository carries, by its path from there, with '/'.
function Get-NugetgoSourceFiles([Parameter(Mandatory)][string]$Root, [switch]$OnePackage) {
    $files = [ordered]@{}
    if (-not (Test-Path -LiteralPath $Root -PathType Container)) { return $files }
    $Root = (Resolve-Path -LiteralPath $Root).Path
    $todo = [System.Collections.Generic.Stack[string]]::new(); $todo.Push($Root)
    while ($todo.Count) {
        foreach ($item in Get-ChildItem -LiteralPath $todo.Pop() -Force) {
            if (-not $item.PSIsContainer) { $files[[System.IO.Path]::GetRelativePath($Root, $item.FullName).Replace('\', '/')] = $item.FullName }
            elseif (-not $OnePackage -and $script:SkippedFolders -cnotcontains $item.Name) { $todo.Push($item.FullName) }
        }
    }
    $files
}

# The folder names that stand for a set of flavors: 'linux' for all of that system's, 'linux-arm64' for one of them.
function Get-NugetgoFlavorKeys([Parameter(Mandatory)][string[]]$Flavors, [Parameter(Mandatory)][string[]]$All) {
    foreach ($goos in @($All | ForEach-Object { ($_ -split '/')[0] } | Select-Object -Unique)) {
        $of = @($All | Where-Object { $_.StartsWith("$goos/") }); $have = @($of | Where-Object { $Flavors -ccontains $_ })
        if ($have.Count -and $have.Count -eq $of.Count) { $goos } else { $have | ForEach-Object { $_ -replace '/', '-' } }
    }
}

function Get-KeyCondition([string]$Key) {
    if ($Key.Contains('-')) { "'`$(GoTargetOS)-`$(GoTargetArch)' == '$Key'" } else { "'`$(GoTargetOS)' == '$Key'" }
}

# The flavors grouped by a value they have, as an ordered value -> flavors.
function Group-Flavors($Values) {
    $groups = [System.Collections.Specialized.OrderedDictionary]::new([StringComparer]::Ordinal)
    foreach ($flavor in $Values.Keys) {
        if (-not $groups.Contains($Values[$flavor])) { $groups[$Values[$flavor]] = [System.Collections.Generic.List[string]]::new() }
        $groups[$Values[$flavor]].Add($flavor)
    }
    $groups
}

# One text of a file whose flavors differ only in lines that match -Varying: the other lines, and each varying line once with the
# flavors that have it. Refuses anything else.
function Split-FlavorLines([string]$Name, $Texts, [string]$Varying) {
    $rest = $null; $lines = [System.Collections.Specialized.OrderedDictionary]::new([StringComparer]::Ordinal)
    foreach ($flavor in $Texts.Keys) {
        $all = @($Texts[$flavor] -split "`r?`n")
        $other = ($all | Where-Object { $_ -notmatch $Varying }) -join "`n"
        if ($null -eq $rest) { $rest = $other; $first = $flavor }
        elseif ($rest -cne $other) { throw "$Name differs between $first and $flavor in more than its references and its input digest: the layout does not know how to join it" }
        foreach ($line in $all | Where-Object { $_ -match $Varying }) {
            if (-not $lines.Contains($line)) { $lines[$line] = [System.Collections.Generic.List[string]]::new() }
            $lines[$line].Add($flavor)
        }
    }
    $lines
}

# The one project of a package. -Files: each .cs file's name -> the folders it is in, '' for the package's own; none when only its
# references vary.
function Join-NugetgoProject {
    param([Parameter(Mandatory)][string]$Name, [Parameter(Mandatory)]$Texts, $Files)
    $flavors = @($Texts.Keys)
    # A package whose tests are for some systems alone (x/sys/unix has none on Windows) opens its internals to them there alone.
    $open = [regex]'(?s)  <!-- Same-package Go tests run in a separate assembly.*?</ItemGroup>\r?\n\r?\n'
    $block = @($Texts.Values | ForEach-Object { $open.Match($_) } | Where-Object { $_.Success })
    if ($block.Count -and $block.Count -ne $flavors.Count) {
        $with = @($flavors | Where-Object { $open.IsMatch($Texts[$_]) })
        $condition = @(Get-NugetgoFlavorKeys $with $flavors | ForEach-Object { Get-KeyCondition $_ }) -join ' or '
        $one = $block[0].Value.Replace('<ItemGroup>', "<ItemGroup Condition=`"$condition`">")
        $all = [ordered]@{}
        foreach ($flavor in $flavors) { $text = $open.Replace([string]$Texts[$flavor], ''); $at = [regex]::Match($text, '</PropertyGroup>\r?\n(\r?\n)?'); $all[$flavor] = $text.Insert($at.Index + $at.Length, $one) }
        $Texts = $all
    }
    $lines = Split-FlavorLines $Name $Texts '^\s*<((Package|Project)Reference Include=|GoInputDigest>|_Parameter1>path&#9;)'
    $text = [string]$Texts[$flavors[0]]; $newline = if ($text.Contains("`r`n")) { "`r`n" } else { "`n" }
    $out = [System.Collections.Generic.List[string]]::new(); $digests = $information = $false; $placed = $false
    foreach ($line in $text -split "`r?`n") {
        if ($line -match '^(?<in>\s*)<GoInputDigest>') {
            # Each target's own conversion has its own digest: the project names the one of the target it is built for.
            if (-not $digests) {
                foreach ($each in @($lines.Keys | Where-Object { $_ -match '<GoInputDigest>' })) {
                    foreach ($key in Get-NugetgoFlavorKeys $lines[$each].ToArray() $flavors) { $out.Add($each.Replace('<GoInputDigest>', "<GoInputDigest Condition=`"$(Get-KeyCondition $key)`">")) }
                }
                $digests = $true
            }
            continue
        }
        if ($line -match '^\s*<_Parameter1>path&#9;' -and $lines[$line].Count -ne $flavors.Count) {
            # The build information of a command lists the modules it is linked from, and one system can need another module.
            if (-not $information) {
                foreach ($each in @($lines.Keys | Where-Object { $_ -match '^\s*<_Parameter1>path&#9;' })) {
                    foreach ($key in Get-NugetgoFlavorKeys $lines[$each].ToArray() $flavors) { $out.Add($each.Replace('<_Parameter1>', "<_Parameter1 Condition=`"$(Get-KeyCondition $key)`">")) }
                }
                $information = $true
            }
            continue
        }
        if ($lines.Contains($line) -and $lines[$line].Count -ne $flavors.Count) { continue }
        if ($Files -and $line -match '^(?<in>\s*)<Compile Include="package_info\.cs"') {
            $out.Add($line)
            foreach ($folder in '$(GoTargetOS)', '$(GoTargetOS)-$(GoTargetArch)') { $out.Add("$($Matches['in'])<Compile Include=`"$folder/package_info.cs`" Condition=`"Exists('$folder/package_info.cs')`" />") }
            continue
        }
        if ($Files -and $line -match '^(?<in>\s*)<Compile Include="\*\.cs" Exclude="package_info\.cs"') {
            $in = $Matches['in']; $placed = $true
            $out.Add("$in<!-- The files that differ by system are in a folder for each: windows/, linux/, darwin/, or, where one system's")
            $out.Add("$in     processors differ too, linux-arm64/ and so on. The target's are compiled, and no others. They are named one by")
            $out.Add("$in     one because their order counts: it is the order in which the package's init functions run, as in Go. -->")
            foreach ($file in $Files.Keys) {
                if ($file -ceq 'package_info.cs') { continue }
                if ($Files[$file] -ccontains '') { $out.Add("$in<Compile Include=`"$file`" />"); continue }
                foreach ($folder in @($Files[$file] | ForEach-Object { if ($_.Contains('-')) { '$(GoTargetOS)-$(GoTargetArch)' } else { '$(GoTargetOS)' } } | Select-Object -Unique)) {
                    $out.Add("$in<Compile Include=`"$folder/$file`" Condition=`"Exists('$folder/$file')`" />")
                }
            }
            continue
        }
        if ($line -ceq '</Project>') {
            $byKey = [ordered]@{}
            foreach ($each in @($lines.Keys | Where-Object { $_ -match 'Reference Include=' -and $lines[$_].Count -ne $flavors.Count })) {
                foreach ($key in Get-NugetgoFlavorKeys $lines[$each].ToArray() $flavors) { if (-not $byKey.Contains($key)) { $byKey[$key] = @() }; $byKey[$key] += $each }
            }
            foreach ($key in $byKey.Keys) {
                $out.Add("  <!-- What this package imports on $key alone. -->"); $out.Add("  <ItemGroup Condition=`"$(Get-KeyCondition $key)`">")
                $byKey[$key] | ForEach-Object { $out.Add($_) }
                $out.Add('  </ItemGroup>'); $out.Add('')
            }
        }
        $out.Add($line)
    }
    if ($Files -and -not $placed) { throw "${Name}: no line compiles *.cs, so there is no place for its files" }
    $out -join $newline
}

# A solution lists the projects of a build: every flavor's.
function Join-NugetgoSolution([string]$Name, $Texts) {
    $flavors = @($Texts.Keys)
    # Its folders, each with every flavor's projects: a system that imports nothing from outside the module has no /pkg/ (go-isatty on Windows).
    $folder = [regex]'(?ms)^  <Folder Name="(?<name>[^"]+)">\r?\n(?<body>.*?)^  </Folder>\r?\n'
    if (@($Texts.Values | Where-Object { $folder.IsMatch($_) }).Count) {
        $rest = @($Texts.Values | ForEach-Object { $folder.Replace($_, '') } | Select-Object -Unique)
        if ($rest.Count -ne 1) { throw "$Name differs between its systems in more than the projects of its folders: the layout does not know how to join it" }
        $newline = if ($rest[0].Contains("`r`n")) { "`r`n" } else { "`n" }
        $folders = [ordered]@{}
        foreach ($text in $Texts.Values) { foreach ($match in $folder.Matches($text)) {
            $named = $match.Groups['name'].Value; if (-not $folders.Contains($named)) { $folders[$named] = [System.Collections.Generic.List[string]]::new() }
            foreach ($line in @($match.Groups['body'].Value -split "`r?`n" | Where-Object { $_ })) { if (-not $folders[$named].Contains($line)) { $folders[$named].Add($line) } }
        } }
        $all = @($folders.Keys | ForEach-Object { "  <Folder Name=`"$_`">"; $folders[$_]; '  </Folder>' }) -join $newline
        return $rest[0].Insert($rest[0].LastIndexOf('</Solution>'), "$all$newline")
    }
    $varying = '^\s*<Project Path='
    $lines = Split-FlavorLines $Name $Texts $varying
    $text = [string]$Texts[$flavors[0]]; $newline = if ($text.Contains("`r`n")) { "`r`n" } else { "`n" }
    $all = @($text -split "`r?`n"); $last = -1
    for ($i = 0; $i -lt $all.Count; $i++) { if ($all[$i] -match $varying) { $last = $i } }
    $more = @($lines.Keys | Where-Object { $all -cnotcontains $_ })
    (@($all[0..$last]) + $more + @($all[($last + 1)..($all.Count - 1)])) -join $newline
}

# The .editorconfig that go2cs writes beside a project (src/go2cs/warningEntries.go): a section for each C# file in which a warning is off.
# -Texts: flavor -> text. -PlaceOf: the flavor and a file's name -> the file's path from there in the joined tree.
function Join-NugetgoWarningEntries($Texts, [scriptblock]$PlaceOf) {
    $head = $null; $sections = [ordered]@{}
    foreach ($flavor in $Texts.Keys) {
        $parts = @([regex]::Split($Texts[$flavor].Replace("`r`n", "`n"), '(?m)^(?=\[)')); if ($null -eq $head) { $head = $parts[0].TrimEnd() }
        foreach ($part in @($parts | Select-Object -Skip 1)) {
            $lines = @($part.TrimEnd() -split "`n")
            if ($lines[0] -notmatch '^\[/(?<file>[^/\]]+\.cs)\]$') { throw ".editorconfig has the section $($lines[0]), which names no C# file beside it: the layout does not know how to join it" }
            $at = "[/$(& $PlaceOf $flavor $Matches['file'])]"
            if (-not $sections.Contains($at)) { $sections[$at] = [System.Collections.Generic.List[string]]::new() }
            foreach ($line in @($lines | Select-Object -Skip 1)) { if (-not $sections[$at].Contains($line)) { $sections[$at].Add($line) } }
        }
    }
    $newline = if (@($Texts.Values)[0].Contains("`r`n")) { "`r`n" } else { "`n" }
    ((@($head) + @($sections.Keys | Sort-Object | ForEach-Object { "$_`n$($sections[$_] -join "`n")" })) -join "`n`n").Replace("`n", $newline) + $newline
}

# The joined tree of one folder of each flavor's conversion, as path -> bytes. -Folders: flavor ('goos/goarch') -> the folder, in the
# order of the release's RID map. A flavor whose conversion has no such folder is left out by the caller.
function Join-NugetgoFlavorTrees {
    # -OnePackage: the files of the folder itself, without the packages below it.
    param([Parameter(Mandatory)]$Folders, [switch]$OnePackage)
    $trees = [ordered]@{}; foreach ($flavor in $Folders.Keys) { $trees[$flavor] = Get-NugetgoSourceFiles $Folders[$flavor] -OnePackage:$OnePackage }
    $folderOf = { param($path) if ($path.Contains('/')) { $path.Substring(0, $path.LastIndexOf('/')) } else { '' } }
    $packages = @{}   # folder -> the flavors with a project in it
    foreach ($flavor in $trees.Keys) { foreach ($path in $trees[$flavor].Keys) { if ($path.EndsWith('.csproj')) { $at = & $folderOf $path; if (-not $packages[$at]) { $packages[$at] = @() }; $packages[$at] += $flavor } } }

    $result = [ordered]@{}; $keysOf = @{}; $projects = [ordered]@{}; $entries = [ordered]@{}
    foreach ($path in @($trees.Values | ForEach-Object { $_.Keys } | Sort-Object -Unique -CaseSensitive)) {
        $at = & $folderOf $path; $leaf = $path.Substring($path.LastIndexOf('/') + 1)
        # go2cs puts its icons into the folder of a package that holds tests alone, and no project (xxhash's dynamic): nothing uses them.
        if (-not $packages[$at] -and $leaf -cin 'go2cs.ico', 'go2cs.png') { continue }
        # A folder that is no package, a command's Properties/, belongs to the nearest one above it: where that is for some systems alone, so is this.
        $near = $at; while (-not $packages[$near] -and $near) { $near = & $folderOf $near }
        $all = if ($packages[$near]) { @($packages[$near]) } else { @($trees.Keys) }
        $bytes = [ordered]@{}; $same = [ordered]@{}
        foreach ($flavor in $trees.Keys) {
            if (-not $trees[$flavor].Contains($path)) { continue }
            $bytes[$flavor] = [System.IO.File]::ReadAllBytes($trees[$flavor][$path]); $same[$flavor] = [Convert]::ToHexString([System.Security.Cryptography.SHA256]::HashData($bytes[$flavor]))
        }
        if ($leaf.EndsWith('.csproj')) { $projects[$path] = $bytes; continue }
        if ($leaf -ceq '.editorconfig') { $entries[$path] = $bytes; continue }
        $groups = Group-Flavors $same
        if ($groups.Count -eq 1 -and $bytes.Count -eq $all.Count) { $result[$path] = @($bytes.Values)[0]; continue }
        if ($leaf.EndsWith('.slnx')) {
            $texts = [ordered]@{}; foreach ($flavor in $bytes.Keys) { $texts[$flavor] = $script:Utf8.GetString($bytes[$flavor]) }
            $result[$path] = $script:Utf8.GetBytes((Join-NugetgoSolution $path $texts)); continue
        }
        if (-not $leaf.EndsWith('.cs')) { throw "$path differs by system, and it is no C#: the layout does not know how to join it" }
        # One system's flavors that agree share its folder; those that do not have one each.
        foreach ($goos in @($all | ForEach-Object { ($_ -split '/')[0] } | Select-Object -Unique)) {
            $of = @($all | Where-Object { $_.StartsWith("$goos/") }); $have = @($of | Where-Object { $bytes.Contains($_) })
            if (-not $have.Count) { continue }
            $agree = $have.Count -eq $of.Count -and @($have | ForEach-Object { $same[$_] } | Select-Object -Unique).Count -eq 1
            foreach ($flavor in $(if ($agree) { $have[0] } else { $have })) {
                $key = if ($agree) { $goos } else { $flavor -replace '/', '-' }
                $folder = if ($at) { "$at/$key" } else { $key }
                if ($packages[$folder]) { throw "$path differs by system, and $folder is a package of the module: its files would be compiled into two" }
                $result["$folder/$leaf"] = $bytes[$flavor]; $keysOf[$at] = @(@($keysOf[$at]) + $key | Where-Object { $_ } | Select-Object -Unique)
            }
        }
    }
    foreach ($path in $entries.Keys) {
        $own = if (& $folderOf $path) { "$(& $folderOf $path)/" } else { '' }
        $placeOf = { param($flavor, $file)
            foreach ($place in $file, "$(($flavor -split '/')[0])/$file", "$($flavor -replace '/', '-')/$file") { if ($result.Contains("$own$place")) { return $place } }
            throw "$path names $file, which $flavor does not have"
        }
        $texts = [ordered]@{}; foreach ($flavor in $entries[$path].Keys) { $texts[$flavor] = $script:Utf8.GetString($entries[$path][$flavor]) }
        $result[$path] = $script:Utf8.GetBytes((Join-NugetgoWarningEntries $texts $placeOf))
    }
    foreach ($path in $projects.Keys) {
        $at = & $folderOf $path; $files = $null
        if ($keysOf[$at]) {
            $files = [System.Collections.Generic.SortedDictionary[string, string[]]]::new([StringComparer]::Ordinal); $own = if ($at) { "$at/" } else { '' }
            foreach ($file in $result.Keys) {
                if (-not $file.EndsWith('.cs') -or -not $file.StartsWith($own, [StringComparison]::Ordinal)) { continue }
                $parts = $file.Substring($own.Length) -split '/'
                if ($parts.Count -eq 1) { $files[$parts[0]] = @('') }
                elseif ($parts.Count -eq 2 -and $keysOf[$at] -ccontains $parts[0]) { $files[$parts[1]] = @(@($files[$parts[1]]) + $parts[0] | Where-Object { $_ }) }
            }
        }
        $texts = [ordered]@{}; foreach ($flavor in $projects[$path].Keys) { $texts[$flavor] = $script:Utf8.GetString($projects[$path][$flavor]) }
        # A project that differs in its digest alone compiles the same files everywhere: it stays as the first conversion wrote it.
        $plain = @($texts.Values | ForEach-Object { $_ -replace '<GoInputDigest>[^<]*</GoInputDigest>' } | Select-Object -Unique)
        $result[$path] = if (-not $files -and $plain.Count -eq 1) { @($projects[$path].Values)[0] } else { $script:Utf8.GetBytes((Join-NugetgoProject -Name $path -Texts $texts -Files $files)) }
    }
    [pscustomobject]@{ Files = $result; Folders = $keysOf }
}

# The root Directory.Build.props of a repository whose source differs by system: the target is the machine's, and the go.* packages
# are read for the same one. Output is kept apart by target, so that a second target's build never takes the first one's.
function Set-NugetgoTargetProps([Parameter(Mandatory)][string]$Text) {
    $newline = if ($Text.Contains("`r`n")) { "`r`n" } else { "`n" }
    $Text = $Text.Replace("`r`n", "`n")
    $surface = [regex]'(?s)  <!-- The compile surface of the go\.\* packages:.*?</PropertyGroup>\n'
    $artifacts = '<Go2csArtifactsRoot>$(MSBuildThisFileDirectory).artifacts\</Go2csArtifactsRoot>'
    if (-not $surface.IsMatch($Text) -or -not $Text.Contains($artifacts)) { throw 'the root Directory.Build.props is not the one go2cs -recurse writes: the target has no place in it' }
    $target = @'
  <!-- The system this tree is built for: the files under windows/, linux/ and darwin/ are that system's own. By default it is the one of
       the machine that builds. For another, set both on the command line, so that every project gets them:
       -p:GoTargetOS=linux -p:GoTargetArch=arm64. A publish with -r needs them too: .NET does not hand -r on to referenced projects. -->
  <PropertyGroup Condition="'$(GoTargetOS)' == ''">
    <GoTargetOS>linux</GoTargetOS>
    <GoTargetOS Condition="$([MSBuild]::IsOSPlatform('Windows'))">windows</GoTargetOS>
    <GoTargetOS Condition="$([MSBuild]::IsOSPlatform('OSX'))">darwin</GoTargetOS>
    <!-- Windows has one build, for x64: the go.* packages have no other. -->
    <GoTargetArch Condition="'$(GoTargetArch)' == '' and '$(GoTargetOS)' != 'windows' and '$([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture)' == 'Arm64'">arm64</GoTargetArch>
  </PropertyGroup>
  <PropertyGroup>
    <GoTargetArch Condition="'$(GoTargetArch)' == ''">amd64</GoTargetArch>
  </PropertyGroup>

  <!-- The go.* packages are compiled against for the same system. -->
  <PropertyGroup Condition="'$(GoCompileRuntimeIdentifier)' == ''">
    <GoCompileRuntimeIdentifier Condition="'$(GoTargetOS)-$(GoTargetArch)' == 'windows-amd64'">win-x64</GoCompileRuntimeIdentifier>
    <GoCompileRuntimeIdentifier Condition="'$(GoTargetOS)-$(GoTargetArch)' == 'linux-amd64'">linux-x64</GoCompileRuntimeIdentifier>
    <GoCompileRuntimeIdentifier Condition="'$(GoTargetOS)-$(GoTargetArch)' == 'linux-arm64'">linux-arm64</GoCompileRuntimeIdentifier>
    <GoCompileRuntimeIdentifier Condition="'$(GoTargetOS)-$(GoTargetArch)' == 'darwin-amd64'">osx-x64</GoCompileRuntimeIdentifier>
    <GoCompileRuntimeIdentifier Condition="'$(GoTargetOS)-$(GoTargetArch)' == 'darwin-arm64'">osx-arm64</GoCompileRuntimeIdentifier>
  </PropertyGroup>
'@.Replace("`r`n", "`n")
    $Text = $surface.Replace($Text, '', 1).TrimEnd()
    $head = "<Project>`n`n  <!-- Generated by go2cs -recurse"
    if (-not $Text.StartsWith($head)) { throw 'the root Directory.Build.props does not start as go2cs -recurse writes it' }
    # The target comes first: the output folders are named after it.
    $Text = $Text.Insert($Text.IndexOf("`n", $head.Length) + 1, "`n$target`n")
    $Text.Replace($artifacts, '<Go2csArtifactsRoot>$(MSBuildThisFileDirectory).artifacts\$(GoTargetOS)-$(GoTargetArch)\</Go2csArtifactsRoot>').Replace("`n", $newline) + $newline
}

# The root Directory.Build.targets: a target the tree has no files for, and a -r of another system, stop the build.
function Set-NugetgoTargetTargets([Parameter(Mandatory)][string]$Text) {
    $newline = if ($Text.Contains("`r`n")) { "`r`n" } else { "`n" }
    $at = $Text.LastIndexOf('</Project>'); if ($at -lt 0) { throw 'the root Directory.Build.targets has no end' }
    $check = @'
  <!-- The files of windows/, linux/ and darwin/ are chosen by $(GoTargetOS) and $(GoTargetArch) (Directory.Build.props). -->
  <Target Name="NugetgoCheckTarget" BeforeTargets="PrepareForBuild;ResolvePackageAssets;CoreCompile">
    <Error Condition="!$([System.String]::Copy(' windows-amd64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 ').Contains(' $(GoTargetOS)-$(GoTargetArch) '))"
           Text="$(GoTargetOS)/$(GoTargetArch) is no target of this repository. It has windows/amd64, linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64." />
    <Error Condition="'$(RuntimeIdentifier)' != '' and '$(RuntimeIdentifier)' != '$(GoCompileRuntimeIdentifier)'"
           Text="-r $(RuntimeIdentifier) asks for another system than the one the files are chosen for, $(GoTargetOS)/$(GoTargetArch). Add -p:GoTargetOS=&lt;windows, linux or darwin&gt; -p:GoTargetArch=&lt;amd64 or arm64&gt;." />
  </Target>

'@.Replace("`r`n", "`n").Replace("`n", $newline)
    $Text.Insert($at, $check)
}

# The machine's temporary folder by its real path. On macOS it is reached through a link (/var is /private/var), and a project that
# references another does not build by such a path: MSB3202, or CS0012 for a type of a package that only the referenced one names
# (docs/KnownIssues.md, "Building a converted project by a path that runs through a symbolic link can fail with MSB3202").
function Get-NugetgoRealTempPath {
    $path = [System.IO.Path]::GetTempPath()
    if ($env:OS -eq 'Windows_NT') { return $path }
    $real = & sh -c 'cd "$1" && pwd -P' sh $path
    if ($LASTEXITCODE -or -not $real) { throw "the temporary folder $path cannot be read" }
    $real
}

# What each target would compile from a repository's module folder, held to what Go compiles for it: a Go file without its C#, and the C# of
# a Go file that the target leaves out. -Source is the module's Go source; packages without a project in the folder are not asked about.
function Find-NugetgoSourceFindings {
    param([Parameter(Mandatory)][string]$Source, [Parameter(Mandatory)][string]$Folder, [string[]]$Flavors = @(Get-NugetgoFlavorPlatforms))
    $files = Get-NugetgoSourceFiles $Folder
    $packages = @($files.Keys | Where-Object { $_.EndsWith('.csproj') -and -not $_.EndsWith('.tests.csproj') } | ForEach-Object { if ($_.Contains('/')) { $_.Substring(0, $_.LastIndexOf('/')) } else { '' } } | Sort-Object -Unique)
    if (-not $packages.Count) { return "$Folder holds no project" }
    $copy = $null; $modFile = @()
    $saved = @{ GOOS = $env:GOOS; GOARCH = $env:GOARCH; CGO_ENABLED = $env:CGO_ENABLED; GOWORK = $env:GOWORK; GO111MODULE = $env:GO111MODULE }
    if (Test-Path -LiteralPath (Join-Path $Source 'go.mod')) {
        # go list writes what a module's go.mod or go.sum leaves out: it gets copies.
        $copy = Join-Path ([System.IO.Path]::GetTempPath()) "nugetgo-layout-$([guid]::NewGuid().ToString('N'))"; [void](New-Item -ItemType Directory $copy)
        foreach ($name in 'go.mod', 'go.sum') { if (Test-Path -LiteralPath (Join-Path $Source $name)) { [System.IO.File]::WriteAllBytes((Join-Path $copy $name), [System.IO.File]::ReadAllBytes((Join-Path $Source $name))) } }
        $modFile = @("-modfile=$(Join-Path $copy 'go.mod')", '-mod=mod')
    }
    $findings = [System.Collections.Generic.List[string]]::new()
    Push-Location -LiteralPath $Source
    try {
        $env:CGO_ENABLED = '0'; $env:GOWORK = 'off'
        if (-not $copy) { $env:GO111MODULE = 'off' } # a module with no go.mod of its own (pkg/errors) is read as a folder
        foreach ($flavor in $Flavors) {
            $env:GOOS, $env:GOARCH = $flavor -split '/', 2
            foreach ($package in $packages) {
                $lines = @(& go list @modFile -e -tags 'safe,purego,noasm' -f '{{range .GoFiles}}+{{.}}|{{end}}{{range .IgnoredGoFiles}}-{{.}}|{{end}}' "./$package" 2>$null)
                if ($LASTEXITCODE -ne 0) { throw "go list could not read ./$package of $Source for $flavor ($LASTEXITCODE)" }
                $asked = @(($lines -join '') -split '\|' | Where-Object { $_ })
                if (-not @($asked | Where-Object { $_.StartsWith('+') }).Count) { continue } # a package this target does not have
                $folders = @('', "$($env:GOOS)/", "$($env:GOOS)-$($env:GOARCH)/") | ForEach-Object { $(if ($package) { "$package/" }) + $_ }
                foreach ($each in $asked) {
                    $name = $each.Substring(1) -replace '\.go$', '.cs'
                    $at = @($folders | Where-Object { $files.Contains("$_$name") })
                    $shown = "$(if ($package) { "$package/" })$($each.Substring(1))"
                    if ($each[0] -eq '+' -and -not $at.Count) { $findings.Add("$flavor compiles $shown, and there is no $name for it") }
                    if ($each[0] -eq '+' -and $at.Count -gt 1) { $findings.Add("$flavor would compile $name twice: $(@($at | ForEach-Object { "$_$name" }) -join ' and ')") }
                    if ($each[0] -eq '-' -and $at.Count) { $findings.Add("$flavor leaves out $shown, and $($at[0])$name would be compiled for it") }
                }
            }
        }
    }
    finally {
        Pop-Location
        foreach ($name in $saved.Keys) { if ($null -eq $saved[$name]) { Remove-Item "env:$name" -ErrorAction SilentlyContinue } else { Set-Item "env:$name" $saved[$name] } }
        if ($copy) { Remove-Item -Recurse -Force -LiteralPath $copy }
    }
    $findings
}

Export-ModuleMember -Function Get-NugetgoSourceFiles, Get-NugetgoFlavorKeys, Join-NugetgoProject, Join-NugetgoFlavorTrees, Set-NugetgoTargetProps, Set-NugetgoTargetTargets, Get-NugetgoRealTempPath, Find-NugetgoSourceFindings
