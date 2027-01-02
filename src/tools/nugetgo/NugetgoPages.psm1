<#
.SYNOPSIS
    The two pages of a converted module: README.md, the main page of its conversion repository, and the package page,
    nuget/README.md, which nuget.org shows. One form for both (owner, 2026-12-27; the texts are lane C5's).

.DESCRIPTION
    A page has two kinds of text. What the pack knows it writes itself, from -Facts: the badges, the install line, the test
    counts with their day, the versions with the module's checksum, the recipe, the license. What a person must know is in
    the module's parts, pages/<repository name>/ beside this file:

      page.psd1     What      one phrase after the module's name: "a Go package that reads ..."
                    Source    where its Go source is cloned from: not always the module path
                    NoGoMod   $true where the module has no go.mod, so that the recipe writes one
                    About     two or three sentences for the package page
                    AboutHead the heading over them (default "About <last two parts of the module path>")
                    NewCode   what new C# code has for the same work in .NET itself; leave out where .NET has nothing
                    Limits    the differences that are this module's own, met before the ones of every conversion; @() if none
                    Tested    sentences after the counts, for a count that needs one
                    Thanks    whose work the module is
                    Shown     the sentence before the example's output (default "It prints:")
                    Cgo       $true for a module that calls C: the recipe converts with -cgo and asks for a C compiler
                    Options   the further options of go2cs the module is converted with (the row's Options), for the recipe
                    Request   for a server: the command that asks it, shown before the output
      program.txt   the example, a whole Program.cs
      output.txt    what it printed
      run.txt       only where the pack's machine cannot run the example as the page shows it (a driver's example without its
                    server): the record of a run made before, which Invoke-NugetgoPageExample.ps1 writes

    Read-NugetgoPageParts refuses a missing part by name. Test-NugetgoPageForm refuses a page without one of the form's
    badges or sections, or with them out of order, and nugetgo-pack.ps1 runs it on both pages. Get-NugetgoPageExample takes
    the example back out of a finished page, for Invoke-NugetgoPageExample.ps1 to run: what is tested is the page.
#>
#Requires -Version 5.1

# The form. Each page's level-2 sections in order; a repository may have more of its own between them.
$script:Sections = @{
    repository = @('Install', 'Example', 'If something does not work', 'What was tested', 'Versions', 'Differences and limits', 'Convert it yourself', 'What is here', 'License and thanks')
    package    = @('Install', 'Example', 'If something does not work', 'What was tested', 'Differences and limits', 'Convert it yourself', 'License and thanks')
}
$script:Badges = @('converted by go2cs', 'Tests', 'C# Source', 'Go module', 'go2cs')
$script:PageWidth = 118

# Text on lines of at most -Width characters, never broken inside a word.
function Format-NugetgoPageText([string]$Text, [string]$First = '', [string]$Next = '', [int]$Width = $script:PageWidth) {
    $lines = New-Object System.Collections.Generic.List[string]
    $line = $First; $empty = $true
    foreach ($word in @($Text -split '\s+' | Where-Object { $_ })) {
        if ($empty) { $line += $word; $empty = $false }
        elseif ($line.Length + 1 + $word.Length -le $Width) { $line += " $word" }
        else { $lines.Add($line); $line = $Next + $word }
    }
    if (-not $empty) { $lines.Add($line) }
    $lines -join "`n"
}

function Read-NugetgoPageText([string]$Path) {
    ([System.IO.File]::ReadAllText($Path, (New-Object System.Text.UTF8Encoding($false))) -replace "`r`n", "`n").Trim("`n")
}

# Returns @{ Parts; Reasons }: Parts $null when anything a person must write is missing, and Reasons names each.
function Read-NugetgoPageParts([string]$Directory) {
    $reasons = New-Object System.Collections.Generic.List[string]
    $files = @{}
    foreach ($name in @('page.psd1', 'program.txt', 'output.txt')) {
        $files[$name] = Join-Path $Directory $name
        if (-not (Test-Path -LiteralPath $files[$name] -PathType Leaf)) { $reasons.Add("no $name in $Directory") }
    }
    if ($reasons.Count) { return @{ Parts = $null; Reasons = $reasons.ToArray() } }
    $parts = Import-PowerShellDataFile -LiteralPath $files['page.psd1']
    foreach ($key in @('What', 'Source', 'About', 'Thanks')) {
        if (-not ($parts[$key] -is [string]) -or -not $parts[$key].Trim()) { $reasons.Add("page.psd1 has no ${key}: it is written by hand (NugetgoPages.psm1 says what it holds)") }
    }
    if (-not $parts.ContainsKey('Limits')) { $reasons.Add('page.psd1 has no Limits: the differences that are this module''s own, or @() when a person has looked and found none') }
    $known = @('What', 'Source', 'NoGoMod', 'About', 'AboutHead', 'NewCode', 'Limits', 'Tested', 'Thanks', 'Shown', 'Cgo', 'Options', 'Request')
    foreach ($key in $parts.Keys) { if ($known -cnotcontains $key) { $reasons.Add("page.psd1 has '$key', which is no part of the form") } }
    $parts['Program'] = Read-NugetgoPageText $files['program.txt']
    $parts['Output'] = Read-NugetgoPageText $files['output.txt']
    foreach ($key in @('Program', 'Output')) { if (-not $parts[$key].Trim()) { $reasons.Add("$($key.ToLowerInvariant()).txt is empty") } }
    if ($reasons.Count) { return @{ Parts = $null; Reasons = $reasons.ToArray() } }
    @{ Parts = $parts; Reasons = @() }
}

# What the pack knows of the module and its proof. Date is the day of the test comparison; Ran and RanWith the example's run.
function New-NugetgoPageFacts {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)][string]$Id,
        [Parameter(Mandatory)][string]$ModulePath,
        [Parameter(Mandatory)][string]$GoVersion,
        [Parameter(Mandatory)][string]$PackageVersion,
        [Parameter(Mandatory)][string]$ClosureVersion,
        [Parameter(Mandatory)][string]$StdLibGoVersion,
        [Parameter(Mandatory)][string]$RepositoryUrl,
        [Parameter(Mandatory)][string]$LicenseSpdx,
        [string]$Upstream,
        [switch]$Author,
        [int]$Matched,
        [int]$Disclosed,
        [string]$Date,
        [int]$BehaviorRids,
        [string]$Checksum,
        # The commit the tests were compared at, where it is newer than the release the module was converted with.
        [string]$ComparedAt,
        [switch]$ManyProjects
    )
    $facts = @{} + $PSBoundParameters
    foreach ($name in @('Author', 'ManyProjects')) { $facts[$name] = [bool]$facts[$name] }
    $facts['Repository'] = $RepositoryUrl.TrimEnd('/').Split('/')[-1]
    $facts['Tag'] = "nuget-$PackageVersion"
    $facts['HasTests'] = $BehaviorRids -le 0
    if ($facts['HasTests'] -and -not $Date) { throw "the page of $ModulePath needs the day its tests were compared (-Date)" }
    if (-not $Author -and -not $Upstream) { throw "the page of $ModulePath needs its authors (-Upstream), who do not publish this conversion" }
    $facts
}

