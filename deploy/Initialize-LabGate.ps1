#requires -Version 5.1
[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][string]$Server,
    [Parameter(Mandatory=$true)][string]$Network,
    [switch]$Stage
)
$ErrorActionPreference='Stop'
function Test-PrivateIPv4([string]$value){
    $addr=$null
    if(-not [Net.IPAddress]::TryParse($value,[ref]$addr) -or $value -cne $addr.ToString()){return $false}
    $b=$addr.GetAddressBytes()
    return ($b.Length -eq 4 -and ($b[0] -eq 10 -or ($b[0] -eq 172 -and $b[1] -ge 16 -and $b[1] -le 31) -or ($b[0] -eq 192 -and $b[1] -eq 168)))
}
if(-not (Test-PrivateIPv4 $Server)){throw 'Specify a private IPv4 destination.'}
if($Network -notmatch '^([0-9.]+)/([0-9]{1,2})$'){throw 'Specify a single private IPv4 CIDR.'}
$base=$Matches[1]
$prefix=[int]$Matches[2]
if(-not (Test-PrivateIPv4 $base) -or $prefix -lt 16 -or $prefix -gt 32){throw 'Use /16 to /32 within a private network.'}
$bytes=([Net.IPAddress]$base).GetAddressBytes()
for($i=$prefix;$i -lt 32;$i++){
    if(($bytes[[Math]::Floor($i/8)] -band (128 -shr ($i%8))) -ne 0){throw 'Network must start at the subnet boundary.'}
}
$gateRules=[IO.File]::ReadAllText((Join-Path $PSScriptRoot 'gate.rules')).TrimEnd()
$template=[IO.File]::ReadAllText((Join-Path $PSScriptRoot 'sshd.template'))
$snippet=$template.Replace('@SERVER@',$Server).Replace('@NETWORK@',$Network).Replace('@GATE@',$gateRules)
if(-not $Stage){Write-Output $snippet;return}
if($PSVersionTable.PSEdition -ne 'Desktop' -or ![Environment]::Is64BitProcess){throw 'Use 64-bit Windows PowerShell 5.1.'}
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if(!([Security.Principal.WindowsPrincipal]$identity).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Administrator required for Stage.'}
if($env:ProgramData -ne 'C:\ProgramData' -or $env:SystemDrive -ne 'C:'){throw 'Requires standard Windows system paths.'}
$machine=Get-CimInstance -ClassName Win32_ComputerSystem
if($machine.PartOfDomain -or $machine.DomainRole -ge 4){throw 'Standalone workstations only.'}
if(-not (Get-NetIPAddress -AddressFamily IPv4 -IPAddress $Server -ErrorAction SilentlyContinue)){throw 'Server IP not found on this workstation.'}
$dir='C:\ProgramData\LabGate'
$binary=Join-Path $PSScriptRoot '..\bin\labgate.exe'
if(!(Test-Path -LiteralPath $binary -PathType Leaf)){throw 'Missing bin\labgate.exe. Extract the full Windows x64 release ZIP, or build from source.'}
if(Test-Path -LiteralPath $dir){throw 'Destination exists. Refusing to overwrite.'}
if(Get-LocalUser -Name labjoin -ErrorAction SilentlyContinue){throw 'Registration user exists.'}
foreach($group in @('labregistrars','labmembers')){
    if(Get-LocalGroup -Name $group -ErrorAction SilentlyContinue){throw "Group exists: $group"}
}
if(Get-Service -Name LabGateEnroll -ErrorAction SilentlyContinue){throw 'Service exists.'}
if((Get-Service -Name sshd).Status -ne 'Running'){throw 'Windows OpenSSH must already be running.'}
$secret=Read-Host 'New, unique labjoin password (20+ characters)' -AsSecureString
if($secret.Length -lt 20){throw 'Registration password too short.'}
. (Join-Path $PSScriptRoot 'Deny-Desktop.ps1')
$utf8=[Text.UTF8Encoding]::new($false)
try {
    $account=New-LocalUser -Name labjoin -Disabled -Password $secret -UserMayNotChangePassword -Description 'LabGate enrollment only'
    $reg=New-LocalGroup -Name labregistrars -Description 'LabGate restricted entrance'
    $members=New-LocalGroup -Name labmembers -Description 'LabGate ordinary members'
    Add-LocalGroupMember -Group $reg -Member $account
    Set-LabLogonDeny $reg.SID $true
    $sec=New-Object Security.AccessControl.DirectorySecurity
    $sec.SetSecurityDescriptorSddlForm('O:BAG:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;'+$reg.SID.Value+')')
    [void][IO.Directory]::CreateDirectory($dir,$sec)
    $folder=Get-Item -LiteralPath $dir -Force
    if(($folder.Attributes -band [IO.FileAttributes]::ReparsePoint) -or (Get-Acl -LiteralPath $dir).GetSecurityDescriptorSddlForm('Access') -ne $sec.GetSecurityDescriptorSddlForm('Access')){throw 'Unexpected target ACL or link.'}
    [IO.File]::Copy($binary,"$dir\labgate.exe",$false)
    if((Get-FileHash -LiteralPath "$dir\labgate.exe").Hash -ne (Get-FileHash -LiteralPath $binary).Hash){throw 'Copy failed.'}
    $cfg=@{Server=$Server;GateSID=$account.SID.Value;GroupSID=$members.SID.Value}
    [IO.File]::WriteAllText("$dir\settings.json",($cfg|ConvertTo-Json),$utf8)
    [IO.File]::WriteAllText("$dir\labgate.conf",$snippet,$utf8)
    New-Service -Name LabGateEnroll -BinaryPathName "$dir\labgate.exe service" -StartupType Manual -DisplayName 'LabGate account enrollment'|Out-Null
    Write-Host "Staged only. Review $dir\labgate.conf and docs/WINDOWS.md. Account disabled. Service stopped."
} finally {
    $secret.Dispose()
}
