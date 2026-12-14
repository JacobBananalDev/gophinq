if ($PSVersionTable.PSVersion -lt [version]'7.3') {
    [Console]::Error.WriteLine('PowerShell 7.3 or later is required to preserve arguments.')
    exit 1
}

$ErrorActionPreference = 'Stop'
$PSNativeCommandArgumentPassing = 'Standard'
$PSNativeCommandUseErrorActionPreference = $false

Push-Location -LiteralPath $PSScriptRoot
try {
    & go run ./cmd/task @args
    exit $LASTEXITCODE
}
finally {
    Pop-Location
}