function Get-NugetgoRecipe($Facts, $Parts, [switch]$Pinned) {
    $folder = $Parts.Source.TrimEnd('/').Split('/')[-1]
    $lines = @("dotnet tool install -g go2cs$(if ($Pinned) { " --version $($Facts.ClosureVersion)" })",
        "git clone --branch $($Facts.GoVersion) $($Parts.Source)", "cd $folder")
    if ($Parts.NoGoMod) { $lines += "go mod init $($Facts.ModulePath)" }
    $lines += "go2cs -recurse=nuget$(if ($Parts.Cgo) { ' -cgo' })$(if ($Parts.Options) { " $($Parts.Options -join ' ')" }) . ../$folder-converted"
    '```' + "`n" + ($lines -join "`n") + "`n" + '```'
}

function Get-NugetgoDifferences($Facts, $Parts, [switch]$Package) {
    $all = @($Parts.Limits) + @(
        'The C# API is the Go API. Methods are extension methods: the package brings the `using` for its own, and the methods of another package need the `using` of its namespace. A pointer is `{0}<T>`, and `.Value` reads through it. A Go string is `@string`. A Go error is a result, not an exception, so check it.' -f [char]0x0436
        'It is usually slower than the Go original ([why](https://go2cs.net/FAQ.html#is-converted-code-slower-than-go)). The speed of this package has not been measured.')
    if (-not $Package) {
        $all += "It is compiled against the ``go.*`` packages of go2cs $($Facts.ClosureVersion). A later release can need a rebuild of this package."
        $all += "The Go standard library in it is that of Go $($Facts.StdLibGoVersion), without the security fixes that Go released later. Review it before any use in production."
    }
    $all | Where-Object { $_ }
}

