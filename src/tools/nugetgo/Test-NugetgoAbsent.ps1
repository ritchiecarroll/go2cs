# Test-NugetgoAbsent.ps1 - Gbtc
# Copyright (c) 2027 The go2cs Authors. All rights reserved.
#
# SPDX-License-Identifier: AGPL-3.0-only
# Use of this source code is governed by the GNU Affero General Public License
# version 3 only, which can be found in the LICENSE file.

# NugetgoAbsent.psm1 on a small module of three systems: one package for all, one for Windows alone, one for the others. Exit code: the
# number of failures. It needs go for the last part, which reads the description with the converter's own reader.
$ErrorActionPreference = 'Stop'
foreach ($name in 'NugetgoAbsent', 'NugetgoLayout') { Import-Module (Join-Path $PSScriptRoot "$name.psm1") -Force }
$ran = 0; $failed = 0
function Check([string]$name, [bool]$ok, $why) { $script:ran++; if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $why" -ForegroundColor Red } }

$root = Join-Path (Get-NugetgoRealTempPath) "nugetgo-absent-$([guid]::NewGuid().ToString('N'))"
$utf8 = [System.Text.UTF8Encoding]::new($false)
function Put([string]$path, [string]$text) { [void](New-Item -ItemType Directory -Force (Split-Path $path)); [System.IO.File]::WriteAllText($path, $text, $utf8) }
function Info([string]$class, [string]$alias) { "using go;`n`n// <ExportedTypeAliases>`n$alias// </ExportedTypeAliases>`n`n[assembly: GoPositionMap(`"$alias`")]`n`nnamespace go.m.test.sys;`n`n[GoPackage(`"$class`", ImportPath = `"m.test/sys/$class`")]`npublic static partial class ${class}_package`n{`n    [GoInit] internal static void init() => x();`n}`n" }
function Project([string]$name, [string[]]$references, [string]$digest) {
    "<Project Sdk=`"Microsoft.NET.Sdk`">`n  <PropertyGroup>`n    <OutputType>Library</OutputType>`n    <AssemblyName>$name</AssemblyName>`n    <GoInputDigest>sha256-$digest</GoInputDigest>`n  </PropertyGroup>`n  <ItemGroup>`n    <PackageReference Include=`"go.gen`" Version=`"1`" PrivateAssets=`"all`" />`n    <Compile Include=`"package_info.cs`" Condition=`"Exists('package_info.cs')`" />`n    <Compile Include=`"*.cs`" Exclude=`"package_info.cs`" />`n  </ItemGroup>`n  <ItemGroup>`n    <PackageReference Include=`"go.lib`" Version=`"1`" />`n$(($references | ForEach-Object { "    $_`n" }) -join '')  </ItemGroup>`n</Project>`n"
}
try {
    $roots = [ordered]@{}
    foreach ($flavor in 'windows/amd64', 'linux/amd64', 'linux/arm64') {
        $at = $roots[$flavor] = Join-Path $root ($flavor -replace '/', '-'); $digest = $flavor.Length
        Put "$at/cpu/m.test.sys.cpu.csproj" (Project 'm.test.sys.cpu' @() "$digest$digest"); Put "$at/cpu/package_info.cs" (Info 'cpu' ''); Put "$at/cpu/cpu.cs" "// cpu`n"
        if ($flavor -eq 'windows/amd64') {
            Put "$at/windows/m.test.sys.windows.csproj" (Project 'm.test.sys.windows' @('<PackageReference Include="go.syscall" Version="1" />', '<ProjectReference Include="../cpu/m.test.sys.cpu.csproj" />') '01')
            Put "$at/windows/package_info.cs" (Info 'windows' "[assembly: GoTypeAlias(`"A`", `"B`")]`n[assembly: GoDynamicTypeLift(`"6162`", `"Report_r`")]`n    public partial interface Report_r {}`n    public partial struct Other {}`n"); Put "$at/windows/dll_windows.cs" "// dll`n"; Put "$at/windows/go2cs.ico" 'icon'
        } else {
            Put "$at/unix/m.test.sys.unix.csproj" (Project 'm.test.sys.unix' @('<PackageReference Include="go.syscall" Version="1" />') '02')
            Put "$at/unix/package_info.cs" (Info 'unix' "[assembly: GoTypeAlias(`"C`", `"$($flavor.Split('/')[1])`")]`n"); Put "$at/unix/unix.cs" "// $flavor`n"
        }
        Put "$at/tool/m.test.sys.tool.csproj" ((Project 'm.test.sys.tool' @() '03').Replace('Library', $(if ($flavor -eq 'windows/amd64') { 'Library' } else { 'Exe' })))
        Put "$at/tool/package_info.cs" (Info 'tool' '')
    }
    $tool = Join-Path $roots['windows/amd64'] 'tool'
    $partial = Add-NugetgoAbsentPackages -Roots $roots -Exclude 'tool'
    Check 'the packages that not every system has are named, with the systems' ((@($partial.Keys) -join ' ') -ceq 'unix windows' -and ($partial['unix'] -join ' ') -ceq 'linux/amd64 linux/arm64' -and ($partial['windows'] -join ' ') -ceq 'windows/amd64') ($partial | Out-String)
    $empty = [System.IO.File]::ReadAllText("$($roots['linux/arm64'])/windows/package_info.cs")
    Check 'the other systems get the class, empty, with its name in Go' ($empty.Contains("namespace go.m.test.sys;`n`n[GoPackage(`"windows`", ImportPath = `"m.test/sys/windows`")]`npublic static partial class windows_package`n{`n}") -and -not $empty.Contains('init')) $empty
    $project = [System.IO.File]::ReadAllText("$($roots['linux/amd64'])/windows/m.test.sys.windows.csproj")
    Check 'the project keeps go.lib and the generator, and no other reference' ($project.Contains('"go.lib"') -and $project.Contains('"go.gen"') -and -not $project.Contains('go.syscall') -and -not $project.Contains('ProjectReference')) $project
    Check 'its digest is its own' ($project -match '<GoInputDigest>sha256-[0-9a-f]{64}</GoInputDigest>') $project
    Check 'the files beside it are there, and no C# of the system that has it' ((Test-Path "$($roots['linux/amd64'])/windows/go2cs.ico") -and -not (Test-Path "$($roots['linux/amd64'])/windows/dll_windows.cs")) 'not so'
    Check 'a package that is not packed gets none' (-not (Test-NugetgoAbsentPackage "$tool/m.test.sys.tool.csproj") -and -not (Test-NugetgoAbsentPackage "$($roots['linux/amd64'])/tool/m.test.sys.tool.csproj")) 'it does'
    $again = Add-NugetgoAbsentPackages -Roots $roots -Exclude 'tool'
    Check 'a second time over the same folders reads the same' ((($again.Keys | ForEach-Object { "$_ $($again[$_] -join ' ')" }) -join ';') -ceq (($partial.Keys | ForEach-Object { "$_ $($partial[$_] -join ' ')" }) -join ';')) ($again | Out-String)
    $line = Get-NugetgoAbsentDisclosure -ModulePath 'm.test/sys' -Partial $partial -ProofFlavor 'linux/amd64'
    Check 'the proof page names the one the tests did not have, and not the other' ($line -like '*``m.test/sys/windows``*no test of it ran*' -and $line -notlike '*unix*') $line
    Check 'and nothing where the tests had all' ($null -eq (Get-NugetgoAbsentDisclosure -ModulePath 'm.test/sys' -Partial ([ordered]@{ a = @('linux/amd64') }) -ProofFlavor 'linux/amd64')) 'it does'

    Remove-Item -Recurse -Force (Join-Path $root '*/tool')
    $joined = (Join-NugetgoFlavorTrees -Folders $roots).Files
    Check 'the repository has the files of the system, and the empty class for the others' ($joined.Contains('windows/windows/dll_windows.cs') -and $joined.Contains('windows/linux/package_info.cs') -and $joined.Contains('windows/windows/package_info.cs') -and $joined.Contains('unix/windows/package_info.cs') -and $joined.Contains('unix/linux-arm64/unix.cs')) ($joined.Keys -join ' ')
    $one = $utf8.GetString($joined['windows/m.test.sys.windows.csproj'])
    Check 'its project compiles each system its own, and imports on Windows alone' ($one.Contains("<Compile Include=`"`$(GoTargetOS)/dll_windows.cs`" Condition=") -and $one -match "(?s)GoTargetOS\)' == 'windows'`">\s*<PackageReference Include=`"go.syscall`".*ProjectReference" -and -not $one.Contains('<Compile Include="*.cs"')) $one

    $described = Join-Path $root 'described/src'
    New-NugetgoDescriptionTree -Roots $roots -Projects 'cpu/m.test.sys.cpu.csproj', 'unix/m.test.sys.unix.csproj', 'windows/m.test.sys.windows.csproj' -To (Join-Path $described 'm.test/sys')
    $out = Join-Path $root 'source-metadata.txt'
    Push-Location (Join-Path $PSScriptRoot '../../go2cs')
    try { $said = & go run ./internal/gensourcemeta -src $described -module m.test/sys -module-version v1.0.0 -go2cs-release 1.26.12.3 -package m.test/sys/cpu=m.test.sys.cpu -package m.test/sys/unix=m.test.sys.unix -package m.test/sys/windows=m.test.sys.windows -out $out 2>&1; $code = $LASTEXITCODE } finally { Pop-Location }
    $text = if ($code) { "$said" } else { [System.IO.File]::ReadAllText($out) }
    $sections = @([regex]::Matches($text, '(?m)^##(\S+)') | ForEach-Object { $_.Groups[1].Value }) -join ' '
    Check 'the converter''s reader takes the description, with a section for each system that differs' ($sections -ceq 'm.test.sys.cpu m.test.sys.unix m.test.sys.unix@linux-amd64 m.test.sys.unix@linux-arm64 m.test.sys.windows m.test.sys.windows@linux') "$sections // $text"
    Check 'Windows'' own stands in the section without a system' ($text -match '(?s)##m\.test\.sys\.windows\r?\n[^#]*GoTypeAlias\("A"') $text
    Check 'the name of an unnamed type of the API is described, which a program that passes a value to it needs' ($text -match '(?s)##m\.test\.sys\.windows\r?\n[^#]*GoDynamicTypeLift\("6162", "Report_r"\)[^#]*public partial interface Report_r \{\}' -and $text -notmatch 'Other \{') $text
}
finally { if (Test-Path -LiteralPath $root) { Remove-Item -Recurse -Force -LiteralPath $root } }

$pack = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'nugetgo-pack.ps1'))
Check 'nugetgo-pack.ps1 gives each system its packages before it reads which it packs' ($pack.IndexOf('Add-NugetgoAbsentPackages -Roots') -gt 0 -and $pack.IndexOf('Add-NugetgoAbsentPackages -Roots') -lt $pack.IndexOf('$candidates = New-Object')) 'it does not'
Write-Host "ran $ran, failed $failed"
exit $failed
