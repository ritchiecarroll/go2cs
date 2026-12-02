<#
.SYNOPSIS
    The converted-test host of a package main initializes the program before the first test.

.DESCRIPTION
    Converts lib (a single package, in place), then this fixture with `go2cs -tests`, and runs its test host. The host
    references the program's assembly and has its own Main, so the program's entry point never runs. Go initializes
    lib, then main (mode = "ready"), then the test file's init (mode += "+test"); TestMode wants
    Mode() == "ready+testlib-ready".

    Red before the fix (P3 MUST-FIX 1, 2026-12-01): package main registered its initialization for an entry point that
    the test host never runs, so main's init never ran and TestMode read "+testlib-ready".

    `convert` and `run` publish no proof page, so a run leaves only the gitignored artifacts.

.PARAMETER Go2cs
    The converter to use. Built from src/go2cs into a temporary directory when omitted.
#>
param(
    [string] $Go2cs = ''
)

$ErrorActionPreference = 'Stop'
$fixture = $PSScriptRoot
$src = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path

if ($Go2cs -eq '') {
    $Go2cs = Join-Path ([System.IO.Path]::GetTempPath()) "go2cs-main-init-test-host-$PID.exe"
    Push-Location (Join-Path $src 'go2cs')
    try {
        & go build -o $Go2cs .
        if ($LASTEXITCODE -ne 0) { throw "converter build failed ($LASTEXITCODE)" }
    }
    finally { Pop-Location }
}

$lib = Join-Path $fixture 'lib'
& $Go2cs -go2cspath $src $lib $lib | Out-Null
if ($LASTEXITCODE -ne 0) { throw "go2cs lib failed ($LASTEXITCODE)" }

& $Go2cs -tests -test-action convert -go2cspath $src $fixture | Out-Null
if ($LASTEXITCODE -ne 0) { throw "go2cs -tests convert failed ($LASTEXITCODE)" }

$output = & $Go2cs -tests -test-action run -test-timeout 10m -go2cspath $src $fixture 2>&1
$exitCode = $LASTEXITCODE
$verdict = $output | Where-Object { $_ -match '"test":"TestMode","action":"(pass|fail)"' } | Select-Object -Last 1

if ($exitCode -eq 0 -and $verdict -match '"action":"pass"') {
    Write-Host 'PASS TestMode: the program initialized before the test files'' init (ready+testlib-ready)'
    exit 0
}

$output | Select-Object -Last 20 | ForEach-Object { Write-Host $_ }
Write-Host "FAIL TestMode (run exit code $exitCode)"
exit 1
