# Deploy and roll back LabGate on Windows x64

[简体中文](WINDOWS.md) · [Windows x64 ZIP](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.1/LabGate-v0.1.0-preview.1-windows-x64.zip) · [Release notes](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.1)

This prerelease targets a standalone Windows x64 workstation with local accounts, a C: system drive, a running Windows OpenSSH Server and 64-bit Windows PowerShell 5.1. No Go installation is required. Test first on an isolated VM with a snapshot and a local administrator console. See [test coverage (中文)](REVIEW.md).

## 1. Verify and extract

Download the ZIP and [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.1/SHA256SUMS.txt). In the download directory, compare the full SHA-256 value with the release notes and checksum file. Stop on a mismatch.

```powershell
(Get-FileHash -Algorithm SHA256 -LiteralPath '.\LabGate-v0.1.0-preview.1-windows-x64.zip').Hash
```

The executables and scripts are unsigned. Review the source and scripts, and follow your organization's policy. If the ZIP carries an Internet mark, use Properties → Unblock only after confirming its origin and only where permitted. Extract all files to a fresh administrator-controlled directory.

Open elevated 64-bit Windows PowerShell 5.1 in the folder containing `bin` and `deploy`. If scripts are blocked, inspect `Get-ExecutionPolicy -List`. Where permitted, for a local default restriction only, `Set-ExecutionPolicy -Scope Process -ExecutionPolicy RemoteSigned` applies to this window. If signing is required or Group Policy restricts execution, stop and contact your administrator. See [PowerShell execution policies](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-5.1).

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

Expect `LabGate 0.1.0-preview.1` and `Preview policy checks passed.`. To try only the form, run `bin\LabGate-Demo.exe` with fictional details.

## 2. Preview and stage

Use the workstation's private IPv4 address for `$server`. Use a trusted private client subnet (`/16` through `/32`) for `$network`. Start with a single test client. Replace both example addresses. The preview only prints rules.

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

Confirm that `labjoin`, `labregistrars`, `labmembers`, `LabGateEnroll` and `C:\ProgramData\LabGate` are unused. From the same window, stage the service and enter a separate reusable enrollment password of at least 20 characters when prompted.

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

This creates a disabled standard user, dedicated groups, logon restrictions, a protected directory and a stopped manual-start service. It leaves SSH and the firewall unchanged. A failed staging attempt can leave partial resources. Inspect them before retrying.

## 3. Merge, verify and activate in isolation

Keep a protected backup of the active `sshd_config` and maintain local administrator access. Merge the contents of `C:\ProgramData\LabGate\labgate.conf` after global directives and before competing `Match` blocks. Never replace the entire configuration with the fragment. Review existing `AllowUsers` or `AllowGroups` restrictions and preserve administrator access. Both LabGate groups have SSH forwarding disabled by default.

Use your installed server executable and actual configuration path. Set `addr` to the test client, `laddr` to the host and `lport` to the SSH port. See [Windows OpenSSH configuration](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh-server-configuration).

```powershell
$config = 'C:\ProgramData\ssh\sshd_config'
sshd.exe -t -f $config
if ($LASTEXITCODE -ne 0) { throw 'Fix SSH configuration first.' }
sshd.exe -T -f $config -C 'user=labjoin,host=lab,addr=192.168.33.20,laddr=192.168.33.8,lport=22'
if ($LASTEXITCODE -ne 0) { throw 'Check effective SSH rules.' }
Get-LocalGroupMember labregistrars
Get-LocalGroupMember -SID S-1-5-32-544
```

Confirm `ForceCommand C:\ProgramData\LabGate\labgate.exe signup`, `PermitTTY yes`, `PermitUserRC no`, `DisableForwarding yes` and password authentication. Check that the source and destination restrictions cover both groups, administrator access is unchanged and users cannot modify the service, executable, parent directories or certificate. Stop on any failure.

Schedule the SSH restart to avoid disrupting other users. In the isolated test environment, start the service and reload SSH.

```powershell
Start-Service LabGateEnroll -ErrorAction Stop
if ((Get-Service LabGateEnroll).Status -ne 'Running') { throw 'Check LabGateEnroll.' }
Restart-Service sshd -ErrorAction Stop
Get-Service LabGateEnroll,sshd
```

Only after both services report `Running` and a new administrator connection succeeds, enable the test entry account.

```powershell
Enable-LocalUser labjoin -ErrorAction Stop
```

Recheck the effective rules, including group membership. Some versions only resolve groups after activation. Test registration, a password mismatch and personal sign-in using the [member instructions](../README.en.md). Confirm that `labjoin` cannot open a shell, transfer files, forward ports or use a desktop. Verify ordinary group membership and file permissions for the new account. Check SMB and any other services accepting Windows credentials separately. Keep registration disabled if any check fails.

Only after validation, consider extending access to a small trusted subnet. Rotate the shared password when members leave. Registration times out after four minutes. Each running service permits six successful registrations per rolling hour. Service startup is manual unless you explicitly change it.

## Pause and roll back

Disable the entry account with `Disable-LocalUser labjoin`. Once no registrations are in progress, run `Stop-Service LabGateEnroll`. Restore the protected SSH configuration, validate its syntax and restart SSH from a local console. Disabling registration preserves member accounts and data. Review member access under the restored policy.

To uninstall, verify the installed paths, SIDs, groups and service first. In a fresh administrator PowerShell, load `. .\deploy\Deny-Desktop.ps1` and, after verifying the group, use `Set-LabLogonDeny (Get-LocalGroup labregistrars).SID $false` to remove the four restrictions created for this group. Remove only the verified service, registration account, empty dedicated groups and installation directory. Preserve member accounts and files.
