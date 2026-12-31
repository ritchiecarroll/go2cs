<#
.SYNOPSIS
    Takes the example out of a finished page, builds and runs it, and holds its output to the one the page shows.

.DESCRIPTION
    What is tested is the page, not a copy of the example beside it (docs/NugetgoPublish.md, "The form of the pages"). The program
    goes into a fresh console project that has the module and nothing else: its package (-Id with -Version, from nuget.org or
    from -Feed), or, before there is a package, the converted project (-Project). A line of the page's output that is only
    "..." stands for any lines. A page of a server shows a request: the program is started, the request is made until it is
    answered, its answer is compared, and the program is stopped. -Record writes the record that a release pack asks for.
    Exit code 0 when the output is the page's.

.PARAMETER Page
    The finished page: the package page or the repository's README.md.
.PARAMETER Record
    The file the run is recorded in. It is written only when the output is the page's.
#>
#Requires -Version 5.1
[CmdletBinding(DefaultParameterSetName = 'Package')]
param(
    [Parameter(Mandatory)][string]$Page,
    [Parameter(Mandatory, ParameterSetName = 'Package')][string]$Id,
    [Parameter(Mandatory, ParameterSetName = 'Package')][string]$Version,
    # Package folders or feeds beside nuget.org, for a package that is not published. The restore is then private: a rehearsal's
    # version is packed more than once, and the machine's package folder would keep the first.
    [Parameter(ParameterSetName = 'Package')][string[]]$Feed,
    [Parameter(Mandatory, ParameterSetName = 'Project')][string[]]$Project,
    # The go.* release the converted project is built against.
    [Parameter(Mandatory, ParameterSetName = 'Project')][string]$ClosureVersion,
    [string]$Record,
    [int]$TimeoutSeconds = 60
)

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoPages.psm1') -Force
Import-Module (Join-Path $PSScriptRoot 'NugetgoLayout.psm1') -Force
$text = [System.IO.File]::ReadAllText((Resolve-Path -LiteralPath $Page).Path)
$example = Get-NugetgoPageExample $text
if ($example.Reasons.Count) { Write-Host "REFUSED: ${Page}: $($example.Reasons -join '; ')"; exit 1 }

$utf8 = New-Object System.Text.UTF8Encoding($false)
$packagesBefore = $env:NUGET_PACKAGES
$work = Join-Path (Get-NugetgoRealTempPath) ('nugetgo-example-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $work | Out-Null
$server = $null
try {
    $references = if ($PSCmdlet.ParameterSetName -eq 'Package') { "<PackageReference Include=`"$Id`" Version=`"[$Version]`" />" }
                  else { @($Project | ForEach-Object { "<ProjectReference Include=`"$((Resolve-Path -LiteralPath $_).Path)`" />" }) -join "`n    " }
    [System.IO.File]::WriteAllText((Join-Path $work 'example.csproj'), @"
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <ImplicitUsings>enable</ImplicitUsings>
    <Nullable>enable</Nullable>
  </PropertyGroup>
  <ItemGroup>
    $references
  </ItemGroup>
</Project>
"@, $utf8)
    [System.IO.File]::WriteAllText((Join-Path $work 'Program.cs'), $example.Program + "`n", $utf8)
    if ($Feed) {
        $env:NUGET_PACKAGES = Join-Path $work 'packages'
        $sources = @(@('https://api.nuget.org/v3/index.json') + @($Feed -split ',') | Where-Object { $_ } | Select-Object -Unique)
        $number = 0
        $adds = @($sources | ForEach-Object { $number++; "<add key=`"feed$number`" value=`"$(if (Test-Path -LiteralPath $_) { (Resolve-Path -LiteralPath $_).Path } else { $_ })`" />" }) -join ''
        [System.IO.File]::WriteAllText((Join-Path $work 'nuget.config'), "<configuration><packageSources><clear />$adds</packageSources></configuration>`n", $utf8)
    }
    $build = @('build', $work, '-c', 'Release', '-o', (Join-Path $work 'out'), '--nologo', '-v', 'q')
    if ($ClosureVersion) { $build += "-p:GoStdLibVersion=$ClosureVersion" }
    $log = & dotnet @build 2>&1
    if ($LASTEXITCODE) { $log | Select-Object -Last 12 | ForEach-Object { Write-Host $_ }; Write-Host "REFUSED: the example of $Page does not build"; exit 1 }

    $start = New-Object System.Diagnostics.ProcessStartInfo 'dotnet', "`"$(Join-Path $work 'out/example.dll')`""
    $start.WorkingDirectory = $work; $start.UseShellExecute = $false
    $start.RedirectStandardOutput = $true; $start.RedirectStandardError = $true; $start.StandardOutputEncoding = $utf8
    $server = [System.Diagnostics.Process]::Start($start)
    if ($example.Request) {
        $shell = if ($env:OS -eq 'Windows_NT') { @('cmd', '/c') } else { @('sh', '-c') }
        $until = (Get-Date).AddSeconds($TimeoutSeconds); $printed = ''
        do {
            Start-Sleep -Milliseconds 400
            $printed = (& $shell[0] $shell[1] "$($example.Request) 2>$(if ($env:OS -eq 'Windows_NT') { 'NUL' } else { '/dev/null' })" | Out-String)
        } while ($LASTEXITCODE -and (Get-Date) -lt $until -and -not $server.HasExited)
    }
    else {
        $errors = $server.StandardError.ReadToEndAsync(); $output = $server.StandardOutput.ReadToEndAsync()
        if (-not $server.WaitForExit($TimeoutSeconds * 1000)) { Write-Host "REFUSED: the example of $Page did not end in $TimeoutSeconds s"; exit 1 }
        $server.WaitForExit(); $printed = $output.Result
        if ($server.ExitCode) { Write-Host $printed; Write-Host $errors.Result; Write-Host "REFUSED: the example of $Page ended with exit code $($server.ExitCode)"; exit 1 }
    }
    if (-not (Test-NugetgoPageOutput $example.Output $printed)) {
        Write-Host "the page shows:`n$($example.Output)`n`nthe program printed:`n$printed"
        Write-Host "REFUSED: the example of $Page prints something else than the page shows"; exit 1
    }
    $rid = [System.Runtime.InteropServices.RuntimeInformation]::RuntimeIdentifier
    $with = if ($Id) { "the package $Id $Version" } else { 'the converted source' }
    if ($Record) { [System.IO.File]::WriteAllText($Record, (New-NugetgoExampleRecord $text (Get-Date).ToUniversalTime().ToString('yyyy-MM-dd') $rid $with), $utf8) }
    Write-Host "OK  the example of $Page prints what the page shows, on $rid with $with"
}
finally {
    # The process this script started, and no other.
    if ($server -and -not $server.HasExited) { $server.Kill(); [void]$server.WaitForExit(5000) }
    $env:NUGET_PACKAGES = $packagesBefore
    Remove-Item -Recurse -Force -LiteralPath $work -ErrorAction SilentlyContinue
}
exit 0
