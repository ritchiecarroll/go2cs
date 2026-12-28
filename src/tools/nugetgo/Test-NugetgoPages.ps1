<#
.SYNOPSIS
    Table-driven arms for NugetgoPages.psm1: the form of a converted module's two pages (owner, 2026-12-27). A page written
    from parts and facts is accepted; a page without any one badge or section, or with two of them exchanged, is refused by
    that one's name; a missing hand-written part is asked for by name; and an example counts as run only with the record of
    its own run. The parts of every module in pages/ are read too. Exit code = the number of failed cases.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoReadme.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoPages.psm1') -Force
$failed = 0
$ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}

$temp = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-pages-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $temp | Out-Null
try {
    function Write-Parts([string]$Name, [string]$Page, [string]$Program = 'Console.WriteLine("a");', [string]$Output = 'a') {
        $dir = Join-Path $temp $Name; New-Item -ItemType Directory -Force $dir | Out-Null
        if ($Page) { Set-Content -LiteralPath (Join-Path $dir 'page.psd1') -Value $Page }
        Set-Content -LiteralPath (Join-Path $dir 'program.txt') -Value $Program
        Set-Content -LiteralPath (Join-Path $dir 'output.txt') -Value $Output
        $dir
    }
    $whole = "@{ What = 'a Go package'; Source = 'https://github.com/acme/thing'; About = 'It does a thing.'; Limits = @('One of its own.'); Thanks = 'The work of Acme. Thank you.' }"

    Write-Host 'the hand-written parts'
    $read = Read-NugetgoPageParts (Write-Parts 'whole' $whole)
    Check 'whole parts are read' (-not $read.Reasons.Count -and $read.Parts.Program -ceq 'Console.WriteLine("a");') ($read.Reasons -join '; ')
    foreach ($key in @('What', 'Source', 'About', 'Limits', 'Thanks')) {
        $read = Read-NugetgoPageParts (Write-Parts "no-$key" ($whole -replace "$key = (@\('[^']*'\)|'[^']*');? ?", ''))
        Check "without $key, asked for by name" ($null -eq $read.Parts -and ($read.Reasons -join ';') -like "*no ${key}*") "got '$($read.Reasons -join '; ')'"
    }
    $read = Read-NugetgoPageParts (Write-Parts 'no-page' '')
    Check 'without page.psd1, asked for by name' (($read.Reasons -join ';') -like '*no page.psd1*') "got '$($read.Reasons -join '; ')'"
    $read = Read-NugetgoPageParts (Write-Parts 'no-output' $whole 'x' ' ')
    Check 'an empty output is refused' (($read.Reasons -join ';') -like '*output.txt is empty*') "got '$($read.Reasons -join '; ')'"
    $read = Read-NugetgoPageParts (Write-Parts 'unknown' ($whole -replace 'What =', "Wat = 'x'; What ="))
    Check 'a key that is no part of the form is refused' (($read.Reasons -join ';') -like "*'Wat'*") "got '$($read.Reasons -join '; ')'"

    $parts = (Read-NugetgoPageParts (Join-Path $temp 'whole')).Parts
    $id = 'nugetgo.github.com.acme.thing'
    $facts = New-NugetgoPageFacts -Id $id -ModulePath 'github.com/acme/thing' -GoVersion 'v1.2.3' -PackageVersion '1.2.3' -ClosureVersion '1.26.12.1' `
        -StdLibGoVersion '1.26.12' -RepositoryUrl 'https://github.com/ritchiecarroll/thing-cs' -LicenseSpdx 'MIT' -Upstream 'Acme' -Matched 5 -Disclosed 1 `
        -Date '2026-12-27' -Checksum ('h1:' + 'A' * 43 + '=')
    $block = New-NugetgoGeneratedBlock -Description 'unofficial go2cs C# conversion of github.com/acme/thing v1.2.3' -ModulePath 'github.com/acme/thing' -GoVersion 'v1.2.3' `
        -PackageVersion '1.2.3' -ClosureVersion '1.26.12.1' -RepositoryUrl 'https://github.com/ritchiecarroll/thing-cs' -RepositoryTag 'nuget-1.2.3' -LicenseName 'LICENSE' -LicenseSpdx 'MIT' -Matched 5 -Disclosed 1
    $badges = (@($block -split "`n" | Where-Object { $_.StartsWith('[![') }) -join "`n") -replace '\)\\\n', ")`n"
    $pages = @{
        package    = New-NugetgoPackagePage $facts $parts (Add-NugetgoReadmeFence $block)
        repository = New-NugetgoRepositoryPage -Facts $facts -Parts $parts -Badges $badges -Here 'files' -Build 'build' -Made 'made' -License 'MIT' -Notes 'A note.' `
            -Maintainers (New-NugetgoMaintainersSection -ModulePath 'github.com/acme/thing') -ExampleRun 'run on Linux on 2026-12-27, with the source in this repository'
    }
    $sections = @{
        repository = @('Install', 'Example', 'If something does not work', 'What was tested', 'Versions', 'Differences and limits', 'Convert it yourself', 'What is here', 'License and thanks')
        package    = @('Install', 'Example', 'If something does not work', 'What was tested', 'Differences and limits', 'Convert it yourself', 'License and thanks')
    }
    foreach ($kind in @('package', 'repository')) {
        Write-Host "the form of the $kind page"
        $page = $pages[$kind]
        $reasons = @(Test-NugetgoPageForm $page $kind $id)
        Check 'the page as written is accepted' (-not $reasons.Count) ($reasons -join '; ')
        foreach ($badge in @('converted by go2cs', 'Tests', 'C# Source', 'Go module', 'go2cs')) {
            $cut = $page.Replace("[![$badge](", "[![x](")
            $reasons = @(Test-NugetgoPageForm $cut $kind $id)
            Check "without the badge '$badge'" ($reasons.Count -eq 1 -and $reasons[0] -ceq "the badge '$badge' is missing") "got '$($reasons -join '; ')'"
        }
        foreach ($section in $sections[$kind]) {
            $reasons = @(Test-NugetgoPageForm ($page -replace "(?m)^## $([regex]::Escape($section))$", '## Other') $kind $id)
            Check "without the section '$section'" (($reasons -join ';').Contains("the section '$section' is missing")) "got '$($reasons -join '; ')'"
        }
        $swapped = $page -replace '(?m)^## Install$', '## @' -replace '(?m)^## Example$', '## Install' -replace '(?m)^## @$', '## Example'
        Check 'two sections exchanged' ((@(Test-NugetgoPageForm $swapped $kind $id) -join ';').Contains("'Example' stands before 'Install'")) "got '$(@(Test-NugetgoPageForm $swapped $kind $id) -join '; ')'"
        Check 'a section twice' ((@(Test-NugetgoPageForm "$page`n## Install`n" $kind $id) -join ';').Contains("'Install' appears 2 times")) 'accepted'
        Check 'a section only inside a code block does not count' ((@(Test-NugetgoPageForm ($page -replace '(?m)^## Install$', "``````text`n## Install`n``````") $kind $id) -join ';').Contains("'Install' is missing")) 'accepted'
        Check 'an install line of another package' ((@(Test-NugetgoPageForm $page $kind 'nugetgo.other') -join ';').Contains("no install line 'dotnet add package nugetgo.other'")) 'accepted'
        Check 'an example without its output' ((@(Test-NugetgoPageForm ($page -replace '(?m)^```text$', '```sh') $kind $id) -join ';').Contains('shows 0 outputs')) 'accepted'
        Check 'the older checks accept it too' (-not @(if ($kind -eq 'package') { Test-NugetgoReadme $page (Get-NugetgoModuleSourceUrl 'github.com/acme/thing' 'v1.2.3'); Test-NugetgoReadmeFence $page } else { Test-NugetgoConversionReadme $page 'github.com/acme/thing' }).Count) 'refused'
    }
    # What a visitor needs to be true: the tool brings its own Go, and a build of the source takes the SDK alone (both run on
    # 2026-12-28 on linux-x64 from an empty home without Go, for websocket, pq and mysql).
    foreach ($kind in @('package', 'repository')) {
        Check "the $kind page asks for no Go" (-not $pages[$kind].Contains('need Go') -and -not $pages[$kind].Contains('With Go') -and $pages[$kind].Contains('.NET 10 SDK and git')) 'it asks for Go, or not for git'
        $guide = @($pages[$kind] -split "`n" | Where-Object { $_ -match '^## |ConsumingGoFromCSharp' } | ForEach-Object { $_ -replace '\].*', ']' })
        Check "the $kind page leads from its example to the guide, once" (($guide -join '|') -like '*## Example|`[How each part of Go looks in C#`]|## If something does not work*' -and
            @($guide | Where-Object { $_ -notlike '##*' }).Count -eq 1) ($guide -join '|')
        Check "the $kind page says where to report a fault" ($pages[$kind].Contains('https://github.com/ritchiecarroll/go2cs/issues/new/choose')) 'no address'
    }
    Check 'a repository page without the checksum' ((@(Test-NugetgoPageForm ($pages.repository -replace '(?m)^\| Checksum .*\n', '') repository $id) -join ';').Contains('no checksum')) 'accepted'

    Write-Host 'the example of the page, and its run'
    $example = Get-NugetgoPageExample $pages.package
    Check 'the program and its output come back out' ($example.Program -ceq $parts.Program -and $example.Output -ceq 'a') "got '$($example.Program)' / '$($example.Output)'"
    $record = Join-Path $temp 'run.txt'
    Check 'no record: refused by name' ((@(Test-NugetgoExampleRun $pages.package '') -join ';').Contains('no run on record')) 'accepted'
    [System.IO.File]::WriteAllText($record, (New-NugetgoExampleRecord $pages.package '2026-12-27' 'linux-x64' 'the converted source'))
    Check 'the record of its run' (-not @(Test-NugetgoExampleRun $pages.package $record).Count) (@(Test-NugetgoExampleRun $pages.package $record) -join '; ')
    Check 'the record of another program' ((@(Test-NugetgoExampleRun $pages.package.Replace('WriteLine("a")', 'WriteLine("b")') $record) -join ';').Contains('another program')) 'accepted'
    Check 'the record of another output' ((@(Test-NugetgoExampleRun ($pages.package -replace '(?m)^a$', 'b') $record) -join ';').Contains('another output')) 'accepted'
    Check 'the record of an older version' ((@(Test-NugetgoExampleRun $pages.package.Replace('Go_module-@v1.2.3', 'Go_module-@v1.2.4') $record) -join ';').Contains('another version of the module')) 'accepted'
    Check 'the record of an older go2cs release' ((@(Test-NugetgoExampleRun $pages.package.Replace('go2cs-@1.26.12.1', 'go2cs-@1.26.12.2') $record) -join ';').Contains('another go2cs release')) 'accepted'
    foreach ($case in @(@("a`nb", "a`nb`n", $true), @("a`nb", "a`nc`n", $false), @("a`n...`nz", "a`n1`n2`nz`n", $true), @("a`n...`nz", "a`nz", $true), @("a`n...`nz", "a`n1`ny`n", $false), @('a', "a`nmore`n", $false), @("a`r`nb", "a`nb", $true), @("`ta", "`n`ta`n`n", $true), @("a`nb", "a`n`nb", $false))) {
        $got = Test-NugetgoPageOutput $case[0] $case[1]
        Check "output '$($case[1] -replace "`n", '|')' for a page's '$($case[0] -replace "\r?\n", '|')': $($case[2])" ($got -eq $case[2]) "got $got"
    }

    Write-Host 'the parts of the modules'
    $modules = @(Get-ChildItem -LiteralPath (Join-Path $PSScriptRoot 'pages') -Directory)
    Check 'there are some' ($modules.Count -ge 25) "found $($modules.Count)"
    foreach ($module in $modules) {
        $read = Read-NugetgoPageParts $module.FullName
        Check $module.Name (-not $read.Reasons.Count) ($read.Reasons -join '; ')
    }
    $table = Import-PowerShellDataFile -LiteralPath (Join-Path $PSScriptRoot 'nugetgo-modules.psd1')
    foreach ($key in $table.Keys) {
        $name = $table[$key].RepositoryUrl.TrimEnd('/').Split('/')[-1]
        Check "$key has parts in pages/$name" (@($modules | Where-Object { $_.Name -ceq $name }).Count -eq 1) 'none'
    }
}
finally { Remove-Item -Recurse -Force -LiteralPath $temp -ErrorAction SilentlyContinue }

Write-Host "ran $ran, failed $failed"
exit $failed