$script:MoreLinks = '[Limitations](https://go2cs.net/Limitations.html) has the differences in general.'

# Right under the example: what a C# developer needs next, and did not find at the end of the page.
$script:GuideLink = '[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors, pointers, goroutines and channels.'

# Where a visitor reports a fault. The offer to the module's maintainers names an issue too, but one of the repository's own.
$script:Trouble = 'Open an issue at [go2cs](https://github.com/ritchiecarroll/go2cs/issues/new/choose) with a small program, what it prints, and what the same program prints in Go. A fault that the Go module has too belongs to its own project. [Known issues](https://go2cs.net/KnownIssues.html) lists what is known, with ways around it.'

function Get-NugetgoShown($Parts, [string]$Run) {
    $lead = if ($Parts.Shown) { $Parts.Shown } elseif ($Parts.Request) { 'It answers:' } else { 'It prints:' }
    if ($Run) { $lead = Format-NugetgoPageText ($lead.TrimEnd(':') + " ($Run):") }
    $text = ''
    if ($Parts.Request) { $text = "Ask it from another terminal:`n`n" + '```' + "`n$($Parts.Request)`n" + '```' + "`n`n" }
    $text + $lead + "`n`n" + '```text' + "`n$($Parts.Output)`n" + '```'
}

# The package page: the ID, the pack's generated block, and the form. -Block is New-NugetgoGeneratedBlock's text with its fence.
function New-NugetgoPackagePage($Facts, $Parts, [string]$Block) {
    $short = ($Facts.ModulePath -replace '^[^/]+\.[^/]+/', '')
    $about = if ($Parts.AboutHead) { $Parts.AboutHead } else { "About $short" }
    $tested = if ($Facts.HasTests) {
        "Go's own tests of the module, converted to C# and compared test by test with go test on linux/amd64. The Tests badge above has the count for this version, and leads to the report. A disclosed test is one that differs from Go for a known reason, which the report gives."
    } else {
        'The module has no Go tests. Instead, one sample program was run with go run and, converted, with dotnet, on Windows, and on Linux and macOS with both processor architectures. The output was the same, byte for byte, on all five. The Tests badge above leads to the report.'
    }
    $limits = @(Get-NugetgoDifferences $Facts $Parts -Package | ForEach-Object { "- $_" }) -join "`n"
    $page = @("# $($Facts.Id)", $Block, "## $about", $Parts.About,
        '## Install', ('```' + "`ndotnet add package $($Facts.Id)`n" + '```'), 'The package needs .NET 10. It brings the parts of the Go standard library it uses.',
        '## Example', 'A C# program that calls the package:', ('```csharp' + "`n$($Parts.Program)`n" + '```'), (Get-NugetgoShown $Parts), $script:GuideLink,
        '## If something does not work', $script:Trouble,
        '## What was tested', $tested) + @($Parts.Tested) + @(
        '## Differences and limits', $limits, $script:MoreLinks,
        '## Convert it yourself', "With the .NET 10 SDK$(if ($Parts.Cgo) { ', git and a C compiler' } else { ' and git' }) (the tool brings the Go it works with):", (Get-NugetgoRecipe $Facts $Parts),
        '## License and thanks', "The conversion carries the license of the module, $($Facts.LicenseSpdx). $($Parts.Thanks)")
    (@($page | Where-Object { $_ }) -join "`n`n") + "`n"
}

