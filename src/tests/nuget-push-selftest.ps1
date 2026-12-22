<#
.SYNOPSIS
    Guards the release's push (src/_nugetpush.ps1) against a MOCK NuGet feed, so it is exercised without a real one.

.DESCRIPTION
    Serves a v3 service index, a flat container and a publish endpoint from an HttpListener on 127.0.0.1, and pushes
    FABRICATED packages to it through Invoke-GoNuGetPush, the function push-nuget.ps1 -Push and release-nuget.ps1's
    Phase 3 both call. Nothing reaches a real feed and nothing is published.

      quota      five packages, one already published; the feed refuses the third PUT with 403 Quota Exceeded and
                 Retry-After 7 (the 1.26.10.1 failure) -> the published one is never PUT, the push waits exactly 7 s
                 (recorded, not slept), says when it resumes, pushes the refused package again, and finishes: 4 pushed
      resume     the same five again -> 0 PUTs, 5 already published (the re-run IS the resume)
      normalized a package versioned x.y.z.0 that the flat container keys as x.y.z -> found published, not PUT
      conflict   the feed answers 409 for a version its flat container does not list yet -> not refused, and counted
                 apart from the published ones; the run after the feed lists it counts it as published
      refused    403 with NO Retry-After (a bad API key) -> throws, naming the package and the count pushed before it
      stop       -StopOnRateLimit: 403 with Retry-After 2489 -> throws at once with the UTC resume time, no wait; the
                 same call again (the resume) PUTs only the refused package
      server     503 with Retry-After 3 -> waited out and pushed; then five 500s with none -> throws, naming the package
      not taken  a 200 or a 204 to a PUT -> not counted as pushed: pushed again, and five in a row throw
      redirect   a 307 to a PUT -> never followed: the other address gets no request, and five in a row throw
      body wait  a 500 whose body says "retry after 4" -> waited out; a 408 -> asked again
      bad key    an API key with a line break -> refused before anything is sent, the key not printed
      odd answers  a 304, a 503 or a 502 with no Retry-After, or a dropped connection, on any request -> asked again and
                 the push goes on; five in a row for the published check -> throws before the package is PUT
      order      Get-GoNuGetPushOrder: go.lib and go.gen first; the go2cs dotnet tool's go2cs.<rid> packages before the
                 go2cs package that names them, which goes last
      resume-foreign  release-nuget.ps1 -ResumePush over a folder holding a package of another version -> refused by
                 name, nothing PUT, version.props untouched
      resume-off-record  release-nuget.ps1 -ResumePush with HEAD a revert of the record commit (its subject contains
                 the record's) -> refused at Phase 3 before the confirmation, nothing PUT, nothing published
      resume-amended  release-nuget.ps1 -ResumePush with HEAD the record AMENDED (same subject, another hash than the
                 go2cs-record-commit.txt beside the packages) -> refused at Phase 3, nothing PUT, nothing published
      resume-release  release-nuget.ps1 -ResumePush, end to end, over three packages of the release (one published, a
                 403 with Retry-After 1 on the first PUT) -> exit 0, 2 pushed + 1 skipped + 1 wait, version.props
                 byte-identical (no re-bump), the published one never PUT

    The four release-nuget cases run a scratch copy of release-nuget.ps1 and the files it reads (global.json,
    _paths.ps1, Directory.Build.props, _nugetpush.ps1, _nugetfeed.ps1, version.props, and a no-op gencorpusrelease for Phase 4) in a
    child of this PowerShell, so they need dotnet and go on PATH, as a release does.

    Exit 0 clean, 1 on any violation. Writes only under the host's temp directory.
#>
#Requires -Version 5.1
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'

# This PowerShell, found by edition under $PSHOME and never by the process path: a pwsh installed as a .NET global
# tool runs as the dotnet host, so (Get-Process -Id $PID).Path names dotnet and the child would run as
# `dotnet -NoProfile ...` (BOARD 2026-10-27; check-no-regression.ps1 resolves its child shell the same way).
$shellName = if ($PSVersionTable.PSEdition -eq 'Core') { 'pwsh' } else { 'powershell' }
$pwshPath = @((Join-Path $PSHOME "$shellName.exe"), (Join-Path $PSHOME $shellName)) |
    Where-Object { Test-Path -LiteralPath $_ -PathType Leaf } | Select-Object -First 1
if (-not $pwshPath) { Write-Host "nuget-push selftest: cannot locate '$shellName' under `$PSHOME ($PSHOME)"; exit 1 }
. (Join-Path $PSScriptRoot '../_nugetpush.ps1')
Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem

$failures = New-Object System.Collections.Generic.List[string]
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("nuget-push-selftest-" + [System.Guid]::NewGuid().ToString('N').Substring(0, 8))
New-Item -ItemType Directory -Path $work | Out-Null

function Check([bool] $Condition, [string] $Message) { if (-not $Condition) { $failures.Add($Message) } }

function New-FakePackage([string] $Id, [string] $Version, [string] $Dir = $work) {
    $path = Join-Path $Dir "$Id.$Version.nupkg"
    $zip = [System.IO.Compression.ZipFile]::Open($path, 'Create')
    try {
        $writer = New-Object System.IO.StreamWriter($zip.CreateEntry("$Id.nuspec").Open())
        try {
            $writer.Write("<?xml version=`"1.0`" encoding=`"utf-8`"?><package xmlns=`"http://schemas.microsoft.com/packaging/2013/05/nuspec.xsd`"><metadata><id>$Id</id><version>$Version</version></metadata></package>")
        }
        finally { $writer.Dispose() }
    }
    finally { $zip.Dispose() }
    Get-Item $path
}

# ---- The mock feed ------------------------------------------------------------------------------------------------
# State shared with the listener's runspace. Published holds "<id>/<version>" in the flat container's own spelling;
# Script is a queue of answers for the next PUTs (an empty queue accepts and publishes; -1 drops the connection); Reads
# is one for the next GETs (0, and an empty queue, answer truthfully); Puts logs every PUT, and Moved every request that
# followed a redirect to /moved/.
$probe = New-Object System.Net.Sockets.TcpListener([System.Net.IPAddress]::Loopback, 0)
$probe.Start(); $port = $probe.LocalEndpoint.Port; $probe.Stop()
$prefix = "http://127.0.0.1:$port/"

$state = [hashtable]::Synchronized(@{
    Prefix    = $prefix
    Published = [hashtable]::Synchronized(@{})
    Script    = [System.Collections.ArrayList]::Synchronized((New-Object System.Collections.ArrayList))
    Reads     = [System.Collections.ArrayList]::Synchronized((New-Object System.Collections.ArrayList))
    Puts      = [System.Collections.ArrayList]::Synchronized((New-Object System.Collections.ArrayList))
    Moved     = [System.Collections.ArrayList]::Synchronized((New-Object System.Collections.ArrayList))
    Errors    = [System.Collections.ArrayList]::Synchronized((New-Object System.Collections.ArrayList))
})

$listener = New-Object System.Net.HttpListener
$listener.Prefixes.Add($prefix)
$listener.Start()

$feed = [powershell]::Create()
[void]$feed.AddScript({
    param($Listener, $State)
    Add-Type -AssemblyName System.IO.Compression

    # The flat container's version spelling, written independently of the code under test: a fourth part of 0 drops.
    function FlatVersion([string] $Version) { ($Version -replace '^(\d+\.\d+\.\d+)\.0$', '$1').ToLowerInvariant() }

    function Respond($Context, [int] $Status, [string] $Body, [hashtable] $Headers) {
        $Context.Response.StatusCode = $Status
        if ($Headers) { foreach ($k in $Headers.Keys) { $Context.Response.Headers.Add($k, $Headers[$k]) } }
        $bytes = [System.Text.Encoding]::UTF8.GetBytes($Body)
        $Context.Response.OutputStream.Write($bytes, 0, $bytes.Length)
        $Context.Response.Close()
    }

    while ($Listener.IsListening) {
        try { $context = $Listener.GetContext() } catch { break }

        try {
            $request = $context.Request
            $path = $request.Url.AbsolutePath

            # A scripted status for the next read, ahead of its real answer; 0 lets that read through.
            if ($request.HttpMethod -eq 'GET' -and $State.Reads.Count -gt 0) {
                $read = $State.Reads[0]
                $State.Reads.RemoveAt(0)
                if ($read -ne 0) { Respond $context $read '' $null; continue }
            }

            if ($request.HttpMethod -eq 'GET' -and $path -eq '/v3/index.json') {
                Respond $context 200 ('{"version":"3.0.0","resources":[' +
                    '{"@id":"' + $State.Prefix + 'api/v2/package","@type":"PackagePublish/2.0.0"},' +
                    '{"@id":"' + $State.Prefix + 'flat/","@type":"PackageBaseAddress/3.0.0"}]}') $null
            }
            elseif ($request.HttpMethod -eq 'GET' -and $path -match '^/flat/([^/]+)/([^/]+)/([^/]+)\.nuspec$') {
                if ($State.Published.ContainsKey("$($Matches[1])/$($Matches[2])")) { Respond $context 200 '<package/>' $null }
                else { Respond $context 404 '' $null }
            }
            elseif ($path -eq '/moved/') {
                [void]$State.Moved.Add("$($request.HttpMethod), key '$($request.Headers['X-NuGet-ApiKey'])'")
                Respond $context 201 '' $null
            }
            elseif ($request.HttpMethod -eq 'PUT' -and $path -eq '/api/v2/package/') {
                # The package is the multipart body's one part: between the end of its headers and the closing boundary.
                $buffer = New-Object System.IO.MemoryStream
                $request.InputStream.CopyTo($buffer)
                $bytes = $buffer.ToArray()
                $latin = [System.Text.Encoding]::GetEncoding(28591)
                $text = $latin.GetString($bytes)
                $boundary = [regex]::Match($request.ContentType, 'boundary="?([^";]+)"?').Groups[1].Value
                $start = $text.IndexOf("`r`n`r`n") + 4
                $end = $text.IndexOf("`r`n--$boundary", $start)
                $zip = New-Object System.IO.Compression.ZipArchive((New-Object System.IO.MemoryStream(, $latin.GetBytes($text.Substring($start, $end - $start)))))
                $reader = New-Object System.IO.StreamReader(@($zip.Entries | Where-Object { $_.Name -like '*.nuspec' })[0].Open())
                $nuspec = [xml]$reader.ReadToEnd()
                $reader.Dispose(); $zip.Dispose()

                $id = "$($nuspec.package.metadata.id)"
                $version = "$($nuspec.package.metadata.version)"
                [void]$State.Puts.Add("$id $version")

                $answer = $null
                if ($State.Script.Count -gt 0) { $answer = $State.Script[0]; $State.Script.RemoveAt(0) }

                if ($null -ne $answer -and $answer.Status -eq -1) {
                    # An answer cut off in its body. Aborting before the first byte is a clean 200 under .NET on Linux.
                    $context.Response.ContentLength64 = 100
                    $context.Response.OutputStream.Write((New-Object byte[] 10), 0, 10)
                    $context.Response.OutputStream.Flush()
                    $context.Response.Abort()
                }
                elseif ($null -eq $answer -or $answer.Status -in 201, 202) {
                    $State.Published["$($id.ToLowerInvariant())/$(FlatVersion $version)"] = $true
                    Respond $context $(if ($answer) { $answer.Status } else { 201 }) '' $null
                }
                else {
                    Respond $context $answer.Status $answer.Body $answer.Headers
                }
            }
            else {
                [void]$State.Errors.Add("unrouted request: $($request.HttpMethod) $path")
                Respond $context 404 '' $null
            }
        }
        catch {
            [void]$State.Errors.Add("$_")
            try { $context.Response.StatusCode = 500; $context.Response.Close() } catch { }
        }
    }
}).AddArgument($listener).AddArgument($state)
$feedRun = $feed.BeginInvoke()

$source = "${prefix}v3/index.json"
$recordedWaits = New-Object System.Collections.Generic.List[int]
$recordWait = { param([int]$Seconds) $recordedWaits.Add($Seconds) }.GetNewClosure()

function Invoke-Case([System.IO.FileInfo[]] $Packages, [switch] $Stop) {
    # Write-Host is the information stream (6): its records are the console text, and the one other object is the summary.
    $records = @(& { Invoke-GoNuGetPush -Packages $Packages -Source $source -ApiKey 'selftest-key' -Sleep $recordWait -StopOnRateLimit:$Stop } 6>&1)
    $info = [System.Management.Automation.InformationRecord]
    $summary = @($records | Where-Object { $_ -isnot $info }) | Select-Object -Last 1
    [pscustomobject]@{ Summary = $summary; Text = (@($records | Where-Object { $_ -is $info } | ForEach-Object { "$($_.MessageData)" }) -join "`n") }
}

try {
    # A version no go2cs release can carry (a release is <Go release>.<counter>, and Go is 1.x). The release-nuget cases
    # below push the tree's own version.props release through this same mock, whose Published set every case shares;
    # an in-process version equal to that release marked go.lib and go.gen published before they ran, so resume-release
    # skipped both (the i7's batch-180 gate, once version.props reached 1.26.10.2).
    $version = '0.0.0.1'
    $packages = @('go.lib', 'go.gen', 'go.a', 'go.b', 'go.c' | ForEach-Object { New-FakePackage $_ $version })

    # ---- order ----------------------------------------------------------------------------------------------------
    $orderDir = Join-Path $work 'order'
    New-Item -ItemType Directory -Path $orderDir | Out-Null
    $unordered = @('go2cs', 'go.a', 'go2cs.win-x64', 'go.gen', 'go2cs.linux-arm64', 'go.lib' | ForEach-Object { New-FakePackage $_ $version $orderDir })
    $ordered = @(Get-GoNuGetPushOrder $unordered | ForEach-Object { $_.Name -replace "\.$([regex]::Escape($version))\.nupkg$", '' })
    Check (($ordered -join ',') -eq 'go.gen,go.lib,go.a,go2cs.win-x64,go2cs.linux-arm64,go2cs') "order: $($ordered -join ', '); want go.gen, go.lib, go.a, go2cs.win-x64, go2cs.linux-arm64, go2cs"

    # ---- cgo ------------------------------------------------------------------------------------------------------
    # A -Cgo pack (nugetgo-pack.ps1 -Cgo: its build/<id>.targets carries NUGETGOCGO001) is refused before anything is
    # PUT, until the run-time RID check (A6, cgo-against-go.* INC 3) lands (COORD's ruling (a), condition 3). Both
    # routes: the http feed and a folder feed.
    $cgoDir = Join-Path $work 'cgo'
    New-Item -ItemType Directory -Path $cgoDir | Out-Null
    $plain = New-FakePackage 'nugetgo.plain' $version $cgoDir
    $cgoPack = New-FakePackage 'nugetgo.cgo' $version $cgoDir
    $zip = [System.IO.Compression.ZipFile]::Open($cgoPack.FullName, 'Update')
    try {
        $writer = New-Object System.IO.StreamWriter($zip.CreateEntry('build/nugetgo.cgo.targets').Open())
        try { $writer.Write('<Project><Target Name="G"><Error Code="NUGETGOCGO001" Text="x" /></Target></Project>') } finally { $writer.Dispose() }
    }
    finally { $zip.Dispose() }
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($plain, $cgoPack)) } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'nugetgo\.cgo' -and $thrown -match 'A6') "cgo: a -Cgo pack without the a6 note was not refused by name, with A6: $thrown"
    Check ($state.Puts.Count -eq 0) "cgo: $($state.Puts.Count) package(s) were PUT before the refusal: $(@($state.Puts) -join ', ')"
    $folderFeed = Join-Path $work 'cgo-folder-feed'
    New-Item -ItemType Directory -Path $folderFeed | Out-Null
    $thrown = $null
    try { [void](Invoke-GoNuGetPush -Packages @($plain, $cgoPack) -Source $folderFeed -ApiKey 'selftest-key') } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'nugetgo\.cgo') "cgo: a folder feed took a -Cgo pack: $thrown"
    Check (@(Get-ChildItem -LiteralPath $folderFeed -Recurse -File).Count -eq 0) "cgo: the folder feed holds $(@(Get-ChildItem -LiteralPath $folderFeed -Recurse -File).Count) file(s) after the refusal"
    # The second key (P3's INC 2b read, NIT 4): no guard file, but lib/ a reference assembly beside runtimes/.
    function Add-FakeEntry([System.IO.FileInfo]$Package, [string]$Name, [string]$Text) {
        $zip = [System.IO.Compression.ZipFile]::Open($Package.FullName, 'Update')
        try { $w = New-Object System.IO.StreamWriter($zip.CreateEntry($Name).Open()); try { $w.Write($Text) } finally { $w.Dispose() } }
        finally { $zip.Dispose() }
    }
    $refLayout = New-FakePackage 'nugetgo.reflayout' $version $cgoDir
    Add-FakeEntry $refLayout 'lib/net10.0/A.dll' 'MZ...System.Runtime.CompilerServices ReferenceAssemblyAttribute...'
    Add-FakeEntry $refLayout 'runtimes/win-x64/lib/net10.0/A.dll' 'MZ...an implementation...'
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($refLayout)) } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'nugetgo\.reflayout') "cgo: a package whose lib/ is a reference assembly beside runtimes/ was not refused: $thrown"
    Check ($state.Puts.Count -eq 0) "cgo: the reference-layout package was PUT"
    # Its control: the go.* RID-specific layout, an implementation in lib/ beside runtimes/, pushes.
    $implLayout = New-FakePackage 'nugetgo.impllayout' $version $cgoDir
    Add-FakeEntry $implLayout 'lib/net10.0/A.dll' 'MZ...an implementation...'
    Add-FakeEntry $implLayout 'runtimes/win-x64/lib/net10.0/A.dll' 'MZ...an implementation...'
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($implLayout)) } catch { $thrown = "$_" }
    Check ($null -eq $thrown -and $state.Puts.Count -eq 1) "cgo: the control (an implementation in lib/ beside runtimes/) did not push: $thrown; PUTs $($state.Puts.Count)"
    # COORD's push-lift ruling (a): a -Cgo pack whose go2cs/source-metadata.txt records A6 ("# a6: ", written only over a
    # go.lib that declares GoCgoRunTimeTargetCheck) pushes; the same pack without that line is refused above.
    $a6Pack = New-FakePackage 'nugetgo.cgoa6' $version $cgoDir
    Add-FakeEntry $a6Pack 'build/nugetgo.cgoa6.targets' '<Project><Target Name="G"><Error Code="NUGETGOCGO001" Text="x" /></Target></Project>'
    Add-FakeEntry $a6Pack 'go2cs/source-metadata.txt' "#go2cs-source-metadata v1`n# written by go2cs`n# Cgo: ...`n# a6: the go.lib this package was packed against ...`nmodule example.com/cgo`n"
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($a6Pack)) } catch { $thrown = "$_" }
    Check ($null -eq $thrown -and $state.Puts.Count -eq 1) "cgo: a -Cgo pack recording A6 was not pushed: $thrown; PUTs $($state.Puts.Count)"
    # INC 4 (COORD's ruling (1), condition 2): a package packed against a LOCAL closure (nugetgo-pack -LocalClosure, a
    # rehearsal-only go.* feed from the tree) records "# local-closure: " and is never pushed, whatever else it is.
    # The planted package below is an ordinary one with that record only.
    $localClosure = New-FakePackage 'nugetgo.localclosure' $version $cgoDir
    Add-FakeEntry $localClosure 'go2cs/source-metadata.txt' "#go2cs-source-metadata v1`n# written by go2cs`n# local-closure: 1.26.11.9 from a local folder feed`nmodule example.com/lc`n"
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($localClosure)) } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'nugetgo\.localclosure' -and $thrown -match 'local-closure') "local-closure: a package recording a local closure was not refused by name: $thrown"
    Check ($state.Puts.Count -eq 0) "local-closure: the planted package was PUT ($($state.Puts.Count))"
    # The other direction: the same package with the record left out is pushed, so the refusal keys on the record alone.
    $noLocalClosure = New-FakePackage 'nugetgo.nolocalclosure' $version $cgoDir
    Add-FakeEntry $noLocalClosure 'go2cs/source-metadata.txt' "#go2cs-source-metadata v1`n# written by go2cs`nmodule example.com/lc`n"
    $state.Puts.Clear()
    $thrown = $null
    try { [void](Invoke-Case @($noLocalClosure)) } catch { $thrown = "$_" }
    Check ($null -eq $thrown -and $state.Puts.Count -eq 1) "local-closure: the same package without the record was not pushed: $thrown; PUTs $($state.Puts.Count)"
    # The control is every other case here: each pushes packages with no NUGETGOCGO001 through the same function.
    $state.Puts.Clear()

    # ---- quota ----------------------------------------------------------------------------------------------------
    $state.Published["go.a/$version"] = $true
    [void]$state.Script.Add(@{ Status = 201 })
    [void]$state.Script.Add(@{ Status = 201 })
    [void]$state.Script.Add(@{ Status = 403; Body = 'Quota Exceeded'; Headers = @{ 'Retry-After' = '7' } })

    $case = $null
    try { $case = Invoke-Case $packages } catch { $failures.Add("quota: the push threw instead of waiting: $_") }

    $puts = @($state.Puts)
    Check (-not ($puts -contains "go.a $version")) "quota: the already-published go.a was PUT (PUTs: $($puts -join ', '))"
    Check (($puts -join ',') -eq "go.lib $version,go.gen $version,go.b $version,go.b $version,go.c $version") "quota: PUTs were $($puts -join ', '); want go.lib, go.gen, go.b (refused), go.b, go.c"
    Check (($recordedWaits -join ',') -eq '7') "quota: waits were [$($recordedWaits -join ',')]; want exactly one wait of 7 s"

    if ($case) {
        Check ($case.Summary.Pushed -eq 4 -and $case.Summary.AlreadyPublished -eq 1 -and $case.Summary.Waits -eq 1) "quota: summary $($case.Summary | Out-String) want 4 pushed, 1 already published, 1 wait"
        Check ($case.Text -match 'resumes at \d{4}-\d\d-\d\d \d\d:\d\d:\d\d UTC') "quota: no resume time was printed:`n$($case.Text)"
    }

    foreach ($id in 'go.lib', 'go.gen', 'go.a', 'go.b', 'go.c') {
        Check ($state.Published.ContainsKey("$id/$version")) "quota: $id is not on the feed after the push"
    }

    # ---- resume ---------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $case = $null
    try { $case = Invoke-Case $packages } catch { $failures.Add("resume: the re-run threw: $_") }
    Check ($state.Puts.Count -eq 0) "resume: the re-run PUT $($state.Puts.Count) package(s): $(@($state.Puts) -join ', ')"
    if ($case) { Check ($case.Summary.AlreadyPublished -eq 5 -and $case.Summary.Pushed -eq 0) "resume: summary $($case.Summary | Out-String) want 5 already published" }

    # ---- normalized -----------------------------------------------------------------------------------------------
    $state.Puts.Clear()
    $zero = New-FakePackage 'go.zero' '0.0.1.0'
    $state.Published['go.zero/0.0.1'] = $true
    try { [void](Invoke-Case @($zero)) } catch { $failures.Add("normalized: threw: $_") }
    Check ($state.Puts.Count -eq 0) "normalized: go.zero 0.0.1.0 is published as 0.0.1 and was PUT anyway"

    # ---- conflict -------------------------------------------------------------------------------------------------
    $state.Puts.Clear()
    $conflict = New-FakePackage 'go.conflict' $version
    [void]$state.Script.Add(@{ Status = 409; Body = 'A package with ID go.conflict and version exists' })
    $case = $null
    try { $case = Invoke-Case @($conflict) } catch { $failures.Add("conflict: a 409 threw: $_") }
    if ($case) {
        Check ($case.Summary.ExistsNotListed -eq 1 -and $case.Summary.AlreadyPublished -eq 0 -and $case.Summary.Pushed -eq 0) "conflict: summary $($case.Summary | Out-String) want 1 that exists and is not listed"
        $words = @(Get-GoNuGetPushSummary $case.Summary $source 'the-same-push') -join "`n"
        Check ($words -match 'pushed: 0; already on the feed: 0; exists, not listed yet \(409\): 1' -and $words -match 'run the-same-push once more') "conflict: the summary does not name the 409 and the run that settles it:`n$words"
    }
    $state.Published["go.conflict/$version"] = $true
    $case = $null
    try { $case = Invoke-Case @($conflict) } catch { $failures.Add("conflict: the run after indexing threw: $_") }
    if ($case) {
        Check ($case.Summary.AlreadyPublished -eq 1 -and $case.Summary.ExistsNotListed -eq 0) "conflict: summary after indexing $($case.Summary | Out-String) want 1 already published"
        Check ((@(Get-GoNuGetPushSummary $case.Summary $source 'the-same-push') -join "`n") -notmatch 'once more') 'conflict: a run that found every package on the feed asks for another'
    }

    # ---- refused --------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $refusedA = New-FakePackage 'go.refused.a' $version
    $refusedB = New-FakePackage 'go.refused.b' $version
    [void]$state.Script.Add(@{ Status = 201 })
    [void]$state.Script.Add(@{ Status = 403; Body = 'The specified API key is invalid' })
    $thrown = $null
    try { [void](Invoke-Case @($refusedA, $refusedB)) } catch { $thrown = "$_" }
    Check ($null -ne $thrown) 'refused: a 403 without Retry-After did not throw'
    if ($thrown) { Check ($thrown -match 'go\.refused\.b' -and $thrown -match 'after 1 pushed') "refused: the error does not name go.refused.b and the 1 pushed before it: $thrown" }
    Check ($recordedWaits.Count -eq 0) "refused: a 403 without Retry-After waited [$($recordedWaits -join ',')]"

    # ---- stop -----------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $stopPackages = @('go.stop.a', 'go.stop.b' | ForEach-Object { New-FakePackage $_ $version })
    [void]$state.Script.Add(@{ Status = 201 })
    [void]$state.Script.Add(@{ Status = 403; Body = 'Quota Exceeded'; Headers = @{ 'Retry-After' = '2489' } })
    $thrown = $null
    try { [void](Invoke-Case $stopPackages -Stop) } catch { $thrown = "$_" }
    Check ($null -ne $thrown) 'stop: a 403 with Retry-After under -StopOnRateLimit did not stop'
    if ($thrown) { Check ($thrown -match 'go\.stop\.b' -and $thrown -match 'after 1 pushed' -and $thrown -match 'Resume at \d{4}-\d\d-\d\d \d\d:\d\d:\d\d UTC') "stop: the error does not name go.stop.b, the 1 pushed and the resume time: $thrown" }
    Check ($recordedWaits.Count -eq 0) "stop: -StopOnRateLimit waited [$($recordedWaits -join ',')]"
    $state.Puts.Clear()
    $case = $null
    try { $case = Invoke-Case $stopPackages -Stop } catch { $failures.Add("stop: the resume threw: $_") }
    Check ((@($state.Puts) -join ',') -eq "go.stop.b $version") "stop: the resume PUT $(@($state.Puts) -join ', '); want go.stop.b only"
    if ($case) { Check ($case.Summary.Pushed -eq 1 -and $case.Summary.AlreadyPublished -eq 1) "stop: resume summary $($case.Summary | Out-String) want 1 pushed, 1 already published" }

    # ---- server ---------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $serverA = New-FakePackage 'go.server.a' $version
    $serverB = New-FakePackage 'go.server.b' $version
    [void]$state.Script.Add(@{ Status = 503; Body = 'Service Unavailable'; Headers = @{ 'Retry-After' = '3' } })
    [void]$state.Script.Add(@{ Status = 201 })
    1..5 | ForEach-Object { [void]$state.Script.Add(@{ Status = 500; Body = 'Internal Server Error' }) }
    $thrown = $null
    try { [void](Invoke-Case @($serverA, $serverB)) } catch { $thrown = "$_" }
    Check (($recordedWaits -join ',') -eq '3,2,5,15,30') "server: waits were [$($recordedWaits -join ',')]; want 3 s for the 503, then the four pauses of the 500s"
    Check (@($state.Puts | Where-Object { $_ -like 'go.server.b *' }).Count -eq 5) "server: go.server.b was PUT $(@($state.Puts | Where-Object { $_ -like 'go.server.b *' }).Count) times; want 5"
    Check ($state.Published.ContainsKey("go.server.a/$version")) 'server: go.server.a is not on the feed after its 503 was waited out'
    Check ($null -ne $thrown) 'server: five 500s without Retry-After did not throw'
    if ($thrown) { Check ($thrown -match 'go\.server\.b' -and $thrown -match '500' -and $thrown -match 'after 1 pushed') "server: the error does not name go.server.b, the 500 and the 1 pushed: $thrown" }

    # ---- odd answers ----------------------------------------------------------------------------------------------
    # One odd answer to any of the push's three requests does not stop it: a 304 for the service index, a 503 and a 304
    # for the published check, and for the PUT a 502 and a dropped connection whose push was taken (the repeat's 409).
    $state.Puts.Clear(); $recordedWaits.Clear()
    $oddPackages = @('go.odd.a', 'go.odd.b' | ForEach-Object { New-FakePackage $_ $version })
    [void]$state.Reads.Add(304)
    [void]$state.Reads.Add(0)
    [void]$state.Reads.Add(503)
    [void]$state.Reads.Add(304)
    [void]$state.Script.Add(@{ Status = 502; Body = 'Bad Gateway' })
    [void]$state.Script.Add(@{ Status = 201 })
    [void]$state.Script.Add(@{ Status = -1 })
    [void]$state.Script.Add(@{ Status = 409; Body = 'exists' })
    $case = $null
    try { $case = Invoke-Case $oddPackages 3>$null } catch { $failures.Add("odd answers: the push stopped: $_") }
    Check ($state.Reads.Count -eq 0) "odd answers: $($state.Reads.Count) scripted read(s) were never asked for"
    Check ((@($state.Puts) -join ',') -eq "go.odd.a $version,go.odd.a $version,go.odd.b $version,go.odd.b $version") "odd answers: PUTs were $(@($state.Puts) -join ', '); want each package twice"
    Check (($recordedWaits -join ',') -eq '2,2,5,2,2') "odd answers: waits were [$($recordedWaits -join ',')]; want 2 (index), 2 and 5 (published check), 2 (502), 2 (dropped)"
    if ($case) { Check ($case.Summary.Pushed -eq 1 -and $case.Summary.ExistsNotListed -eq 1) "odd answers: summary $($case.Summary | Out-String) want 1 pushed, 1 that exists and is not listed" }
    $state.Reads.Clear(); $state.Script.Clear()
    # A check that never gets an answer still stops the push, before the package is PUT.
    $state.Puts.Clear(); $recordedWaits.Clear()
    $unknown = New-FakePackage 'go.odd.unknown' $version
    [void]$state.Reads.Add(0)
    1..5 | ForEach-Object { [void]$state.Reads.Add(503) }
    $thrown = $null
    try { [void](Invoke-Case @($unknown) 3>$null) } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'go\.odd\.unknown' -and $thrown -match 'answered 503') "odd answers: five 503s to the published check did not stop the push by name: $thrown"
    Check ($state.Puts.Count -eq 0) "odd answers: a package nobody could say was published was PUT"

    # Called with no -Sleep of their own, the two checks pause as the helper does. No pause is spent: the feed answers.
    $defaults = @('Get-GoNuGetServiceEndpoints', 'Test-GoNuGetPackagePublished' | Where-Object {
        $parameter = (Get-Command $_).ScriptBlock.Ast.Body.ParamBlock, (Get-Command $_).ScriptBlock.Ast.Parameters | ForEach-Object { $_ } | Where-Object { $_.Name.VariablePath.UserPath -eq 'Sleep' }
        -not $parameter.DefaultValue
    })
    Check ($defaults.Count -eq 0) "odd answers: no default -Sleep on $($defaults -join ', '), which would fail at the first pause"

    # ---- not taken ------------------------------------------------------------------------------------------------
    # Only 201 and 202 say the package was taken. A 200 and a 204 say nothing, so the PUT is repeated.
    $state.Puts.Clear(); $recordedWaits.Clear()
    $taken = New-FakePackage 'go.nottaken.a' $version
    $never = New-FakePackage 'go.nottaken.b' $version
    [void]$state.Script.Add(@{ Status = 200; Body = '<html>welcome</html>' })
    [void]$state.Script.Add(@{ Status = 202 })
    1..5 | ForEach-Object { [void]$state.Script.Add(@{ Status = 204; Body = '' }) }
    $thrown = $null
    try { [void](Invoke-Case @($taken, $never)) } catch { $thrown = "$_" }
    Check (($recordedWaits -join ',') -eq '2,2,5,15,30') "not taken: waits were [$($recordedWaits -join ',')]; want 2 s for the 200, then the four pauses of the 204s"
    Check ($null -ne $thrown -and $thrown -match 'go\.nottaken\.b' -and $thrown -match '204' -and $thrown -match 'after 1 pushed') "not taken: five 204s did not stop the push by name after 1 pushed: $thrown"
    $state.Script.Clear()

    # ---- redirect -------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $moved = New-FakePackage 'go.moved' $version
    1..5 | ForEach-Object { [void]$state.Script.Add(@{ Status = 307; Body = ''; Headers = @{ Location = "${prefix}moved/" } }) }
    $thrown = $null
    try { [void](Invoke-Case @($moved)) } catch { $thrown = "$_" }
    Check ($state.Moved.Count -eq 0) "redirect: the PUT followed a 307 to another address: $(@($state.Moved) -join '; ')"
    Check ($state.Puts.Count -eq 5) "redirect: $($state.Puts.Count) PUTs; want 5"
    Check ($null -ne $thrown -and $thrown -match 'go\.moved' -and $thrown -match '307') "redirect: five 307s did not stop the push by name: $thrown"
    $state.Script.Clear()

    # ---- body wait ------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $bodyWait = New-FakePackage 'go.bodywait' $version
    [void]$state.Script.Add(@{ Status = 500; Body = 'Busy. Please retry after 4 seconds.' })
    [void]$state.Script.Add(@{ Status = 408; Body = 'Request Timeout' })
    [void]$state.Script.Add(@{ Status = 201 })
    $case = $null
    try { $case = Invoke-Case @($bodyWait) } catch { $failures.Add("body wait: the push stopped: $_") }
    Check (($recordedWaits -join ',') -eq '4,2') "body wait: waits were [$($recordedWaits -join ',')]; want the body's 4 s, then 2 s for the 408"
    if ($case) { Check ($case.Summary.Pushed -eq 1 -and $case.Summary.Waits -eq 1) "body wait: summary $($case.Summary | Out-String) want 1 pushed, 1 wait" }

    # ---- bad key --------------------------------------------------------------------------------------------------
    $state.Puts.Clear(); $recordedWaits.Clear()
    $badKey = New-FakePackage 'go.badkey' $version
    $thrown = $null
    try { [void](Invoke-GoNuGetPush -Packages @($badKey) -Source $source -ApiKey "secret`nvalue" -Sleep $recordWait 6>$null) } catch { $thrown = "$_" }
    Check ($null -ne $thrown -and $thrown -match 'API key' -and $thrown -notmatch 'secret|value') "bad key: not refused as a bad key, or the key is in the message: $thrown"
    Check ($state.Puts.Count -eq 0 -and $recordedWaits.Count -eq 0) "bad key: $($state.Puts.Count) PUT(s), waits [$($recordedWaits -join ',')]; want none"

    # ---- release-nuget.ps1 -ResumePush ----------------------------------------------------------------------------
    $repoSrc = Split-Path $PSScriptRoot -Parent
    $root = Join-Path $work 'release'
    $src = Join-Path $root 'src'
    New-Item -ItemType Directory -Path (Join-Path $src 'go2cs/internal/gencorpusrelease') -Force | Out-Null
    Copy-Item (Join-Path (Split-Path $repoSrc -Parent) 'global.json') $root
    foreach ($f in 'release-nuget.ps1', '_paths.ps1', '_nugetpush.ps1', '_nugetfeed.ps1', 'version.props', 'Directory.Build.props') { Copy-Item (Join-Path $repoSrc $f) $src }
    Set-Content -Path (Join-Path $src 'go2cs/go.mod') -Value "module stub`n`ngo 1.21`n"
    Set-Content -Path (Join-Path $src 'go2cs/internal/gencorpusrelease/main.go') -Value "package main`n`nfunc main() {}`n"

    # A resumed push follows Phase 1b's local record commit, and Phase 4 refuses unless HEAD is that commit; so the
    # scratch root is a repository whose HEAD is the release's record commit, as on the release machine.
    $recordGroup = ([xml](Get-Content -Raw (Join-Path $src 'version.props'))).Project.PropertyGroup
    $recordVersion = "$($recordGroup.GoStdLibVersion).$($recordGroup.GoBuildNumber)".Trim()
    $gitSaved = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    try {
        & git -C $root init -q 2>&1 | Out-Null
        & git -C $root add -A 2>&1 | Out-Null
        & git -C $root -c user.name=selftest -c user.email=selftest@invalid -c commit.gpgsign=false commit -q -m "release: go2cs converted stdlib $recordVersion" 2>&1 | Out-Null
        $recordCode = $LASTEXITCODE
    }
    finally { $ErrorActionPreference = $gitSaved }
    Check ($recordCode -eq 0) "release cases: the scratch record commit failed (git exit $recordCode)"

    $propsPath = Join-Path $src 'version.props'
    $propsBefore = [System.IO.File]::ReadAllBytes($propsPath)
    $group = ([xml](Get-Content -Raw $propsPath)).Project.PropertyGroup
    $release = "$($group.GoStdLibVersion).$($group.GoBuildNumber)".Trim()
    $flat = ConvertTo-GoNuGetNormalizedVersion $release

    # The release cases start from a feed that holds nothing of the release: no in-process case may have published one
    # of its versions into the shared mock, and nothing the cases above left behind may answer for them.
    $leaked = @($state.Published.Keys | Where-Object { $_ -like "*/$flat" } | Sort-Object)
    Check ($leaked.Count -eq 0) "release cases: the mock already holds the release $release before they run ($($leaked -join ', ')); an in-process case pushed that version"
    $state.Published.Clear()

    function Invoke-Release([string] $OutDir) {
        $ErrorActionPreference = 'Continue'
        $savedKey = $env:NUGET_API_KEY
        $env:NUGET_API_KEY = 'selftest-key'
        try {
            $out = @(& $pwshPath -NoProfile -ExecutionPolicy Bypass -File (Join-Path $src 'release-nuget.ps1') `
                -ResumePush -Yes -Source $source -OutDir $OutDir 2>&1 | ForEach-Object { "$_" })
            $code = $LASTEXITCODE
        }
        finally { $env:NUGET_API_KEY = $savedKey }
        [pscustomobject]@{ Code = $code; Text = ($out -join "`n") }
    }

    function Test-PropsUntouched([string] $Case) {
        $after = [System.IO.File]::ReadAllBytes($propsPath)
        Check ([System.Convert]::ToBase64String($after) -eq [System.Convert]::ToBase64String($propsBefore)) "${Case}: version.props changed (re-bumped)"
    }

    # Phase 1b writes the record commit's hash beside the packages; Phase 3 and Phase 4 refuse a HEAD that is not it.
    function Invoke-ScratchGit([string[]] $GitArgs) {
        $saved = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
        try { $out = @(& git -C $root -c user.name=selftest -c user.email=selftest@invalid -c commit.gpgsign=false @GitArgs 2>&1 | ForEach-Object { "$_" }); $c = $LASTEXITCODE }
        finally { $ErrorActionPreference = $saved }
        [pscustomobject]@{ Code = $c; Text = ($out -join "`n") }
    }
    $recordHash = (Invoke-ScratchGit @('rev-parse', 'HEAD')).Text.Trim()
    Check ($recordHash -match '^[0-9a-f]{40,64}$') "release cases: could not read the scratch record hash ('$recordHash')"
    function Write-RecordHash([string] $Dir) { Set-Content -LiteralPath (Join-Path $Dir 'go2cs-record-commit.txt') -Value $recordHash -Encoding ascii }

    $foreignDir = Join-Path $work 'out-foreign'
    New-Item -ItemType Directory -Path $foreignDir | Out-Null
    Write-RecordHash $foreignDir
    [void](New-FakePackage 'go.lib' $release $foreignDir)
    [void](New-FakePackage 'go.stale' '1.0.0.9' $foreignDir)
    $state.Puts.Clear(); $state.Script.Clear()
    $run = Invoke-Release $foreignDir
    Check ($run.Code -eq 1) "resume-foreign: exit $($run.Code); want 1:`n$($run.Text)"
    Check ($run.Text -match 'go\.stale\.1\.0\.0\.9\.nupkg' -and $run.Text -match "not version $([regex]::Escape($release))") "resume-foreign: the refusal does not name go.stale and the release:`n$($run.Text)"
    Check ($state.Puts.Count -eq 0) "resume-foreign: PUT $(@($state.Puts) -join ', ')"
    Test-PropsUntouched 'resume-foreign'

    # A record commit undone or replaced after Phase 1b must refuse BEFORE the publish, with nothing sent. HEAD here is
    # a revert of the record: its subject CONTAINS the record subject, so this arm also holds the whole-subject compare.
    $offDir = Join-Path $work 'out-off-record'
    New-Item -ItemType Directory -Path $offDir | Out-Null
    Write-RecordHash $offDir
    foreach ($id in 'go.x', 'go.lib') { [void](New-FakePackage $id $release $offDir) }
    $gitSaved = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    try {
        & git -C $root -c user.name=selftest -c user.email=selftest@invalid -c commit.gpgsign=false commit -q --allow-empty -m "Revert release: go2cs converted stdlib $recordVersion" 2>&1 | Out-Null
        $offCode = $LASTEXITCODE
    }
    finally { $ErrorActionPreference = $gitSaved }
    Check ($offCode -eq 0) "resume-off-record: the scratch revert commit failed (git exit $offCode)"
    $state.Puts.Clear(); $state.Script.Clear()
    $run = Invoke-Release $offDir
    Check ($run.Code -eq 1) "resume-off-record: exit $($run.Code); want 1:`n$($run.Text)"
    Check ($run.Text -match 'Phase 3: HEAD is not the record commit' -and $run.Text -match 'NOTHING was published') "resume-off-record: no Phase 3 refusal before the publish:`n$($run.Text)"
    Check ($run.Text -notmatch 'Phase 3: publish to') "resume-off-record: the publish phase started:`n$($run.Text)"
    Check ($state.Puts.Count -eq 0) "resume-off-record: PUT $(@($state.Puts) -join ', ')"
    Check (@($state.Published.Keys | Where-Object { $_ -like "*/$flat" }).Count -eq 0) "resume-off-record: the mock holds a package of $release"
    Test-PropsUntouched 'resume-off-record'
    $gitSaved = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    try { & git -C $root reset -q --soft HEAD~1 2>&1 | Out-Null; $offCode = $LASTEXITCODE }
    finally { $ErrorActionPreference = $gitSaved }
    Check ($offCode -eq 0) "resume-off-record: putting HEAD back on the scratch record failed (git exit $offCode)"

    # An AMENDED record keeps the subject and changes the hash: the published tool would name a commit that is not the
    # one pushed. It must refuse before the publish, nothing sent. The committer date is pinned so the hash differs.
    $amendDir = Join-Path $work 'out-amended'
    New-Item -ItemType Directory -Path $amendDir | Out-Null
    Write-RecordHash $amendDir
    foreach ($id in 'go.x', 'go.lib') { [void](New-FakePackage $id $release $amendDir) }
    $env:GIT_COMMITTER_DATE = '2001-01-01T00:00:00Z'
    try { $amend = Invoke-ScratchGit @('commit', '-q', '--amend', '--allow-empty', '-m', "release: go2cs converted stdlib $recordVersion") }
    finally { Remove-Item Env:GIT_COMMITTER_DATE -ErrorAction SilentlyContinue }
    $amendedHash = (Invoke-ScratchGit @('rev-parse', 'HEAD')).Text.Trim()
    $amendedSubject = (Invoke-ScratchGit @('log', '-1', '--format=%s')).Text.Trim()
    Check ($amend.Code -eq 0 -and $amendedHash -ne $recordHash -and $amendedSubject -ceq "release: go2cs converted stdlib $recordVersion") "resume-amended: the scratch amend did not give the same subject at a new hash (git exit $($amend.Code), $amendedHash, '$amendedSubject')"
    $state.Puts.Clear(); $state.Script.Clear()
    $run = Invoke-Release $amendDir
    Check ($run.Code -eq 1) "resume-amended: exit $($run.Code); want 1:`n$($run.Text)"
    Check ($run.Text -match 'Phase 3: HEAD is not the record commit' -and $run.Text -match 'NOTHING was published') "resume-amended: no Phase 3 refusal before the publish:`n$($run.Text)"
    Check ($run.Text -notmatch 'Phase 3: publish to') "resume-amended: the publish phase started:`n$($run.Text)"
    Check ($state.Puts.Count -eq 0) "resume-amended: PUT $(@($state.Puts) -join ', ')"
    Check (@($state.Published.Keys | Where-Object { $_ -like "*/$flat" }).Count -eq 0) "resume-amended: the mock holds a package of $release"
    Test-PropsUntouched 'resume-amended'
    $back = Invoke-ScratchGit @('reset', '-q', '--soft', $recordHash)
    Check ($back.Code -eq 0 -and (Invoke-ScratchGit @('rev-parse', 'HEAD')).Text.Trim() -eq $recordHash) "resume-amended: putting HEAD back on the scratch record failed (git exit $($back.Code))"

    $releaseDir = Join-Path $work 'out-release'
    New-Item -ItemType Directory -Path $releaseDir | Out-Null
    Write-RecordHash $releaseDir
    foreach ($id in 'go.x', 'go.gen', 'go.lib') { [void](New-FakePackage $id $release $releaseDir) }
    $state.Published["go.gen/$flat"] = $true
    $state.Puts.Clear()
    [void]$state.Script.Add(@{ Status = 403; Body = 'Quota Exceeded'; Headers = @{ 'Retry-After' = '1' } })
    $run = Invoke-Release $releaseDir
    Check ($run.Code -eq 0) "resume-release: exit $($run.Code); want 0:`n$($run.Text)"
    Check ($run.Text -match 'pushed: 2; already on the feed: 1; exists, not listed yet \(409\): 0; rate-limit waits: 1') "resume-release: no '2 pushed, 1 already on the feed, 1 wait' line:`n$($run.Text)"
    Check ($run.Text -match "run \.\\release-nuget\.ps1 -ResumePush once more:\s+it should read 'pushed: 0' and 'exists, not listed yet \(409\): 0'\.\s*$") "resume-release: the last lines do not ask for one more -ResumePush:`n$($run.Text)"
    Check ((@($state.Puts) -join ',') -eq "go.lib $release,go.lib $release,go.x $release") "resume-release: PUTs were $(@($state.Puts) -join ', '); want go.lib (refused), go.lib, go.x"
    Check ($run.Text -notmatch 'Phase 1: bump') "resume-release: Phase 1 ran:`n$($run.Text)"
    Test-PropsUntouched 'resume-release'

    foreach ($e in $state.Errors) { $failures.Add("mock feed: $e") }
}
finally {
    $listener.Stop()
    $listener.Close()
    try { [void]$feed.EndInvoke($feedRun) } catch { }
    $feed.Dispose()
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}

if ($failures.Count -gt 0) { $failures | ForEach-Object { Write-Host "FAIL: $_" }; exit 1 }
Write-Host 'nuget-push selftest: PASS (the go2cs tool pointer pushed last; quota waited 7 s and resumed, 4 pushed + 1 skipped; re-run PUT nothing; x.y.z.0 found as x.y.z; 409 counted apart from the published ones; a 200, a 204 or a redirect not counted as pushed, the redirect not followed; 403 without Retry-After refused by name; -StopOnRateLimit stopped with a resume time and resumed; 503 waited, five 500s refused; one odd answer to any request asked again; -ResumePush refused a foreign version, refused a HEAD off the record and an amended record before publishing anything, then pushed 2 + skipped 1 + waited 1 without re-bumping)'
exit 0
