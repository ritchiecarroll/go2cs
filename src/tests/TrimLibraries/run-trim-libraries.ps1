<#
.SYNOPSIS
    Prove that .NET libraries which work by reflection still work in a trimmed program that uses converted Go.

.DESCRIPTION
    A trimmed publish removes unused code from the .NET framework, golib and the go.* packages, and keeps the program's own
    code and every other library whole (TrimMode=partial, the default of a converted project). TrimLibraries prints one line
    per use of a library: Newtonsoft.Json, YamlDotNet, XmlSerializer, Sqlite, Dapper, a dependency container and a class
    found by its name, over the program's own classes and over types of go.* packages. This runner:

      1. builds it untrimmed and runs it: the lines every publish has to print. All rows must be there and none may fail;
      2. publishes it trimmed and compares each line. go.image.dll must have lost methods, or the go.* packages were kept
         whole. Its size does not tell: ILLink writes a smaller file even when it keeps every method;
      3. publishes it with TrimMode=full, which must change the "Newtonsoft.Json write" line. If it does not, this
         comparison cannot fail and proves nothing;
      4. publishes it with Native AOT and compares each line. Dapper must fail there: it generates code at run time.

    The project's bin and obj are removed before each publish. ILLink runs again only when a file it reads is newer than its
    last output, so a second publish that differs only in a property would be the first one again.

.PARAMETER OutDir
    Where the published programs, their output and the build logs go. Created if missing.

.PARAMETER ExpectedRows
    The number of lines Program.cs prints. Adding a row means raising this default in the same change.

.PARAMETER SkipNative
    Leave out step 4, which takes most of the time.

.EXAMPLE
    ./run-trim-libraries.ps1 -OutDir $env:TEMP/trim-libraries
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $OutDir,
    [int] $ExpectedRows = 18,
    [int] $MaxCpu = [Environment]::ProcessorCount,
    [switch] $SkipNative
)

$ErrorActionPreference = 'Stop'
$project = Join-Path $PSScriptRoot 'TrimLibraries.csproj'
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
$rid = "$(if ($IsWindows) { 'win' } elseif ($IsMacOS) { 'osx' } else { 'linux' })-$arch"
$exe = if ($IsWindows) { '.exe' } else { '' }
$OutDir = (New-Item -ItemType Directory -Force -Path $OutDir).FullName
$failures = [System.Collections.Generic.List[string]]::new()
# The native link step looks for vswhere on PATH.
if ($IsWindows) { $env:PATH = "$(Join-Path ${env:ProgramFiles(x86)} 'Microsoft Visual Studio\Installer');$env:PATH" }

# Builds or publishes one form and returns its lines by row name, in order.
function Read-Form([string] $Form, [string] $Verb, [string[]] $Properties) {
    foreach ($d in 'bin', 'obj') { Remove-Item -LiteralPath (Join-Path $PSScriptRoot $d) -Recurse -Force -ErrorAction SilentlyContinue }
    $out = Join-Path $OutDir $Form
    Remove-Item -LiteralPath $out -Recurse -Force -ErrorAction SilentlyContinue
    $watch = [System.Diagnostics.Stopwatch]::StartNew()
    & dotnet $Verb $project -c Release -r $rid --self-contained true "-m:$MaxCpu" -nologo -v:q -p:UseSharedCompilation=false @Properties -o $out *> (Join-Path $OutDir "$Form.log")
    if ($LASTEXITCODE -ne 0) { throw "${Form}: dotnet $Verb exit $LASTEXITCODE, see $(Join-Path $OutDir "$Form.log")" }
    $seconds = [int] $watch.Elapsed.TotalSeconds
    $lines = @(& (Join-Path $out "TrimLibraries$exe") 2>&1 | ForEach-Object { "$_" })
    $code = $LASTEXITCODE
    [System.IO.File]::WriteAllLines((Join-Path $OutDir "$Form.txt"), [string[]] $lines)
    if ($code -ne 0) { $failures.Add("${Form}: the program ended with exit code $code") }
    $rows = [ordered]@{}
    foreach ($line in $lines) { $at = $line.IndexOf(': '); if ($at -gt 0) { $rows[$line.Substring(0, $at)] = $line.Substring($at + 2) } else { $rows[$line] = '' } }
    Write-Host "$Form`: $($rows.Count) rows, $seconds s"
    return $rows
}

function Measure-Methods([string] $Path) {
    $pe = [System.Reflection.PortableExecutable.PEReader]::new([System.IO.File]::OpenRead($Path))
    try { return [System.Reflection.Metadata.PEReaderExtensions]::GetMetadataReader($pe).MethodDefinitions.Count } finally { $pe.Dispose() }
}

# The rows whose line is not the untrimmed one, as text.
function Compare-Rows($Rows) {
    foreach ($name in @($plain.Keys) + @($Rows.Keys | Where-Object { -not $plain.Contains($_) })) {
        if (-not $Rows.Contains($name)) { "${name}: no line" }
        elseif ($Rows[$name] -cne $plain[$name]) { "${name}: '$($Rows[$name])', untrimmed '$($plain[$name])'" }
    }
}

$plain = Read-Form 'untrimmed' 'build' @()
if ($plain.Count -ne $ExpectedRows) { $failures.Add("untrimmed: $($plain.Count) rows, expected $ExpectedRows") }
foreach ($name in $plain.Keys) { if ($plain[$name] -clike 'FAILED *') { $failures.Add("untrimmed: ${name}: $($plain[$name])") } }

$trimmed = Read-Form 'trimmed' 'publish' @()
foreach ($d in @(Compare-Rows $trimmed)) { $failures.Add("trimmed: $d") }
$methods = foreach ($form in 'untrimmed', 'trimmed') { Measure-Methods (Join-Path $OutDir "$form/go.image.dll") }
Write-Host "go.image.dll: $($methods[0]) methods in the build, $($methods[1]) trimmed"
if ($methods[1] -ge $methods[0]) { $failures.Add('trimmed: go.image.dll has lost no method, so the go.* packages were kept whole') }

$control = @(Compare-Rows (Read-Form 'full' 'publish' @('-p:TrimMode=full')))
Write-Host "a full trim changes $($control.Count) rows:"; $control | ForEach-Object { Write-Host "    $_" }
if (-not ($control -clike 'Newtonsoft.Json write: *')) { $failures.Add('control: a full trim left the "Newtonsoft.Json write" line as it was, so this comparison cannot fail') }

if (-not $SkipNative) {
    $native = Read-Form 'native' 'publish' @('-p:GoAotFor=TrimLibraries', '-p:IlcFoldIdenticalMethodBodies=false')
    foreach ($d in @(Compare-Rows $native)) { if ($d -cnotlike "Dapper: 'FAILED PlatformNotSupportedException*") { $failures.Add("native: $d") } }
}

foreach ($d in 'bin', 'obj') { Remove-Item -LiteralPath (Join-Path $PSScriptRoot $d) -Recurse -Force -ErrorAction SilentlyContinue }
if ($failures.Count) { $failures | ForEach-Object { Write-Host "FAIL $_" }; exit 1 }
Write-Host "PASS: $ExpectedRows rows, $(if ($SkipNative) { 'trimmed' } else { 'trimmed and native' })"
exit 0