# The repository's main page. -Badges is the generated block's five badges; -Here, -Build and -Made are the kit's own account of
# its files, its build and its conversion; -Notes follows the versions table; -Maintainers is New-NugetgoMaintainersSection's text.
function New-NugetgoRepositoryPage {
    [CmdletBinding()]
    param(
        [Parameter(Mandatory)]$Facts, [Parameter(Mandatory)]$Parts, [Parameter(Mandatory)][string]$Badges,
        [Parameter(Mandatory)][string]$Here, [Parameter(Mandatory)][string]$Build, [Parameter(Mandatory)][string]$Made,
        [Parameter(Mandatory)][string]$License, [string]$Notes, [string]$Maintainers,
        # The day the example was run, on what, and with which package: "run on Linux on 2026-12-27, with ...".
        [Parameter(Mandatory)][string]$ExampleRun
    )
    if (-not $Facts.Author -and -not $Maintainers) { throw "the page of $($Facts.Repository) ends with the offer to the module's maintainers (-Maintainers)" }
    $module = $Facts.ModulePath; $release = $Facts.ClosureVersion
    $unofficial = if ($Facts.Author) { 'It is published by the author of the module, and is not affiliated with or endorsed by the Go project. Go programs should use the original.' }
                  else { "This conversion is unofficial: it is made by the go2cs project, and is not affiliated with or endorsed by $($Facts.Upstream) or the Go project. Go programs should use the original." }
    $for = if ($Parts.NewCode) { "It is for Go code that was converted to C# and uses this module. $($Parts.NewCode)" }
           else { 'It is for Go code that was converted to C# and uses this module, and C# code can call it too.' }
    $tested = if ($Facts.HasTests) {
        @("Go's own tests of the module, converted to C# and compared test by test with ``go test`` on linux/amd64 on $($Facts.Date), with go2cs $release$(if ($Facts.ComparedAt) { " (commit ``$($Facts.ComparedAt)`` for the comparison, which is newer)" }): **$($Facts.Matched) matched, $($Facts.Disclosed) disclosed**. A disclosed test is one that differs from Go for a known reason, which its proof page gives.") + @($Parts.Tested) +
        @('[VALIDATION.md](VALIDATION.md) has the counts for each Go package and links the proof pages. Benchmarks and Go''s runnable examples are not run. The tests have not been compared on Windows or macOS.')
    } else {
        @("The module has no Go tests. Instead, one sample program was run with ``go run`` and, converted, with ``dotnet``, on Windows, and on Linux and macOS with both processor architectures (x64 and arm64), with go2cs ${release}. The output was the same, byte for byte, on all five. [VALIDATION.md](VALIDATION.md) has the runs.") + @($Parts.Tested)
    }
    $versions = @('| | |', '|:--|:--|', "| Go module | ``$module`` $($Facts.GoVersion) |")
    if ($Facts.Checksum) { $versions += "| Checksum | ``$($Facts.Checksum)`` |" }
    $versions += "| NuGet package | $($Facts.PackageVersion), from the tag [$($Facts.Tag)]($($Facts.RepositoryUrl.TrimEnd('/'))/tree/$($Facts.Tag)) |"
    $versions += @("| go2cs | $release |", "| Go standard library | Go $($Facts.StdLibGoVersion) |")
    $where = if ($Facts.ManyProjects) { "The C# projects are then under ``src/$module`` in the output folder, one in the folder of each Go package, and ``dotnet build`` builds each." }
             else { "The C# project is then under ``src/$module`` in the output folder, and ``dotnet build`` builds it." }
    $text = { param($t) if ($t) { Format-NugetgoPageText $t } }
    $page = @("# $($Facts.Repository)", $Badges,
        (& $text "[$module]($($Parts.Source)), $($Parts.What), converted to C# by [go2cs](https://github.com/ritchiecarroll/go2cs) and published on NuGet as [$($Facts.Id)](https://www.nuget.org/packages/$($Facts.Id))."),
        (& $text $unofficial), (& $text $for),
        '## Install', ('```' + "`ndotnet add package $($Facts.Id)`n" + '```'),
        (& $text 'The package needs .NET 10. It brings the parts of the Go standard library it uses, as the `go.*` packages of go2cs.'),
        '## Example', (& $text 'A C# program that calls the package. In a new console project, replace `Program.cs` with it.'),
        ('```csharp' + "`n$($Parts.Program)`n" + '```'), (Get-NugetgoShown $Parts $ExampleRun), (& $text $script:GuideLink),
        '## If something does not work', (& $text $script:Trouble),
        '## What was tested') + @($tested | Where-Object { $_ } | ForEach-Object { & $text $_ }) + @(
        '## Versions', ($versions -join "`n"), (& $text $Notes),
        '## Differences and limits', (@(Get-NugetgoDifferences $Facts $Parts | ForEach-Object { Format-NugetgoPageText $_ '- ' '  ' }) -join "`n"), (& $text $script:MoreLinks),
        '## Convert it yourself', "You need the .NET 10 SDK$(if ($Parts.Cgo) { ', git and a C compiler' } else { ' and git' }). The tool brings the Go it works with.", (Get-NugetgoRecipe $Facts $Parts -Pinned),
        (& $text "$where It can differ from this repository in small things, such as the first lines of each file, which name the version of the module."))
    if ($Parts.NoGoMod) { $page += (& $text 'The module has no `go.mod` file, so the recipe writes one.') }
    $page += @('## What is here', $Here.Trim("`n"), '### Build this source', $Build.Trim("`n"), '### How it was made', $Made.Trim("`n"),
        '## License and thanks', $License.Trim("`n"), (& $text $Parts.Thanks))
    if ($Maintainers) { $page += $Maintainers.Trim("`n") }
    (@($page | Where-Object { $_ }) -join "`n`n") + "`n"
}

