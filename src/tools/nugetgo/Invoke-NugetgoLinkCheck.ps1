<#
.SYNOPSIS
    Opens every link of every page of the given kits once, from outside: the last check before a PIN session.

.DESCRIPTION
    A page of a published package cannot be corrected, only replaced by the next revision. The 1.26.12.1 set went out with links to
    disclosure files that master did not have yet (COORD, 2026-12-28). So each kit's pages are read, the ones of conversion/ and the
    README inside the release package, and every address on them is opened once, without credentials, as a reader's browser
    does. A link inside the kit has to name a file or a heading that is there.

    It runs when master, the conversion repositories and their tags stand, and before the sheet is signed. It needs the open
    internet: a session whose network allows some hosts only reads the others as dead.

.PARAMETER Kit
    Kit folders (KIT.md, conversion/, nupkg/).
.PARAMETER Ref
    Kit refs of this clone, such as origin/claude/c2-nugetgo-1261202-uuid; a pattern with * takes every ref that matches.
.EXAMPLE
    pwsh -NoProfile -File src/tools/nugetgo/Invoke-NugetgoLinkCheck.ps1 -Ref 'origin/claude/c2-nugetgo-1261202-*'

    Exit code 0 when no link is dead. "after the push" lists the kits' own package pages that nuget.org does not have yet.
#>
#Requires -Version 7.0
[CmdletBinding()]
param([string[]]$Kit = @(), [string[]]$Ref = @(), [int]$TimeoutSeconds = 30)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoLinks.psm1') -Force
Add-Type -AssemblyName System.IO.Compression.FileSystem
# Under pwsh -File a list arrives as one comma-joined string.
$Kit = @($Kit | ForEach-Object { $_ -split ',' } | Where-Object { $_ }); $Ref = @($Ref | ForEach-Object { $_ -split ',' } | Where-Object { $_ })
$temp = Join-Path ([System.IO.Path]::GetTempPath()) ('nugetgo-links-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $temp | Out-Null
$client = $null
try {
    foreach ($name in $Ref) {
        $refs = @(git for-each-ref --format='%(refname:short)' "refs/remotes/$name" "refs/heads/$name")
        if ($LASTEXITCODE -or -not $refs.Count) { throw "no ref $name in this clone: fetch it first" }
        foreach ($one in $refs) {
            # A rehearsal's ref (mousetrap's int1) holds a package alone and no pages.
            if (-not @(git ls-tree --name-only $one conversion).Count) { "skipped  $one has no conversion/"; continue }
            $folder = Join-Path $temp ($one -replace '[/\\]', '_')
            git archive --format=zip -o "$folder.zip" $one; if ($LASTEXITCODE) { throw "git archive $one exited $LASTEXITCODE" }
            [System.IO.Compression.ZipFile]::ExtractToDirectory("$folder.zip", $folder); $Kit += $folder
        }
    }
    if (-not $Kit.Count) { throw 'no kit: give -Kit or -Ref' }
    $pages = [System.Collections.Generic.List[object]]::new(); $ids = @()
    foreach ($folder in $Kit) {
        $root = (Resolve-Path -LiteralPath (Join-Path $folder 'conversion')).Path; $package = @(Get-ChildItem (Join-Path $folder 'nupkg/release') -Filter *.nupkg)
        if ($package.Count -ne 1) { throw "$folder has $($package.Count) release packages, not 1" }
        $ids += $package[0].BaseName
        # Nothing under the module's own folders is a page of ours, but nuget/README.md, which is the package's below.
        foreach ($file in Get-ChildItem -LiteralPath $root -Recurse -Filter *.md -File | Where-Object { $_.DirectoryName -eq $root -or [System.IO.File]::ReadAllText($_.FullName).Contains("matched $([char]0xB7) ") }) {
            $pages.Add([pscustomobject]@{ Name = "$($package[0].BaseName): $([System.IO.Path]::GetRelativePath($root, $file.FullName))"; Text = [System.IO.File]::ReadAllText($file.FullName); Folder = $file.DirectoryName; Alone = $false })
        }
        $zip = [System.IO.Compression.ZipFile]::OpenRead($package[0].FullName)
        try { $reader = [System.IO.StreamReader]::new($zip.GetEntry('README.md').Open()); try { $text = $reader.ReadToEnd() } finally { $reader.Dispose() } } finally { $zip.Dispose() }
        $pages.Add([pscustomobject]@{ Name = "$($package[0].BaseName): the package page"; Text = $text; Folder = $root; Alone = $true })
    }
    $handler = [System.Net.Http.HttpClientHandler]::new(); $handler.UseCookies = $false
    $client = [System.Net.Http.HttpClient]::new($handler); $client.Timeout = [timespan]::FromSeconds($TimeoutSeconds)
    [void]$client.DefaultRequestHeaders.TryAddWithoutValidation('User-Agent', 'nugetgo-link-check')
    # A busy or failing server is asked again, up to four times; a plain "not found" is an answer. A host that never answered is
    # asked once for each of its other addresses.
    $silent = [System.Collections.Generic.HashSet[string]]::new()
    $status = {
        param($address)
        $code = 0; $site = ([uri]$address).Host
        foreach ($try in 1..$(if ($silent.Contains($site)) { 1 } else { 4 })) {
            try { $answer = $client.GetAsync($address, [System.Net.Http.HttpCompletionOption]::ResponseHeadersRead).GetAwaiter().GetResult(); $code = [int]$answer.StatusCode; $answer.Dispose() } catch { $code = 0 }
            if ($code -and $code -ne 429 -and $code -lt 500) { break }
            if ($try -lt 4 -and -not $silent.Contains($site)) { Start-Sleep -Seconds (5 * $try) }
        }
        if ($code) { [void]$silent.Remove($site) } else { [void]$silent.Add($site) }
        $code
    }.GetNewClosure()
    $read = @(Test-NugetgoKitLinks $pages $ids $status)
    $dead = @($read | Where-Object { $_.Reason -and -not $_.Pending }); $pending = @($read | Where-Object Pending)
    foreach ($link in $dead) { "DEAD  $($link.Link)  ($($link.Reason))"; $link.Pages | ForEach-Object { "        on $_" } }
    foreach ($link in $pending) { "after the push  $($link.Link)" }
    "$($Kit.Count) kit(s), $($pages.Count) page(s), $($read.Count) link(s): $($dead.Count) dead, $($pending.Count) after the push"
}
finally { if ($client) { $client.Dispose() }; Remove-Item -Recurse -Force -LiteralPath $temp -ErrorAction SilentlyContinue }
if ($dead.Count) { exit 1 }
exit 0
