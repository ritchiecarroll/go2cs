<#
.SYNOPSIS
    The suite of NugetgoLinks.psm1: which links a page has, and which of them lead nowhere. It opens no address.
#>
#Requires -Version 5.1
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoLinks.psm1') -Force
$ran = 0; $failed = 0
function Check([string]$name, [bool]$ok, [string]$detail = '') {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name  $detail" }
}
function Same([string]$name, [string[]]$want, [string[]]$got) { Check $name (($want -join '|') -ceq ($got -join '|')) "want $($want -join ' '), got $($got -join ' ')" }

$fence = '```'
Same 'a link, an image inside a link, an angle address and an href are found, each once' @('https://a.example/badge.svg', 'https://a.example', 'LICENSE', 'https://b.example/x', 'https://c.example') `
    (Get-NugetgoPageLinks "[![x](https://a.example/badge.svg)](https://a.example) [l](LICENSE) <https://b.example/x> <a href=`"https://c.example`">c</a> [again](https://a.example)")
Same 'a title after the address is not part of it' @('https://a.example/x') (Get-NugetgoPageLinks '[x](https://a.example/x "a title")')
Same 'code holds no link, in a fence, inline or in a comment' @('real.md') (Get-NugetgoPageLinks "$fence`n[a](one.md)`n$fence`n| ``TestX/[a](two.md)`` | [r](real.md) |`n<!-- [b](three.md) -->`n")
Same 'a fence that holds a shorter fence ends at its own' @('after.md') (Get-NugetgoPageLinks "$fence``md`n$fence`n[a](one.md)`n$fence`n$fence```n[b](after.md)")
Same 'the anchors are the slugs of the headings and the marks' @('disclosed-divergences', 'is-it-c-code', 'mark') (Get-NugetgoPageAnchors "## Disclosed divergences`n### Is it [C#](x.md) code?`n<a id=`"mark`"></a>")

$folder = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-links-suite-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory (Join-Path $folder 'internal') -Force | Out-Null
try {
    Set-Content -LiteralPath (Join-Path $folder 'index.md') -Value '# Proof', '## Disclosed divergences'
    Set-Content -LiteralPath (Join-Path $folder 'internal/one.md') -Value '# One'
    Check 'a file beside the page is there' (-not (Test-NugetgoLocalLink 'internal/one.md' '' $folder))
    Check 'a missing file is named' ((Test-NugetgoLocalLink 'internal/two.md' '' $folder) -ceq 'no file internal/two.md beside the page')
    Check 'a heading of another page is there' (-not (Test-NugetgoLocalLink 'index.md#disclosed-divergences' '' $folder))
    Check 'a heading that another page lacks is named' ((Test-NugetgoLocalLink 'index.md#limits' '' $folder) -ceq 'no heading for #limits in index.md')
    Check 'a heading of the page itself is there' (-not (Test-NugetgoLocalLink '#versions' '## Versions' $folder))
    Check 'a heading that the page itself lacks is named' ((Test-NugetgoLocalLink '#versions' '## Other' $folder) -ceq 'no heading for #versions on this page')
    Check 'a relative link on the package page is refused, the file there or not' ((Test-NugetgoLocalLink 'index.md' '' $folder -Alone) -ceq 'a relative link on a page that is shown alone')

    $opened = New-Object System.Collections.Generic.List[string]
    $codes = @{ 'https://live.example/a' = 200; 'https://moved.example' = 301; 'https://gone.example' = 404; 'https://www.nuget.org/packages/own.one' = 404; 'https://www.nuget.org/packages/other' = 404 }
    $status = { param($address) $opened.Add($address); [int]$codes[$address] }.GetNewClosure()
    $pages = @(
        [pscustomobject]@{ Name = 'one'; Text = '[a](https://live.example/a#x) [b](https://gone.example) [c](https://www.nuget.org/packages/own.one) [m](mailto:x)'; Folder = $folder; Alone = $false }
        [pscustomobject]@{ Name = 'two'; Text = '[a](https://live.example/a) [b](https://gone.example) [d](https://moved.example) [e](https://www.nuget.org/packages/other) [f](https://silent.example) [g](index.md)'; Folder = $folder; Alone = $true })
    $read = @(Test-NugetgoKitLinks $pages @('own.one') $status)
    Check 'each address is opened once, over all pages and anchors' ($opened.Count -eq 6 -and @($opened | Select-Object -Unique).Count -eq 6) "opened $($opened -join ' ')"
    Same 'the dead links, with their reasons' @('index.md: a relative link on a page that is shown alone', 'https://gone.example: HTTP 404', 'https://www.nuget.org/packages/other: HTTP 404', 'https://silent.example: no answer') `
        @($read | Where-Object { $_.Reason -and -not $_.Pending } | ForEach-Object { "$($_.Link): $($_.Reason)" })
    Same 'a dead link names every page it is on' @('one', 'two') @(($read | Where-Object { $_.Link -eq 'https://gone.example' }).Pages)
    Same 'a kit''s own package that nuget.org does not have yet comes after the push' @('https://www.nuget.org/packages/own.one') @($read | Where-Object Pending | ForEach-Object { $_.Link })
}
finally { Remove-Item -Recurse -Force -LiteralPath $folder }
Write-Host "ran $ran, failed $failed"
exit $failed