# The page's lines that are no part of a fenced code block, with their numbers.
function Get-NugetgoPageLines([string]$Text) {
    $code = $null; $number = 0
    foreach ($line in @($Text -split "`r?`n")) {
        $number++
        if ($line -match '^\s{0,3}(?<f>`{3,}|~{3,})') {
            if (-not $code) { $code = $Matches['f'] } elseif ($line.Trim() -eq $code) { $code = $null }
            continue
        }
        if (-not $code) { [pscustomobject]@{ Number = $number; Text = $line } }
    }
}

# The reasons a page is not in the form: a badge or a section missing, a section twice or out of order, no example or no output
# in it, an install line for another package, and, on the repository's page, no checksum line. No reason means accepted.
function Test-NugetgoPageForm([string]$Text, [ValidateSet('repository', 'package')][string]$Kind, [string]$Id) {
    $reasons = New-Object System.Collections.Generic.List[string]
    $lines = @(Get-NugetgoPageLines $Text)
    $first = @($lines | Where-Object { $_.Text -match '^## ' } | Select-Object -First 1)
    foreach ($badge in $script:Badges) {
        $at = @($lines | Where-Object { $_.Text.Contains("[![$badge](") })
        if (-not $at.Count) { $reasons.Add("the badge '$badge' is missing") }
        elseif ($first.Count -and $at[0].Number -gt $first[0].Number) { $reasons.Add("the badge '$badge' is below the first section") }
    }
    $heads = @($lines | Where-Object { $_.Text -match '^## ' } | ForEach-Object { $_.Text.Substring(3).Trim() })
    $last = -1; $before = ''
    foreach ($section in $script:Sections[$Kind]) {
        $found = @(for ($i = 0; $i -lt $heads.Count; $i++) { if ($heads[$i] -ceq $section) { $i } })
        if (-not $found.Count) { $reasons.Add("the section '$section' is missing"); continue }
        if ($found.Count -gt 1) { $reasons.Add("the section '$section' appears $($found.Count) times") }
        if ($found[0] -lt $last) { $reasons.Add("the section '$section' stands before '$before'") }
        else { $last = $found[0]; $before = $section }
    }
    $example = Get-NugetgoPageExample $Text
    if ($example.Reasons.Count) { $example.Reasons | ForEach-Object { $reasons.Add($_) } }
    if ($Id -and -not [regex]::IsMatch($Text, '(?m)^dotnet add package ' + [regex]::Escape($Id) + '\s*$')) { $reasons.Add("no install line 'dotnet add package $Id'") }
    if ($Kind -eq 'repository' -and -not [regex]::IsMatch($Text, '(?m)^\| Checksum \| `h1:[^`]+` \|\s*$')) { $reasons.Add('the versions have no checksum of the module (| Checksum | `h1:...` |)') }
    $reasons.ToArray()
}

# The example of a finished page: @{ Program; Output; Request; Reasons }, read from the section '## Example'.
function Get-NugetgoPageExample([string]$Text) {
    $none = { param($why) @{ Program = $null; Output = $null; Request = $null; Reasons = @($why) } }
    $page = $Text -replace "`r`n", "`n"
    $section = [regex]::Match($page, '(?ms)^## Example\n(?<body>.*?)(?=^## (?!#)|\z)')
    if (-not $section.Success) { return & $none 'the section ''Example'' is missing, so there is no example to run' }
    $blocks = @([regex]::Matches($section.Groups['body'].Value, '(?ms)^```(?<lang>[a-z]*)\n(?<code>.*?)\n```$'))
    $program = @($blocks | Where-Object { $_.Groups['lang'].Value -eq 'csharp' })
    $output = @($blocks | Where-Object { $_.Groups['lang'].Value -eq 'text' })
    $request = @($blocks | Where-Object { $_.Groups['lang'].Value -eq '' })
    if ($program.Count -ne 1) { return & $none "the example has $($program.Count) C# programs, not one" }
    if ($output.Count -ne 1) { return & $none "the example shows $($output.Count) outputs, not one" }
    @{ Program = $program[0].Groups['code'].Value; Output = $output[0].Groups['code'].Value; Request = $(if ($request.Count) { $request[0].Groups['code'].Value }); Reasons = @() }
}

