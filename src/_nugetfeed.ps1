# _nugetfeed.ps1 - a question to a NuGet feed that one bad answer does not decide.
#
# Dot-sourced by _nugetpush.ps1 (the release's push), tools/pushnuget/GoApiCompat.psm1 (the binary-compatibility guard)
# and tools/nugetgo/NugetgoClosure.psm1 (the published-closure check). nuget.org answered 304 to a plain request for a
# version list, at the end of a 198-minute pack, and the pack was thrown away.

Add-Type -AssemblyName System.Net.Http

# Windows PowerShell's .NET Framework may not offer TLS 1.2 by default, and nuget.org accepts nothing older.
if ($PSVersionTable.PSEdition -ne 'Core') {
    [System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor [System.Net.SecurityProtocolType]::Tls12
}

# The seconds between one request to the feed and the next while it does not answer.
$script:GoNuGetFeedRetryPauses = @(2, 5, 15, 30)

# How a pause is spent, unless a caller passes its own (the selftests record the seconds instead).
$script:GoNuGetFeedSleep = { param([int]$Seconds) Start-Sleep -Seconds $Seconds }

# The feed's answer for $Url: 200, or 404 for something never published. Any other status, and a request that does not
# complete, is asked again after a pause. A repeat asks for an uncached answer. When the last try fails too, its response
# is returned or its error thrown, and the caller names it. $Sleep is how a pause is spent.
function Get-GoNuGetFeedResponse([System.Net.Http.HttpClient]$Client, [string]$Url, [scriptblock]$Sleep = $script:GoNuGetFeedSleep) {
    for ($try = 0; ; $try++) {
        $request = New-Object System.Net.Http.HttpRequestMessage ([System.Net.Http.HttpMethod]::Get), $Url
        if ($try) { $request.Headers.CacheControl = New-Object System.Net.Http.Headers.CacheControlHeaderValue -Property @{ NoCache = $true } }
        $last = $try -ge $script:GoNuGetFeedRetryPauses.Count
        try {
            $response = $Client.SendAsync($request).GetAwaiter().GetResult()
            if ($last -or [int]$response.StatusCode -in 200, 404) { return $response }
            $why = "answered $([int]$response.StatusCode)"
            $response.Dispose()
        }
        catch {
            if ($last) { throw }
            $why = "did not answer ($($_.Exception.GetBaseException().Message))"
        }
        $pause = $script:GoNuGetFeedRetryPauses[$try]
        Write-Warning "$Url $why; asking again in $pause s"
        [void](& $Sleep $pause)
    }
}
