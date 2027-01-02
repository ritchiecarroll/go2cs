<#
.SYNOPSIS
    Table-driven arms for NugetgoHostPaths.psm1: a packed byte stream that names a host root is found in every spelling an
    assembly, a pdb or a text file can carry it (UTF-8, UTF-16LE at either byte alignment, either separator, either letter
    case), and a clean one is not. The nugetgo rehearsal (2026-10-09, gap 3) found the packed dll naming the module cache
    through its position map and the build's obj directory through its pdb path. Exit code = the number of failed cases.
#>
$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoHostPaths.psm1') -Force
$failed = 0
$ran = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}
function Utf8([string]$s) { [System.Text.Encoding]::UTF8.GetBytes($s) }
function Utf16([string]$s) { [System.Text.Encoding]::Unicode.GetBytes($s) }
function Join-Bytes([byte[][]]$parts) { $all = New-Object System.Collections.Generic.List[byte]; foreach ($p in $parts) { $all.AddRange($p) }; , $all.ToArray() }

$cache = '/srv/gomodcache'
$build = 'C:\work\hashset-cs'
$roots = @($cache, $build)

Write-Host 'host roots found in packed bytes'
$cases = @(
    # name, bytes, expected root (or $null)
    @('UTF-8 position-map string', (Utf8 "D$cache/github.com/x/y@v1.0.0/y.go"), $cache),
    @('UTF-16LE user string', (Utf16 "$cache/github.com/x/y@v1.0.0/y.go"), $cache),
    @('UTF-16LE at an odd offset', (Join-Bytes @([byte[]]@(0x01), (Utf16 "$build\obj\x.pdb"))), $build),
    @('forward-slashed spelling of a Windows root', (Utf8 'C:/work/hashset-cs/.artifacts/obj/x.pdb'), $build),
    @('another letter case', (Utf8 'c:\WORK\Hashset-CS\obj\x.pdb'), $build),
    @('a clean assembly string', (Utf8 'github.com/x/y@v1.0.0/y.go and /_/obj/Release/net10.0/y.pdb'), $null),
    @('a root prefix that is not a path boundary', (Utf8 '/srv/gomodcacheules-other'), $null)
)
foreach ($c in $cases) {
    $hits = @(Find-NugetgoHostPaths -Bytes $c[1] -Roots $roots)
    if ($c[2]) { Check $c[0] ($hits.Count -eq 1 -and $hits[0] -eq $c[2]) "found [$($hits -join ', ')], want $($c[2])" }
    else { Check $c[0] ($hits.Count -eq 0) "found [$($hits -join ', ')], want none" }
}
foreach ($c in @(@('a test''s name on a page that ends as a root does', '| `TestCardinal/root/int(0)` | pass |', 0), @('a root on a page, in code', 'in `/root/x.cs`', 1), @('a root on a page, in a link', 'file:///root/x.cs', 1),
        @('a root on a page, at the start', '/root/x.cs', 1))) {
    $hits = @(Find-NugetgoHostPaths -Bytes (Utf8 $c[1]) -Roots @('/root') -Page)
    Check $c[0] ($hits.Count -eq $c[2]) "found [$($hits -join ', ')], want $($c[2])"
}
Check 'the same name in an assembly is still a find' (@(Find-NugetgoHostPaths -Bytes (Utf8 'TestCardinal/root/int(0)') -Roots @('/root')).Count -eq 1) 'none'
# A portable pdb keeps each document name as separator-joined segments in its blob heap, so no byte run spells the
# path: the scanner reads the Document table. The arm-B reading of the rehearsal's pack found exactly that miss.
function New-PortablePdb([string]$document) {
    $mb = [System.Reflection.Metadata.Ecma335.MetadataBuilder]::new()
    $guid = $mb.GetOrAddGuid([guid]::Empty)
    [void]$mb.AddDocument($mb.GetOrAddDocumentName($document), $guid, [System.Reflection.Metadata.BlobHandle]::new(), $guid)
    $counts = [System.Collections.Immutable.ImmutableArray]::Create([int[]]::new([System.Reflection.Metadata.Ecma335.MetadataTokens]::TableCount))
    $builder = [System.Reflection.Metadata.BlobBuilder]::new()
    [void][System.Reflection.Metadata.Ecma335.PortablePdbBuilder]::new($mb, $counts, [System.Reflection.Metadata.MethodDefinitionHandle]::new(), $null).Serialize($builder)
    , $builder.ToArray()
}
# Building a pdb needs System.Reflection.Metadata in THIS host too. Where it is missing (Windows PowerShell 5.1 without
# it in the GAC) the two arms cannot run, and say so; the refusal arm below covers what the scan does there.
if ('System.Reflection.Metadata.Ecma335.MetadataBuilder' -as [type]) {
    $hits = @(Find-NugetgoHostPaths -Bytes (New-PortablePdb "$cache/github.com/x/y@v1.0.0/y.cs") -Roots $roots)
    Check 'a portable pdb document under a root' ($hits.Count -eq 1 -and $hits[0] -eq $cache) "found [$($hits -join ', ')], want $cache"
    $hits = @(Find-NugetgoHostPaths -Bytes (New-PortablePdb '/_/src/github.com/x/y/y.cs') -Roots $roots)
    Check 'a portable pdb with path-mapped documents' ($hits.Count -eq 0) "found [$($hits -join ', ')], want none"
}
else { Write-Host "  skip  the two portable-pdb arms: this PowerShell ($($PSVersionTable.PSVersion)) cannot load System.Reflection.Metadata to build one" }
Write-Host 'Windows PowerShell 5.1'
# The T3 battery's 5.1 leg (COORD, 2026-10-11): [System.Text.Encoding]::Latin1 is a .NET 5 property, so on .NET
# Framework it is $null and every scan threw "You cannot call a method on a null-valued expression".
$module = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'NugetgoHostPaths.psm1'))
Check 'the module names no .NET API that Windows PowerShell 5.1 lacks (Encoding.Latin1)' (-not $module.Contains('[System.Text.Encoding]::Latin1')) 'it reads [System.Text.Encoding]::Latin1'
# A portable pdb's document names are read with System.Reflection.Metadata, which .NET Framework does not ship. Where it
# cannot be loaded, the scan must REFUSE the pdb by name: returning no document names would pass a pdb it never read.
$pdbSignature = [byte[]](0x42, 0x53, 0x4A, 0x42) + [byte[]]::new(60)
& (Get-Module NugetgoHostPaths) { $script:PdbReaderMissing = $true }
$threw = $null
try { [void](Find-NugetgoHostPaths -Bytes $pdbSignature -Roots $roots) } catch { $threw = $_.Exception.Message }
& (Get-Module NugetgoHostPaths) { $script:PdbReaderMissing = $false }
Check 'a portable pdb it cannot read is refused, naming System.Reflection.Metadata' ($threw -and $threw.Contains('System.Reflection.Metadata')) "threw [$threw]"