# Whether a program's output is the one a page shows. A line that is only "..." in the page stands for any lines. Spaces at a
# line's end and blank lines before the first and after the last are not compared: a page does not show them.
function Test-NugetgoPageOutput([string]$Shown, [string]$Printed) {
    $norm = { param($t) @((@(($t -replace "`r`n", "`n") -split "`n" | ForEach-Object { $_.TrimEnd() }) -join "`n").Trim("`n") -split "`n") }
    $want = @(& $norm $Shown | ForEach-Object { if ($_ -ceq '...') { '(?:[^\n]*\n)*?' } else { [regex]::Escape($_) + '\n' } }) -join ''
    [regex]::IsMatch(((& $norm $Printed) -join "`n") + "`n", '\A' + $want + '\z')
}

function Get-NugetgoTextHash([string]$Text) {
    $sha = [System.Security.Cryptography.SHA256]::Create()
    try { (@($sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes(($Text -replace "`r`n", "`n"))) | ForEach-Object { $_.ToString('x2') })) -join '' } finally { $sha.Dispose() }
}

# What a run record holds for: the page's program and output, by hash, and the module's version and go2cs release, as its
# badges state them. The record of an older version's run does not count for a new one.
function Get-NugetgoExampleIdentity([string]$Text) {
    $example = Get-NugetgoPageExample $Text
    if ($example.Reasons.Count) { throw ($example.Reasons -join '; ') }
    $version = [regex]::Match($Text, '/badge/Go_module-@(?<v>[^)]+?)-[0-9A-F]{6}\?').Groups['v'].Value
    $release = [regex]::Match($Text, '/badge/go2cs-@(?<v>[^)]+?)-[0-9A-F]{6}\?').Groups['v'].Value
    if (-not $version -or -not $release) { throw 'the page''s badges name no module version or no go2cs release' }
    [ordered]@{ program = "sha256:$(Get-NugetgoTextHash $example.Program)"; output = "sha256:$(Get-NugetgoTextHash $example.Output)"; module = $version; go2cs = $release }
}

function New-NugetgoExampleRecord([string]$Text, [string]$Day, [string]$Rid, [string]$With) {
    $identity = Get-NugetgoExampleIdentity $Text
    (@('nugetgo page example v1') + @($identity.Keys | ForEach-Object { "$_ $($identity[$_])" }) + @("ran $Day on $Rid with $With") -join "`n") + "`n"
}

# The reasons a page's example does not count as run: no record, or the record of another program or output.
function Test-NugetgoExampleRun([string]$Text, [string]$Record) {
    if (-not $Record) { return @('it has no run on record (run.txt beside the parts, or -ExampleRun): take it out of the page and run it with Invoke-NugetgoPageExample.ps1') }
    if (-not (Test-Path -LiteralPath $Record -PathType Leaf)) { return @("no run record at $Record") }
    $example = Get-NugetgoPageExample $Text
    if ($example.Reasons.Count) { return $example.Reasons }
    $lines = @((Read-NugetgoPageText $Record) -split "`n")
    if ($lines[0] -cne 'nugetgo page example v1') { return @("$Record is no run record") }
    $identity = Get-NugetgoExampleIdentity $Text
    $words = @{ program = 'program'; output = 'output'; module = 'version of the module'; go2cs = 'go2cs release' }
    @($identity.Keys | Where-Object { $lines -cnotcontains "$_ $($identity[$_])" } | ForEach-Object { "the record $Record is of another $($words[$_]) than the page's" })
}

Export-ModuleMember -Function Read-NugetgoPageText, Test-NugetgoPageOutput, New-NugetgoExampleRecord, Test-NugetgoExampleRun, Read-NugetgoPageParts, New-NugetgoPageFacts, New-NugetgoPackagePage, New-NugetgoRepositoryPage, Test-NugetgoPageForm, Get-NugetgoPageExample, Format-NugetgoPageText
