<#
.SYNOPSIS
    Arms for NugetgoLayout.psm1: the conversions of a module for each target joined into one tree, and the check that a repository
    has the C# of every Go file for each of them. The case is mousetrap-cs as built for go2cs 1.26.12.2, which had the Linux files alone.
    Needs Go, no network and no build. Exit code = the number of failed cases.
#>
#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoLayout.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoFlavors.psm1')
$failed = 0; $ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}
function Refused([scriptblock]$do) { try { [void](& $do); '' } catch { "$_" } }
$utf8 = [System.Text.UTF8Encoding]::new($false)
$scratch = Join-Path ([System.IO.Path]::GetTempPath()) "nugetgo-layout-test-$([guid]::NewGuid().ToString('N'))"
$all = @(Get-NugetgoFlavors)
# With line feeds, whatever this file has: a checkout on Windows gives it CRLF, and then a case's Replace would find nothing to replace.
$project = { param($digest, $refs) (@"
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <GoInputDigest>sha256-$digest</GoInputDigest>
  </PropertyGroup>
  <ItemGroup>
    <Compile Include="package_info.cs" Condition="Exists('package_info.cs')" />
    <Compile Include="*.cs" Exclude="package_info.cs" />
  </ItemGroup>
  <ItemGroup>
$(@($refs | ForEach-Object { "    <PackageReference Include=`"$_`" Version=`"`$(GoStdLibVersion)`" />" }) -join "`n")
  </ItemGroup>

</Project>
"@).Replace("`r`n", "`n") }
# Write one tree for each flavor: -Tree gives the files of a flavor, name -> text.
$case = 0
function Trees([scriptblock]$Tree, [string[]]$Flavors = $all) {
    $script:case++; $folders = [ordered]@{}
    foreach ($flavor in $Flavors) {
        $folders[$flavor] = Join-Path $scratch "$script:case/$($flavor -replace '/', '-')"
        $files = & $Tree $flavor
        foreach ($name in $files.Keys) { $to = Join-Path $folders[$flavor] $name; [void](New-Item -ItemType Directory -Force (Split-Path $to)); [System.IO.File]::WriteAllText($to, $files[$name], $utf8) }
    }
    $folders
}
$textOf = { param($joined, $name) $utf8.GetString($joined.Files[$name]) }

try {
    Write-Host 'a module like mousetrap: one file on Windows, another on the rest'
    $trap = Trees { param($f)
        $windows = $f.StartsWith('windows')
        $files = @{ 'zlast.cs' = 'z'; 'package_info.cs' = "info $windows"; 'm.csproj' = (& $project "d-$f" $(if ($windows) { 'go.lib', 'go.syscall' } else { 'go.lib' })); 'icon.png' = 'p' }
        if ($windows) { $files['trap_windows.cs'] = 'w' } else { $files['trap_others.cs'] = 'o' }
        $files
    }
    $joined = Join-NugetgoFlavorTrees -Folders $trap
    $names = @($joined.Files.Keys | Sort-Object -CaseSensitive) -join ' '
    Check 'the common files stay, the others go to their system''s folder' ($names -ceq (@('darwin/package_info.cs', 'darwin/trap_others.cs', 'icon.png', 'linux/package_info.cs', 'linux/trap_others.cs', 'm.csproj', 'windows/package_info.cs', 'windows/trap_windows.cs', 'zlast.cs' | Sort-Object -CaseSensitive) -join ' ')) $names
    $text = & $textOf $joined 'm.csproj'
    $order = @([regex]::Matches($text, 'Compile Include="(?:\$\(GoTargetOS\)/)?(\w+\.cs)"') | ForEach-Object { $_.Groups[1].Value }) -join ' '
    Check 'the project names its files in the order of their names, whatever the folder' ($order -ceq 'package_info.cs package_info.cs trap_others.cs trap_windows.cs zlast.cs') $order
    Check 'it compiles no wildcard' (-not $text.Contains('*.cs')) $text
    Check 'a reference of one system has its condition, and a common one has none' ($text -match "(?s)Condition=`"'\`$\(GoTargetOS\)' == 'windows'`">\s*<PackageReference Include=`"go\.syscall`"" -and @([regex]::Matches($text, 'go\.syscall')).Count -eq 1 -and @([regex]::Matches($text, 'Include="go\.lib"')).Count -eq 1) $text
    Check 'each target has its own digest' (@([regex]::Matches($text, '<GoInputDigest Condition=')).Count -eq 5 -and $text.Contains("== 'windows'`">sha256-d-windows/amd64<") -and $text.Contains("== 'linux-arm64'`">sha256-d-linux/arm64<")) $text
    Check 'the project is XML' ([bool]([xml]$text).Project) 'it is not'

    Write-Host 'a constant such as runtime.GOARCH: one Go file, a different C# file for each target'
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'const.cs' = $f; 'm.csproj' = (& $project $f 'go.lib') } })
    Check 'one system''s processors have a folder each, and windows, which has one, its own' ((@($joined.Files.Keys | Where-Object { $_ -like '*const.cs' } | Sort-Object) -join ' ') -ceq 'darwin-amd64/const.cs darwin-arm64/const.cs linux-amd64/const.cs linux-arm64/const.cs windows/const.cs') (@($joined.Files.Keys) -join ' ')
    Check 'the project looks into both kinds of folder' ((& $textOf $joined 'm.csproj').Contains('$(GoTargetOS)-$(GoTargetArch)/const.cs') -and (& $textOf $joined 'm.csproj').Contains('$(GoTargetOS)/const.cs')) (& $textOf $joined 'm.csproj')

    Write-Host 'a command whose build information names another module on one system'
    $command = { param($f, $modules) (& $project "d-$f" 'go.lib').Replace('</Project>', "  <ItemGroup>`n    <AssemblyAttribute Include=`"go.GoBuildInfoAttribute`">`n      <_Parameter1>path&#9;example.com/m/cmd&#10;$modules</_Parameter1>`n    </AssemblyAttribute>`n  </ItemGroup>`n</Project>") }
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'main.cs' = 'm'; 'cmd.csproj' = (& $command $f $(if ($f -like 'windows*') { 'dep&#9;a&#10;' } else { 'dep&#9;a&#10;dep&#9;unix&#10;' })) } })
    $text = & $textOf $joined 'cmd.csproj'; $says = @([regex]::Matches($text, "<_Parameter1 Condition=`"'\`$\(GoTargetOS\)' == '(\w+)'`">([^<]*)<") | ForEach-Object { "$($_.Groups[1].Value) $($_.Groups[2].Value.Contains('unix'))" })
    Check 'each system has its own, in the one attribute' (($says -join ', ') -ceq 'windows False, linux True, darwin True' -and -not $text.Contains('<_Parameter1>') -and [bool]([xml]$text).Project) "$($says -join ', ') | $text"
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'main.cs' = 'm'; 'cmd.csproj' = (& $command $f 'dep&#9;a&#10;') } })
    Check 'and the same everywhere stays one line' ((& $textOf $joined 'cmd.csproj') -ceq (& $command $all[0] 'dep&#9;a&#10;')) (& $textOf $joined 'cmd.csproj')

    Write-Host 'what stays as it was'
    $trees = Trees { param($f) @{ 'a.cs' = 'a'; 'm.csproj' = (& $project $f 'go.lib') } }
    $joined = Join-NugetgoFlavorTrees -Folders $trees
    Check 'a module that is the same everywhere: its files and its first project, byte for byte' ($joined.Folders.Count -eq 0 -and $joined.Files.Count -eq 2 -and (& $textOf $joined 'm.csproj') -ceq (& $project $all[0] 'go.lib')) (@($joined.Files.Keys) -join ' ')
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'trap_windows.cs' = 'w'; 'm.csproj' = (& $project $f 'go.lib') } } @('windows/amd64'))
    Check 'a package that one target alone needs keeps its files where they are' ($joined.Folders.Count -eq 0 -and $joined.Files.Contains('trap_windows.cs')) (@($joined.Files.Keys) -join ' ')
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) $n = @{ 'm.csproj' = (& $project $f 'go.lib'); 'm.slnx' = "<Solution>`n  <Project Path=`"a`" />`n</Solution>" }; if ($f -like 'linux*') { $n['m.slnx'] = "<Solution>`n  <Project Path=`"a`" />`n  <Project Path=`"b`" />`n</Solution>" }; $n })
    Check 'a solution lists every target''s projects' ((& $textOf $joined 'm.slnx') -ceq "<Solution>`n  <Project Path=`"a`" />`n  <Project Path=`"b`" />`n</Solution>") (& $textOf $joined 'm.slnx')

    $sln = { param($more) "<Solution>`n  <Configurations />`n  <Folder Name=`"/src/`">`n    <Project Path=`"a`" />`n  </Folder>`n$more</Solution>`n" }; $pkg = "  <Folder Name=`"/pkg/`">`n    <Project Path=`"b`" />`n  </Folder>`n"
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'm.csproj' = (& $project $f 'go.lib'); 'm.slnx' = (& $sln $(if ($f -notlike 'windows*') { $pkg })) } })
    Check 'a folder that one system''s solution lacks is in the joined one' ((& $textOf $joined 'm.slnx') -ceq (& $sln $pkg)) (& $textOf $joined 'm.slnx')

    Write-Host 'a module like golang.org/x/sys'
    $opened = { param($f) (& $project $f 'go.lib').Replace("</PropertyGroup>`n", "</PropertyGroup>`n  <!-- Same-package Go tests run in a separate assembly. -->`n  <ItemGroup>`n    <InternalsVisibleTo Include=`"m.tests`" />`n  </ItemGroup>`n`n") }
    $section = { param($file, $goos) "[/$file]`n# CS0219: $goos`ndotnet_diagnostic.CS0219.severity = none`n" }
    $joined = Join-NugetgoFlavorTrees -Folders (Trees { param($f) $goos = ($f -split '/')[0]
        $n = @{ 'm.csproj' = (& $project $f 'go.lib'); 'same.cs' = 's'; 'own.cs' = $goos }
        if ($goos -ne 'windows') { $n['m.csproj'] = & $opened $f }
        if ($goos -ne 'linux') { $n['.editorconfig'] = "# go2cs`n`n$(& $section 'own.cs' $goos)`n$(& $section 'same.cs' $goos)" }
        if ($goos -eq 'linux') { $n['only_tests/go2cs.ico'] = 'i' }
        if ($goos -eq 'windows') { $n['tool/tool.csproj'] = (& $project $f 'go.lib'); $n['tool/main.cs'] = 'm'; $n['tool/Properties/PublishProfiles/x.pubxml'] = 'x' }
        $n })
    Check 'a warning that is off in a file is off where the file went' ((& $textOf $joined '.editorconfig') -ceq "# go2cs`n`n$(& $section 'darwin/own.cs' 'darwin')`n[/same.cs]`n# CS0219: windows`ndotnet_diagnostic.CS0219.severity = none`n# CS0219: darwin`n`n$(& $section 'windows/own.cs' 'windows')") (& $textOf $joined '.editorconfig')
    $open = "<ItemGroup Condition=`"'`$(GoTargetOS)' == 'linux' or '`$(GoTargetOS)' == 'darwin'`">"
    $text = & $textOf $joined 'm.csproj'
    Check 'the internals are open to the tests on the systems that have some' (@([regex]::Matches($text, 'InternalsVisibleTo')).Count -eq 1 -and $text.Contains("$open`n    <InternalsVisibleTo")) $text
    # go2cs writes its projects with CRLF.
    $crlf = Join-NugetgoFlavorTrees -Folders (Trees { param($f) $own = & $project $f 'go.lib'
        if ($f -notlike 'windows*') { $own = & $opened $f }
        @{ 'm.csproj' = $own.Replace("`n", "`r`n") } })
    $text = & $textOf $crlf 'm.csproj'
    Check 'and in a project with CRLF, which stays so' ($text.Contains("$open`r`n    <InternalsVisibleTo") -and $text -notmatch "(?<!`r)`n") $text
    Check 'the icon in a folder of tests, without a project, is left out' (-not @($joined.Files.Keys | Where-Object { $_ -like 'only_tests/*' }).Count) (@($joined.Files.Keys) -join ' ')
    Check 'the files beside a command of one system stay with it' ($joined.Files.Contains('tool/Properties/PublishProfiles/x.pubxml')) (@($joined.Files.Keys) -join ' ')

    Write-Host 'what is refused'
    $why = Refused { Join-NugetgoFlavorTrees -Folders (Trees { param($f) $text = & $project $f 'go.lib'; if ($f -like 'darwin*') { $text = $text.Replace('Microsoft.NET.Sdk', 'Other') }; @{ 'm.csproj' = $text } }) }
    Check 'projects that differ in more than references and digest' ($why -like '*m.csproj differs between*') $why
    $why = Refused { Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'm.csproj' = (& $project $f 'go.lib'); 'data.txt' = $f } }) }
    Check 'a file that differs and is no C#' ($why -like '*data.txt differs by system*') $why
    $why = Refused { Join-NugetgoFlavorTrees -Folders (Trees { param($f) @{ 'm.csproj' = (& $project $f 'go.lib'); 'a.cs' = $f; 'windows/w.csproj' = (& $project $f 'go.lib'); 'windows/w.cs' = 'w' } }) }
    Check 'a package of the module that has the name of a system''s folder' ($why -like '*windows is a package of the module*') $why

    Write-Host 'the root build files, as go2cs writes them today'
    $emitted = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot '../../go2cs/moduleConverter.go'))
    Check 'go2cs still writes the line and the block the target takes the place of' ($emitted -match '<Go2csArtifactsRoot>[^"]*\.artifacts' -and $emitted.Contains('The compile surface of the go.* packages')) 'the converter''s text moved: Set-NugetgoTargetProps must follow'
    $props = "<Project>`n`n  <!-- Generated by go2cs -recurse. -->`n`n  <PropertyGroup Condition=`"'`$(Go2csArtifactsRoot)' == ''`">`n    <Go2csArtifactsRoot>`$(MSBuildThisFileDirectory).artifacts\</Go2csArtifactsRoot>`n  </PropertyGroup>`n`n  <!-- The compile surface of the go.* packages: x -->`n  <PropertyGroup Condition=`"'`$(GoCompileRuntimeIdentifier)' == ''`">`n    <GoCompileRuntimeIdentifier>linux-x64</GoCompileRuntimeIdentifier>`n  </PropertyGroup>`n`n</Project>`n"
    $changed = Set-NugetgoTargetProps $props
    Check 'the fixed target is gone, the machine''s own is asked, and the output is kept apart by target' ($changed.Contains("IsOSPlatform('Windows')") -and @([regex]::Matches($changed, '>linux-x64<')).Count -eq 1 -and $changed.Contains('.artifacts\$(GoTargetOS)-$(GoTargetArch)\') -and $changed.IndexOf('<GoTargetOS>') -lt $changed.IndexOf('<Go2csArtifactsRoot>') -and [bool]([xml]$changed).Project) $changed
    foreach ($rid in (Get-NugetgoRidFlavors).GetEnumerator()) { Check "$($rid.Value) compiles against $($rid.Key)" ($changed.Contains("== '$($rid.Value -replace '/', '-')'`">$($rid.Key)<")) 'it does not' }
    $why = Refused { Set-NugetgoTargetProps '<Project></Project>' }
    Check 'another root file is refused' ($why -like '*is not the one go2cs -recurse writes*') $why

    Write-Host 'the temporary folder by its real path'
    if ($env:OS -ne 'Windows_NT') {
        $saved = $env:TMPDIR; $real = Join-Path (Get-NugetgoRealTempPath) "nugetgo-real-$([guid]::NewGuid().ToString('N'))"
        try {
            [void](New-Item -ItemType Directory "$real/there"); [void](New-Item -ItemType SymbolicLink "$real/link" -Target "$real/there")
            $env:TMPDIR = "$real/link"
            Check 'a link on the way is resolved, as on macOS' ((Get-NugetgoRealTempPath) -ceq "$real/there") (Get-NugetgoRealTempPath)
        }
        finally { $env:TMPDIR = $saved; Remove-Item -Recurse -Force -LiteralPath $real }
    }

    Write-Host 'the C# of every Go file, for each target'
    $source = Join-Path $scratch 'go'; [void](New-Item -ItemType Directory $source)
    foreach ($file in @{ 'go.mod' = "module example.com/trap`n`ngo 1.24`n"; 'trap_windows.go' = "package trap`n"; 'trap_others.go' = "//go:build !windows`n`npackage trap`n"; 'zlast.go' = "package trap`n"; 'z_test.go' = "package trap`n" }.GetEnumerator()) { [System.IO.File]::WriteAllText((Join-Path $source $file.Key), $file.Value, $utf8) }
    $write = { param($name, $files) $at = Join-Path $scratch $name; foreach ($file in $files) { $to = Join-Path $at $file; [void](New-Item -ItemType Directory -Force (Split-Path $to)); [System.IO.File]::WriteAllText($to, 'x', $utf8) }; $at }
    $right = 'm.csproj', 'zlast.cs', 'windows/trap_windows.cs', 'linux/trap_others.cs', 'darwin/trap_others.cs'
    $found = @(Find-NugetgoSourceFindings -Source $source -Folder (& $write 'right' $right))
    Check 'the joined tree has them' ($found.Count -eq 0) ($found -join ' | ')
    $found = @(Find-NugetgoSourceFindings -Source $source -Folder (& $write 'linux-only' @('m.csproj', 'zlast.cs', 'trap_others.cs')))
    Check 'mousetrap-cs as it was: the Windows file is missing, and the other would be compiled there' ($found.Count -eq 2 -and $found[0] -like 'windows/amd64 compiles trap_windows.go*' -and ($found -join ' ') -like '*windows/amd64 leaves out trap_others.go*') ($found -join ' | ')
    $found = @(Find-NugetgoSourceFindings -Source $source -Folder (& $write 'no-mac' ($right | Where-Object { $_ -notlike 'darwin*' })))
    Check 'one system''s folder missing is found for both its processors' ($found.Count -eq 2 -and @($found | Where-Object { $_ -like 'darwin/*' }).Count -eq 2) ($found -join ' | ')
    $found = @(Find-NugetgoSourceFindings -Source $source -Folder (& $write 'twice' ($right + 'linux/zlast.cs')))
    Check 'a file that is there twice is found' (@($found | Where-Object { $_ -like 'linux/* would compile zlast.cs twice*' }).Count -eq 2) ($found -join ' | ')
}
finally { if (Test-Path -LiteralPath $scratch) { Remove-Item -Recurse -Force -LiteralPath $scratch } }

Write-Host "ran $ran, failed $failed"
exit $failed
