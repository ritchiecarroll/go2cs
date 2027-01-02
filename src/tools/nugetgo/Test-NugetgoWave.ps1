<#
.SYNOPSIS
    Self-test of NugetgoWave.psm1, with the module table of this tree and with a small one.
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
Import-Module (Join-Path $PSScriptRoot 'NugetgoWave.psm1') -Force
$script:ran = 0; $script:failed = 0
function Check([string]$name, [bool]$ok, [string]$detail) {
    $script:ran++
    if ($ok) { Write-Host "  ok    $name" } else { $script:failed++; Write-Host "  FAIL  $name -- $detail" -ForegroundColor Red }
}

$row = { param($repository, $needs) @{ RepositoryUrl = "https://github.com/x/$repository"; ThirdPartyPackage = @($needs) } }
$table = @{
    'm.test/a@v1.0.0' = & $row 'a-cs' 'm.test/b=nugetgo.m.test.b@1.2.0', 'm.test/c=nugetgo.m.test.c@1.0.0'
    'm.test/b@v1.2.0' = & $row 'b-cs' 'm.test/c=nugetgo.m.test.c@1.0.0'; 'm.test/b@v1.1.0' = & $row 'b-cs'
    'm.test/c@v1.0.0' = & $row 'c-cs'; 'm.test/outside@v1.0.0' = & $row 'outside-cs' 'm.test/elsewhere=nugetgo.m.test.elsewhere@1.0.0'
}
$order = Get-NugetgoWaveOrder $table $table.Keys
Check 'each module comes after the ones it needs' ($order.Count -eq 5 -and $order.IndexOf('m.test/c@v1.0.0') -lt $order.IndexOf('m.test/b@v1.2.0') -and $order.IndexOf('m.test/b@v1.2.0') -lt $order.IndexOf('m.test/a@v1.0.0')) ($order -join ' ')
Check 'of two rows of one module, the needed version' ((@(Get-NugetgoWaveNeeds $table 'm.test/a@v1.0.0') | Sort-Object) -join ' ' -ceq 'm.test/b@v1.2.0 m.test/c@v1.0.0') "$(Get-NugetgoWaveNeeds $table 'm.test/a@v1.0.0')"
Check 'a need without a row is a published package' (-not @(Get-NugetgoWaveNeeds $table 'm.test/outside@v1.0.0').Count) 'it is asked for'
Check 'what is not named is left alone' ((Get-NugetgoWaveOrder $table 'm.test/a@v1.0.0') -join ' ' -ceq 'm.test/a@v1.0.0') "$(Get-NugetgoWaveOrder $table 'm.test/a@v1.0.0')"
Check 'and comes with -WithNeeded' ((Get-NugetgoWaveOrder $table 'm.test/a@v1.0.0' -WithNeeded) -join ' ' -ceq 'm.test/c@v1.0.0 m.test/b@v1.2.0 m.test/a@v1.0.0') "$(Get-NugetgoWaveOrder $table 'm.test/a@v1.0.0' -WithNeeded)"
$why = try { [void](Get-NugetgoWaveOrder $table 'm.test/d@v1.0.0'); '' } catch { "$_" }
Check 'a name without a row: refused' ($why -like 'REFUSED: m.test/d@v1.0.0 has no row*') $why
$ring = @{ 'm.test/a@v1.0.0' = & $row 'a-cs' 'm.test/b=x@1.0.0'; 'm.test/b@v1.0.0' = & $row 'b-cs' 'm.test/a=x@1.0.0' }
$why = try { [void](Get-NugetgoWaveOrder $ring $ring.Keys); '' } catch { "$_" }
Check 'a ring: refused' ($why -like 'REFUSED: * needs itself*') $why
Check 'two versions of one repository have two names' ((Get-NugetgoWaveName $table 'm.test/b@v1.1.0') -ceq 'b-1.1.0' -and (Get-NugetgoWaveName $table 'm.test/a@v1.0.0') -ceq 'a') (Get-NugetgoWaveName $table 'm.test/b@v1.1.0')

$base = '1.10.0'; $listed = $base, "$base.2", "$base.10", "$base.11-int.1", '1.10.1'
Check 'the revision after the published ones, a rehearsal left aside' ((Get-NugetgoNextRevision $base $listed) -eq 11) (Get-NugetgoNextRevision $base $listed)
Check 'a version that is not there is revision 0, one that is there alone gives 1' ((Get-NugetgoNextRevision '1.1.0' '1.10.0', '11.1.0') -eq 0 -and (Get-NugetgoNextRevision '1.10.0' '1.10.0') -eq 1 -and (Get-NugetgoNextRevision '1.0.0') -eq 0) 'it does not'

$real = Import-PowerShellDataFile -LiteralPath (Join-Path $PSScriptRoot 'nugetgo-modules.psd1')
$order = Get-NugetgoWaveOrder $real $real.Keys
$early = @($order | Where-Object { $module = $_; @(Get-NugetgoWaveNeeds $real $module | Where-Object { $order.IndexOf($_) -gt $order.IndexOf($module) }).Count })
Check 'the module table has an order, and every row is in it once' ($order.Count -eq $real.Count -and -not $early.Count) ($early -join ' ')
Check 'and a name of its own for each' (@($order | ForEach-Object { Get-NugetgoWaveName $real $_ } | Sort-Object -Unique).Count -eq $real.Count) 'two rows share one'
$lost = @($real.Keys | ForEach-Object { $module = $_; $real[$module].ThirdPartyPackage | Where-Object { $_ } | Where-Object { $path = ($_ -split '=')[0]; $real.Keys -clike "$path@*" } | Where-Object { $path = ($_ -split '=')[0]; -not @(Get-NugetgoWaveNeeds $real $module | Where-Object { $_ -clike "$path@*" }).Count } | ForEach-Object { "$module $_" } })
Check 'a package that a row names at a version the table does not have is found' (-not $lost.Count) ($lost -join '; ')

# Every script of this folder is one that PowerShell can read: the long ones are run by no suite, and a merge once left its marks in one.
$broken = @(foreach ($script in Get-ChildItem -LiteralPath $PSScriptRoot -File | Where-Object { $_.Extension -in '.ps1', '.psm1', '.psd1' }) {
    $tokens = $errors = $null
    [void][System.Management.Automation.Language.Parser]::ParseFile($script.FullName, [ref]$tokens, [ref]$errors)
    if ($errors.Count) { "$($script.Name):$($errors[0].Extent.StartLineNumber)" }
})
Check 'every script of the folder parses' (-not $broken.Count) ($broken -join ', ')

Write-Host "ran $ran, failed $failed"
exit $failed
