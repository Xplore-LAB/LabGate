![LabGate · Register through labjoin and sign in as nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.md"><strong>简体中文</strong></a> ·
  <a href="#local-demo">Demo</a> ·
  <a href="#registration">Register</a> ·
  <a href="#deployment">Deploy</a> ·
  <a href="SECURITY.md">Security</a>
</p>

# Windows account registration over SSH

**LabGate gives each lab member a personal account on a shared GPU workstation.** New members connect to `labjoin` over SSH and choose a username and password. The form prints their personal login command, then the registration session closes.

With self-service registration, administrators configure Windows OpenSSH once and no longer need to hand out temporary passwords. Registration and sign-in use the same SSH port. There is no web service to host or custom client to install.

<p align="center">
  <a href="docs/images/signup.png"><img src="docs/images/signup.png" width="628" alt="LabGate demo showing a name, the username nova26, two hidden password entries and a personal SSH login command."></a>
</p>
<p align="center">
  Developer preview · <code>0.1.0-dev</code> · <a href="docs/images/retry.png">Password retry</a> · <a href="LICENSE">MIT</a>
</p>

## Local demo

Open PowerShell on **Windows x64** with Git and **Go 1.26 or later** installed. You can run the demo as a regular user without an SSH server.

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

Alternatively, [download the source ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip), extract it and run the last command in the directory containing `go.mod`. The first build may download Go dependencies.

**Try a password mismatch.** Use fictional details, choose `nova26` and mistype the confirmation. The form keeps the name and username, then prompts for both passwords again. Once they match, look for this message.

```text
DEMO  模拟完成，未创建任何账号。
示例命令仅供参考。
ssh nova26@192.0.2.10
```

This means the demo finished without creating an account. The `preview` build excludes the Windows account APIs and enrollment service. Press Enter to exit. The SSH command is an example only.

## Registration

If your lab already runs LabGate, open an interactive terminal on Windows, macOS or Linux. Replace `192.0.2.10` with your workstation address. Verify the host key fingerprint with your administrator before accepting it.

### 1. Register with the shared password

```sh
ssh labjoin@192.0.2.10
```

At the SSH password prompt, enter the **shared enrollment password** provided separately by your administrator. The `labjoin` account should open only the registration form. Omit `-T` to keep the interactive terminal enabled.

The form and detailed guides are in Simplified Chinese. Use these translations for both the demo and registration.

| Prompt | What to enter |
| --- | --- |
| 真实姓名 | Your name, 2–40 characters. |
| 用户名 | A username such as `nova26`. Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| 个人密码 | A personal password of at least 6 characters. Input is hidden. Windows may enforce a stricter policy. |
| 确认密码 | Repeat your personal password and press Enter to submit. |

### 2. Sign in with your account

After `注册成功` (registration successful), the session closes. Run the command printed by the form in your own terminal. For example, if you chose `nova26`, run the following command.

```sh
ssh nova26@192.0.2.10
```

Enter the **personal password** you just set. Run `whoami` to check your Windows identity. Use this personal account for future logins.

If the connection drops after submission, try signing in before registering again. If registration fails with `Permission denied (publickey)`, ask the administrator to check password authentication for `labjoin`. See the [troubleshooting guide (中文)](docs/USAGE.md).

## How it works

LabGate handles local Windows account provisioning for shared GPU workstations. Researchers run programs under their own Windows identities. Windows controls file access. GPU allocation, job scheduling and resource isolation require separate tools or policies.

| Component | Responsibility |
| --- | --- |
| [OpenSSH rules](deploy/gate.rules) | `ForceCommand` runs `labgate.exe signup` for the standard account `labjoin`. The rules block arbitrary commands, SFTP and forwarding. |
| [Terminal form](form_windows.go) | Checks the fields and confirms the password. The request contains only a name, a username and a password. Users cannot select a group or privilege level. |
| [Local transport](service_windows.go) | A Windows named pipe restricts callers. The form verifies the [service instance](identity.go) using TLS 1.3. |
| [Account creation](accounts_windows.go) | `LabGateEnroll` runs as `LocalSystem`. It creates a disabled standard account, adds it to the local Users group and `labmembers`, then enables it. |

## Deployment

> [!IMPORTANT]
> This is a developer preview. A customized build has completed real registration and personal login on an existing workstation. The generic installation and rollback procedure still needs end-to-end validation on a clean Windows host. Start with an isolated VM snapshot and keep a local administrator console open. [Test coverage (中文)](docs/REVIEW.md)

### Host requirements

- A standalone Windows x64 workstation with local accounts, a C: system drive and no domain membership.
- A running Windows OpenSSH Server and 64-bit Windows PowerShell 5.1 for staging.
- A private IPv4 destination and one trusted private client subnet, `/16` through `/32`.

### Build and preview the SSH rules

Run these commands from the repository root. The example addresses are for the preview only. The final command prints a configuration fragment without creating accounts, installing services or restarting SSH.

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\bin\labgate.exe version
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

Look for `LabGate 0.1.0-dev`, `Match User labjoin` and a `ForceCommand` rule pointing to `labgate.exe signup`. Follow the [deployment and rollback guide (中文)](docs/WINDOWS.md) to stage the service. Staging leaves `labjoin` disabled. Merge the rules manually and verify administrator access before enabling and testing registration in isolation.

### Before opening registration

- **Limit access.** Set a separate enrollment password of at least 20 characters when staging. It is reusable. Names are self-reported and a person can register multiple accounts. Restrict access to trusted networks and rotate the password when members leave.
- **Verify permissions.** Confirm that `labjoin` opens only the form and that a personal account can sign in. The rules apply only to SSH sessions. Review SMB, shared folders and other services that accept local credentials.
- **Plan for groups.** Sessions last up to four minutes. Each service instance allows six successful registrations per rolling hour. Restarting the service resets the counter.

## Contributing

Run these checks on Windows x64. The tests simulate account creation without creating Windows users. The full suite requires permission to create and connect to temporary local named pipes.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

To build the standalone demo, use the `preview` build tag.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

For bug reports, open an [issue](https://github.com/Xplore-LAB/LabGate/issues) with your Windows, OpenSSH and Go versions, minimal steps to reproduce the problem and redacted output. For security concerns, follow the [private reporting instructions (中文)](SECURITY.md).

LabGate is available under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY.md) for dependency licenses.
