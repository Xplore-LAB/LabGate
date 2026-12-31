#requires -Version 5.1
# Read-only: checks the generated fragment, without running -Stage or changing sshd.
$ErrorActionPreference = 'Stop'
$preview = Join-Path $PSScriptRoot 'Initialize-LabGate.ps1'
$fragment = & $preview -Server 192.168.33.8 -Network 192.168.33.0/24
if ($fragment -match '@[A-Z]+@') { throw 'Unresolved placeholder.' }
$entrance = ($fragment -split '(?im)^Match Group labmembers\s*$', 2)[0]
foreach ($directive in @(
    'ForceCommand C:\ProgramData\LabGate\labgate.exe signup',
    'PermitTTY yes', 'DisableForwarding yes', 'PermitListen none',
    'AllowAgentForwarding no', 'PermitUserRC no', 'MaxSessions 1'
)) {
    if ([regex]::Matches($entrance, '(?im)^[ \t]*'+[regex]::Escape($directive)+'[ \t]*\r?$').Count -ne 2) {
        throw "Missing restriction for the user or group: $directive"
    }
}
if ($fragment -notmatch '(?m)^Match Group labmembers\s*$' -or
    $fragment -match '(?im)^\s*PermitOpen\s+(?!none)[^ \r\n]+' -or
    $fragment -match '(?im)^\s*AllowTcpForwarding\s+(?!no)[^ \r\n]+') {
    throw 'Unexpected session policy.'
}
foreach ($case in @(
    @{ Server='127.0.0.1'; Network='192.168.33.0/24' },
    @{ Server='192.168.33.8'; Network='0.0.0.0/0' },
    @{ Server='192.168.33.8'; Network='192.168.33.1/24' },
    @{ Server='192.168.33.8'; Network='192.168.33.0/33' }
)) {
    $rejected = $false
    try { $null = & $preview @case } catch { $rejected = $true }
    if (-not $rejected) { throw 'Invalid source or destination accepted.' }
}
Write-Output 'Preview policy checks passed.'
