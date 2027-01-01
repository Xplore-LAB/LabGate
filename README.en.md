![LabGate · Register through labjoin and sign in as nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.md"><strong>简体中文</strong></a> ·
  <a href="#registration">Register</a> ·
  <a href="#local-demo">Demo</a> ·
  <a href="#deployment">Deploy</a> ·
  <a href="SECURITY.md">Security</a>
</p>

# Windows account registration over SSH

**LabGate lets researchers share a GPU workstation while keeping individual Windows accounts.** The `labjoin` account opens a registration form over SSH. Members choose a username and password, receive their personal login command and reconnect under their own name.

Registration and sign-in use the same Windows OpenSSH port. Administrators no longer need to create accounts by hand or distribute temporary passwords.

<p align="center">
  <a href="docs/REVIEW.md" title="Developer preview and test coverage"><img src="docs/images/badges/preview.svg" width="87" height="26" alt="Preview"></a>
  <a href="docs/WINDOWS.md" title="Windows x64 deployment guide"><img src="docs/images/badges/windows.svg" width="107" height="26" alt="Windows x64"></a>
  <a href="go.mod" title="Go 1.26+ module requirements"><img src="docs/images/badges/go.svg" width="78" height="26" alt="Go 1.26+"></a>
  <a href="LICENSE" title="MIT License"><img src="docs/images/badges/mit.svg" width="61" height="26" alt="MIT"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="632" alt="The local demo takes a fictional name and username, hides both password entries and prints ssh nova26@192.0.2.10 without creating an account.">
  </picture>
  <br>
  <sub>Local demo with fictional data · <a href="docs/images/signup.png">Still image</a> · <a href="docs/images/retry.png">Password retry</a> · <a href="internal/labgate/demo_windows.go">Demo source</a></sub>
</p>

## <picture><img src="docs/images/icons/register.svg" width="34" height="26" align="absmiddle" alt=""></picture>Registration

If your lab already runs LabGate, open a terminal on Windows, macOS or Linux. You can register without downloading the project. Replace `192.0.2.10` with your workstation address. Verify the SSH host key fingerprint with your administrator before accepting it.

**1. Open the registration form**

```sh
ssh labjoin@192.0.2.10
```

Enter the **shared password** supplied by your administrator. The Chinese form asks for your name (真实姓名), username (用户名), personal password (个人密码) and confirmation (确认密码). Use at least 6 characters. Password input is hidden. Leave out `-T` to keep the interactive terminal enabled.

**2. Sign in with your personal account**

After `注册成功` (registration successful), the session closes. Run the command printed by the form in your own terminal. If you chose `nova26`, use this command for all future logins.

```sh
ssh nova26@192.0.2.10
```

Enter the **personal password** you just set. Run `whoami` to verify your Windows identity.

<details>
<summary><strong>Form requirements, interrupted connections and authentication errors</strong></summary>

| Field or symptom | What to do |
| --- | --- |
| Name | Enter your name using 2–40 characters. |
| Username | Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| Personal password | Enter at least 6 characters and repeat the same password. Windows may enforce a stricter policy. |
| Disconnected after submission | A successful registration closes the connection. If you missed the result, try signing in before registering again. |
| `Permission denied (publickey)` | Check the registration account, host address and permitted network. Ask the administrator to check password authentication for that account. |

See the [troubleshooting guide (中文)](docs/USAGE.md) for more examples.

</details>

## <picture><img src="docs/images/icons/demo.svg" width="34" height="26" align="absmiddle" alt=""></picture>Local demo

Open PowerShell on **Windows x64** with Git and **Go 1.26 or later** installed. The demo runs as a regular user without an SSH server.

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

Alternatively, [download the source ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip), extract it and run the last command in the directory containing `go.mod`. The first build may download dependencies.

Try fictional details and mistype the password confirmation. The form keeps your name and username and prompts for both passwords again. Press Enter to exit when you see `模拟完成，未创建任何账号` (demo complete, no account created). The `preview` build excludes the registration service and Windows account APIs.

## <picture><img src="docs/images/icons/deploy.svg" width="34" height="26" align="absmiddle" alt=""></picture>Deployment

> [!IMPORTANT]
> **Developer preview `0.1.0-dev`.** A customized build has completed real registration and personal login on an existing workstation. The generic installation and rollback procedure still needs end-to-end testing on a clean Windows host. Start with an isolated VM snapshot and keep a local administrator console open. [Test coverage (中文)](docs/REVIEW.md)

- **Host** — Standalone Windows x64 with local accounts, a C: system drive and no domain membership.
- **Software** — A running Windows OpenSSH Server and 64-bit Windows PowerShell 5.1 for staging.
- **Network** — A private IPv4 destination and one trusted private client subnet (`/16` through `/32`).

### Build and preview the SSH rules

Run these commands from the repository root to build the executable and preview the SSH rules. The addresses are examples. These commands do not create accounts, install services or restart SSH.

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\bin\labgate.exe version
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

Look for `Match User labjoin` and a `ForceCommand` rule pointing to `labgate.exe signup`. Follow the [deployment and rollback guide (中文)](docs/WINDOWS.md) to stage the service. Staging leaves the entry account disabled. Merge the rules manually and verify administrator access before enabling and testing registration in isolation.

### Before opening registration

- **Access.** The shared enrollment password requires at least 20 characters. It is reusable, names are self-reported and a person can register multiple accounts. Restrict access to trusted networks and rotate the password when members leave.
- **Permissions.** Confirm that `labjoin` opens only the form and that a personal account can sign in. SSH rules apply only to SSH sessions. Review SMB, shared folders and other services that accept local credentials.
- **Capacity.** Sessions last up to four minutes. Each service instance allows six successful registrations per rolling hour. Restarting the service resets the counter.

## <picture><img src="docs/images/icons/architecture.svg" width="34" height="26" align="absmiddle" alt=""></picture>How it works

LabGate handles Windows account provisioning for research labs. Each member runs programs under their own Windows identity. Windows controls file access. GPU allocation, job scheduling and resource isolation require separate tools or policies.

| Component | Responsibility |
| --- | --- |
| [OpenSSH rules](deploy/gate.rules) | `labjoin` is a standard account. `ForceCommand` starts only the form. The rules block SFTP and forwarding. |
| [Terminal form](internal/labgate/form_windows.go) | Sends only a name, a username and a password. Members cannot choose groups or privilege levels. |
| [Local transport](internal/labgate/service_windows.go) | A Windows named pipe restricts callers. The form verifies the [service instance](internal/labgate/identity.go) using TLS 1.3. |
| [Account creation](internal/labgate/accounts_windows.go) | `LabGateEnroll` runs as `LocalSystem`. It creates a disabled standard account, adds it to the local Users group and `labmembers`, then enables it. |

## <picture><img src="docs/images/icons/contribute.svg" width="34" height="26" align="absmiddle" alt=""></picture>Contributing

[Entry point](main.go) · [Source and tests](internal/labgate) · [Deployment scripts](deploy)

Open an [issue](https://github.com/Xplore-LAB/LabGate/issues) with relevant versions, minimal steps to reproduce the problem and redacted output. For security concerns, follow the [private reporting instructions (中文)](SECURITY.md).

<details>
<summary><strong>Run tests and build the standalone demo</strong></summary>

Run these checks on Windows x64. Tests simulate account creation without creating Windows users. The full suite requires permission to create and connect to temporary local named pipes.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

Use the `preview` build tag to distribute the form on its own.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

</details>

[MIT License](LICENSE) · [Third-party notices](docs/licenses/README.md) · [简体中文](README.md)
