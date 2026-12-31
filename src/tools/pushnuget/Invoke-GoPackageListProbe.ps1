<#
.SYNOPSIS
    Which of nuget.org's version lists lack a release, as this machine is served them.

.DESCRIPTION
    A restore reads a package's version list before the package. On 2026-12-30 two hosted runners were served lists without go.*
    1.26.12.2, three days after its publish, and stopped with NU1102 (run 52801655627); an hour later no list was old. So on release
    day this asks for the list of every go.* package, and prints each one without the version, with Last-Modified, Age and X-Cache.
    The headers are those the NuGet client of the .NET SDK sends, read from a restore against a local server. A second pass asks for
    the missing ones without compression, since the two are cached apart. A list that is old for one request may be new for the
    next: run it at more than one place. It reports and never fails: the exit code is 0.

.PARAMETER Version
    The release to look for, such as 1.26.12.3.
.PARAMETER IdsFile
    The package IDs, one a line. The packages of go2cs-stdlib.slnx when not given.
.PARAMETER Out
    A file for the IDs whose list lacks the version, one a line.
.EXAMPLE
    ./src/tools/pushnuget/Invoke-GoPackageListProbe.ps1 -Version 1.26.12.3
#>
#Requires -Version 7.0
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Version, [string]$IdsFile, [string]$Out)

$ErrorActionPreference = 'Stop'
$found = @()
try {
    if ($IdsFile) { $ids = @(Get-Content -LiteralPath $IdsFile | Where-Object { $_ }) }
    else {
        $src = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
        $ids = @(foreach ($match in [regex]::Matches([System.IO.File]::ReadAllText((Join-Path $src 'go2cs-stdlib.slnx')), '<Project Path="([^"]+\.csproj)"')) {
            $project = Join-Path $src $match.Groups[1].Value
            if ([System.IO.File]::ReadAllText($project) -match '<IsPackable>false</IsPackable>') { continue }
            switch ([System.IO.Path]::GetFileNameWithoutExtension($project)) { 'golib' { 'go.lib' } 'go2cs-gen' { 'go.gen' } default { "go.$_" } }
        })
    }
    $system = if ($IsWindows) { 'WINDOWS' } elseif ($IsMacOS) { 'DARWIN' } else { 'LINUX' }
    $agent = "NuGet .NET Core MSBuild Task/7.9.1 ($system)"
    $ask = {
        param($id, $agent, $encoding, $release)
        $header = { param($r, $name) $v = $null; if ($r.Headers.TryGetValues($name, [ref]$v) -or $r.Content.Headers.TryGetValues($name, [ref]$v)) { $v -join ',' } else { '-' } }
        $client = [System.Net.Http.HttpClient]::new([System.Net.Http.HttpClientHandler]@{ AutomaticDecompression = 'None' }); $client.Timeout = [TimeSpan]::FromSeconds(15)
        try {
            $request = [System.Net.Http.HttpRequestMessage]::new('GET', "https://api.nuget.org/v3-flatcontainer/$id/index.json")
            [void]$request.Headers.TryAddWithoutValidation('User-Agent', $agent)
            if ($encoding) { [void]$request.Headers.TryAddWithoutValidation('Accept-Encoding', $encoding) }
            $r = $client.SendAsync($request).GetAwaiter().GetResult()
            if ([int]$r.StatusCode -ne 200) { return [pscustomobject]@{ Id = $id; Has = $null; Last = '?'; Text = "HTTP $([int]$r.StatusCode)" } }
            $body = $r.Content.ReadAsStreamAsync().GetAwaiter().GetResult(); $kind = & $header $r 'Content-Encoding'
            $plain = switch ($kind) { 'gzip' { [System.IO.Compression.GZipStream]::new($body, 'Decompress') } 'deflate' { [System.IO.Compression.ZLibStream]::new($body, 'Decompress') } default { $body } }
            $versions = @(([System.IO.StreamReader]::new($plain).ReadToEnd() | ConvertFrom-Json).versions)
            [pscustomobject]@{ Id = $id; Has = $versions -contains $release; Last = $versions[-1]; Text = "HTTP $([int]$r.StatusCode) $kind, Last-Modified $(& $header $r 'Last-Modified'), Age $(& $header $r 'Age'), X-Cache $(& $header $r 'X-Cache'), Date $(& $header $r 'Date')" }
        }
        catch { [pscustomobject]@{ Id = $id; Has = $null; Last = '?'; Text = "no answer: $($_.Exception.Message)" } }
        finally { $client.Dispose() }
    }
    $text = $ask.ToString()
    $clock = [System.Diagnostics.Stopwatch]::StartNew()
    $first = @($ids | ForEach-Object -ThrottleLimit 24 -Parallel { & ([scriptblock]::Create($using:text)) $_ $using:agent 'gzip, deflate' $using:Version })
    $missing = @($first | Where-Object { $_.Has -eq $false } | Sort-Object Id); $silent = @($first | Where-Object { $null -eq $_.Has })
    Write-Host "PROBE as the NuGet client (gzip, deflate): $($ids.Count) lists asked, $($missing.Count) without $Version, $($silent.Count) without an answer, $([int]$clock.Elapsed.TotalSeconds) s"
    foreach ($each in $missing) { Write-Host "PROBE   $($each.Id): last $($each.Last); $($each.Text)" }
    foreach ($each in $silent) { Write-Host "PROBE   $($each.Id): $($each.Text)" }
    if ($missing.Count) {
        $second = @($missing.Id | ForEach-Object -ThrottleLimit 24 -Parallel { & ([scriptblock]::Create($using:text)) $_ $using:agent '' $using:Version } | Sort-Object Id)
        Write-Host "PROBE those again without compression: $(@($second | Where-Object { $_.Has -eq $false }).Count) of $($second.Count) without $Version"
        foreach ($each in $second) { Write-Host "PROBE   $($each.Id): last $($each.Last); $($each.Text)" }
    }
    $found = @($missing.Id)
}
catch { Write-Host "PROBE did not finish: $($_.Exception.Message)" }
if ($Out) { [System.IO.File]::WriteAllLines($Out, [string[]]$found) }
exit 0