Check 'an empty or blank root is ignored' (@(Find-NugetgoHostPaths -Bytes (Utf8 'anything') -Roots @('', '  ')).Count -eq 0) 'a blank root matched'

Write-Host 'GoPositionMap identities (cgo against go.* INC 4, increment 1c)'
# goSourceIdentity's forms ship; an absolute path or a Go build-cache file does not. The -cgo route recorded the latter for
# every tree cmd/cgo rewrote, and the host-path scan above never saw it: the build cache is not a root it is given.
$identityCases = @(
    @('GOROOT-relative', 'fmt/print.go', $null),
    @('a module-cache release', 'github.com/mattn/go-pointer@v0.0.1/pointer.go', $null),
    @('a main module, -trimpath', 'example.com/m@/cptr/cptr.go', $null),
    @('a bare name, converted beside its source', 'main.go', $null),
    @('a Go build-cache file (the -cgo route at ff59c592bf)', '/home/runner/.cache/go-build/f6/f66f9457d7df8bc95f420327a7808b9cfe23b8cd2eb2bb8c912ff69ff153796c-d', 'a Go build-cache path'),
    @('a Windows build-cache file', 'C:\Users\x\AppData\Local\go-build\cd\cdd39fe5259474ea8e564c35d4b4b66e06389fa7528b017f87f95d75a946a2df-d', 'a Go build-cache path'),
    @('an untrimmed unix source path', '/src/app/cptr/cptr.go', 'an absolute path'),
    @('an untrimmed Windows source path', 'C:/src/app/cptr.go', 'an absolute path'),
    @('a UNC source path', '\\server\share\x.go', 'an absolute path')
)
foreach ($c in $identityCases) {
    $why = Test-NugetgoPositionMapIdentity $c[1]
    if ($null -eq $c[2]) { Check "identity: $($c[0]) ships" ($null -eq $why) "refused: $why" }
    else { Check "identity: $($c[0]) is refused" ($why -and $why.StartsWith($c[2]) -and $why.Contains($c[1])) "reason [$why]" }
}
$source = "[assembly: GoPositionMap(`"fmt/print.go`", `"print.cs`", `"`")]`n[assembly: GoPositionMap(`"/tmp/gocache/f6/f66f9457d7df8bc95f420327a7808b9cfe23b8cd2eb2bb8c912ff69ff153796c-d`", `"pointer.cs`", `"`")]`n"
$hits = @(Find-NugetgoPositionMapIdentityHits -Text $source)
Check 'a package_info.cs: the build-cache record is named, the GOROOT one is not' ($hits.Count -eq 1 -and $hits[0].Contains('f66f9457')) "hits [$($hits -join '; ')]"
# An assembly's records are read from its metadata. Two shapes: the attribute declared in another assembly (go.lib, a
# MemberReference -- every converted package) and in the assembly itself (a MethodDefinition).
if ((Get-Command dotnet -ErrorAction SilentlyContinue) -and ('System.Reflection.PortableExecutable.PEReader' -as [type])) {
    $work = Join-Path ([System.IO.Path]::GetTempPath()) ("nugetgo-posmap-$PID-" + [DateTime]::UtcNow.Ticks)
    $savedNp = $env:NUGET_PACKAGES
    $env:NUGET_PACKAGES = Join-Path $work 'gpf'
    try {
        $attribute = 'namespace go { [System.AttributeUsage(System.AttributeTargets.Assembly, AllowMultiple = true)] public sealed class GoPositionMapAttribute : System.Attribute { public GoPositionMapAttribute(string goFile, string csFile, string table) { } } }'
        $records = '[assembly: go.GoPositionMap("github.com/x/y@v1.0.0/y.go", "y.cs", "")] [assembly: go.GoPositionMap("/home/runner/.cache/go-build/ab/abababababababababababababababababababababababababababababababab-d", "z.cs", "")]'
        function New-PositionMapProbe([string]$name, [string]$source, [string]$reference) {
            $dir = Join-Path $work $name
            New-Item -ItemType Directory -Force $dir | Out-Null
            $ref = if ($reference) { "<ItemGroup><ProjectReference Include=`"$reference`" /></ItemGroup>" } else { '' }
            Set-Content -LiteralPath (Join-Path $dir "$name.csproj") -Value "<Project Sdk=`"Microsoft.NET.Sdk`"><PropertyGroup><TargetFramework>net10.0</TargetFramework><Deterministic>true</Deterministic></PropertyGroup>$ref</Project>"
            Set-Content -LiteralPath (Join-Path $dir "$name.cs") -Value $source
            $log = & dotnet build (Join-Path $dir "$name.csproj") -c Release --nologo -v q 2>&1
            if ($LASTEXITCODE -ne 0) { throw "the $name probe did not build: $($log -join ' | ')" }
            Join-Path $dir "bin/Release/net10.0/$name.dll"
        }
        $golib = New-PositionMapProbe 'PosMapAttr' $attribute ''
        $referenced = New-PositionMapProbe 'PosMapRef' $records (Join-Path $work 'PosMapAttr/PosMapAttr.csproj')
        $declared = New-PositionMapProbe 'PosMapOwn' "$records`n$attribute" ''
        foreach ($probe in @(@('the attribute from another assembly', $referenced), @('the attribute declared in the assembly', $declared))) {
            $bytes = [System.IO.File]::ReadAllBytes($probe[1])
            $identities = @(Get-NugetgoAssemblyPositionMapIdentities $bytes)
            Check "assembly ($($probe[0])): both records read" ($identities.Count -eq 2 -and $identities[0] -eq 'github.com/x/y@v1.0.0/y.go') "read [$($identities -join '; ')]"
            $hits = @(Find-NugetgoPositionMapIdentityHits -Bytes $bytes)
            Check "assembly ($($probe[0])): the build-cache record is refused by name" ($hits.Count -eq 1 -and $hits[0].Contains('go-build/ab/abab')) "hits [$($hits -join '; ')]"
        }
        Check 'an assembly with no records reads none' (@(Get-NugetgoAssemblyPositionMapIdentities ([System.IO.File]::ReadAllBytes($golib))).Count -eq 0) 'records read from PosMapAttr'
        Check 'bytes that are no assembly read none' (@(Get-NugetgoAssemblyPositionMapIdentities (Utf8 'not a PE image')).Count -eq 0) 'records read from text'
    }
    finally {
        $env:NUGET_PACKAGES = $savedNp
        if ($work.StartsWith([System.IO.Path]::GetTempPath())) { Remove-Item -Recurse -Force -LiteralPath $work -ErrorAction SilentlyContinue }
    }
}
else { Write-Host '  skip  the assembly arms: NOT MEASURED (no dotnet, or no System.Reflection.Metadata in this PowerShell)' }

Write-Host 'the converter''s temp markers (COORD''s INC 4 review, fold 5)'
Check 'a go2cs-modcopy-* copy path in UTF-8 is found' ((@(Find-NugetgoTempMarkers (Utf8 '/tmp/go2cs-modcopy-123456/github.com/x/y.go')) -join ',') -eq 'go2cs-modcopy-') 'not found'
Check 'a go2cs-gomod-overlay file in UTF-16LE at an odd offset is found' ((@(Find-NugetgoTempMarkers (Join-Bytes @([byte[]]@(0x01), (Utf16 'C:\\Temp\\go2cs-gomod-overlay.json')))) -join ',') -eq 'go2cs-gomod-overlay') 'not found'
Check 'a Go string /tmp is no marker' (@(Find-NugetgoTempMarkers (Utf8 'os.TempDir falls back to /tmp')).Count -eq 0) 'a marker was found in /tmp'

Write-Host 'the pack uses it'
$pack = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'nugetgo-pack.ps1'))
Check 'nugetgo-pack.ps1 builds with ContinuousIntegrationBuild and a PathMap over the recurse root' (
    $pack.Contains('ContinuousIntegrationBuild') -and $pack.Contains('PathMap')) 'no deterministic-path build settings'
Check 'nugetgo-pack.ps1 scans every packed entry and each packed assembly''s pdb' (
    $pack.Contains('Find-NugetgoHostPaths') -and $pack.Contains('Entries') -and $pack.Contains('.pdb')) 'no host-path scan of the package'
Check 'a refused package is removed from the output' ($pack.Contains('Remove-Item -LiteralPath $nupkg')) 'the refused nupkg stays in -OutDir'
Check 'nugetgo-pack.ps1 scans every packed entry for the temp markers' ($pack.Contains('Find-NugetgoTempMarkers -Bytes')) 'the pack does not scan for them'
Check 'nugetgo-pack.ps1 checks every package_info.cs before it builds, and every packed assembly after' (
    $pack.Contains('Find-NugetgoPositionMapIdentityHits -Text') -and $pack.Contains('Find-NugetgoPositionMapIdentityHits -Bytes')) 'no GoPositionMap identity guard'

Write-Host "ran $ran, failed $failed"
exit $failed
