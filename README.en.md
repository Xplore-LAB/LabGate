# LabGate

**Self-service Windows account registration over SSH** · [简体中文](README.md) · [Deployment guide (中文)](docs/WINDOWS.md) · [Security (中文)](SECURITY.md)

New lab members can create a standard local account on a shared Windows workstation using an SSH client. Each person chooses a username and password. Administrators set up the host once and never need to hand out temporary personal passwords.

The `labjoin` account opens a registration form on the existing Windows OpenSSH port. After enrollment, the session closes and the user reconnects with their own account. No web frontend, additional listening port or custom SSH client is required.

<a href="docs/images/signup.png"><img src="docs/images/signup.png" width="680" alt="LabGate terminal demo showing a name, a username, two hidden password fields and the SSH command for the new account."></a>

*The terminal interface is currently in Simplified Chinese. This local demo uses fictional data. [View the narrow terminal and password retry example](docs/images/retry.png).*

## Register on a configured workstation

Use an interactive SSH client on Windows, macOS or Linux. Replace `192.0.2.10` with the address supplied by the administrator. Verify the host key fingerprint with the administrator before accepting a new host key.

**1. Connect to the registration account**

```sh
ssh labjoin@192.0.2.10
```

Enter the **shared enrollment password** provided by the administrator. Keep the interactive terminal enabled by omitting `-T`.

| Prompt | What to enter |
| --- | --- |
| 真实姓名 | Your name, using 2–40 characters. |
| 用户名 | Choose a username such as `nova26`. Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| 个人密码 | Choose a password of at least 6 characters. Input is hidden. |
| 确认密码 | Enter the same personal password again. |

**2. Sign in with your personal account**

After `注册成功` appears, the registration session closes. Run the command shown in your own terminal and enter the **personal password** you just chose. For example, if your username is `nova26`, use the following command for future sessions.

```sh
ssh nova26@192.0.2.10
```

## Try the local demo

On Windows x64 with **Go 1.26 or later**, open PowerShell in the directory containing `go.mod`.

```powershell
go run -tags preview .
```

The first build may download Go dependencies. The preview build excludes the service and the Windows account management code. It requires no administrator privileges and never contacts the workstation. Use fictional data and try deliberately mismatching the second password to see how retries work.

## Evaluate a deployment

> **Developer preview · `0.1.0-dev`**
>
> A customized build has been tested for enrollment and personal SSH login on an existing workstation. The generic staging and rollback procedure still needs end-to-end testing on a clean Windows host. Start with an isolated VM snapshot and keep a local administrator console available. [Test coverage (中文)](docs/REVIEW.md)

The deployment template targets a standalone Windows x64 workstation with local accounts, a C: system drive, a running Windows OpenSSH Server and 64-bit Windows PowerShell 5.1. You will need the host's private IPv4 address and a trusted client subnet.

### Build and preview the OpenSSH configuration

Run these commands from the repository root. The last command prints the proposed configuration using example network settings. It does not create accounts, install a service or restart SSH.

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

Read the [Windows deployment and rollback guide (中文)](docs/WINDOWS.md) before staging. Staging leaves the registration account disabled. Review and merge the rules into your existing SSH configuration, verify administrator access and test the restrictions in isolation before opening enrollment.

### How account provisioning works

| Component | Responsibility |
| --- | --- |
| OpenSSH | `ForceCommand` runs `labgate.exe signup` for `labjoin`. The supplied rules block arbitrary commands, SFTP and forwarding for that account. |
| Local transport | The form sends requests over a Windows named pipe with access controls. It verifies the service instance using TLS 1.3. |
| Windows service | `LabGateEnroll` runs as `LocalSystem` and calls Windows account APIs. It creates a disabled account and enables it after adding it to the local Users group and `labmembers`. |

### Before opening enrollment

- **Restrict access.** The shared password is reusable. A self-reported name does not verify identity or prevent multiple registrations. Limit access to trusted networks and rotate the shared password when members leave.
- **Review other services.** OpenSSH rules apply only to SSH sessions. Review SMB, shared folders and other services that accept local Windows credentials. File access depends on the host's permissions.
- **Check the host policy.** LabGate requires at least 6 characters for personal passwords. Windows may enforce stricter requirements. The deployment tool leaves those settings unchanged.
- **Plan for limits.** Each session lasts up to four minutes. Each service instance allows six successful registrations per rolling hour. Restarting the service resets the counter.

## Development and testing

Tests use a simulated account creation callback. The full test suite requires permission to create and connect to temporary local named pipes. It does not create Windows users.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

To build the standalone demo, run the following command from the repository root.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

## License

[MIT](LICENSE). See [third-party notices](THIRD_PARTY.md) for dependency licenses.
