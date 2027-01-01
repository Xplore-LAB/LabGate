![LabGate · Register through labjoin and sign in as nova26](docs/images/labgate.svg)

<p align="center">
  <a href="README.md"><strong>简体中文</strong></a> ·
  <a href="#registration">Register</a> ·
  <a href="#local-demo">Demo</a> ·
  <a href="#deployment">Deploy</a> ·
  <a href="SECURITY.md">Security</a>
</p>

<p align="center">
  <strong><a href="https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz">Download Linux x64</a></strong> ·
  <strong><a href="https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip">Download the Windows x64 package</a></strong> ·
  <a href="https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2">Prerelease v0.1.0-preview.2</a>
</p>

# Linux and Windows account registration over SSH

**LabGate lets researchers share a GPU workstation while keeping individual Linux or Windows accounts.** The `labjoin` account opens a registration form over SSH. Members choose a username and password, receive their personal login command and reconnect under their own name.

Registration and sign-in use the same OpenSSH port. Administrators no longer need to create accounts by hand or distribute temporary passwords.

<p align="center">
  <a href="docs/REVIEW.md" title="Developer preview and test coverage"><img src="docs/images/badges/preview.svg" width="87" height="26" alt="Preview"></a>
  <a href="docs/LINUX.en.md" title="Ubuntu 24.04 LTS"><img src="docs/images/badges/linux.svg" width="94" height="26" alt="Linux x64"></a>
  <a href="docs/WINDOWS.en.md" title="Windows x64 deployment guide"><img src="docs/images/badges/windows.svg" width="107" height="26" alt="Windows x64"></a>
  <a href="go.mod" title="Go 1.26+ module requirements"><img src="docs/images/badges/go.svg" width="78" height="26" alt="Go 1.26+"></a>
  <a href="LICENSE" title="MIT License"><img src="docs/images/badges/mit.svg" width="61" height="26" alt="MIT"></a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="632" alt="The local demo takes a fictional name and username, hides both password entries and prints ssh nova26@192.0.2.10 without creating an account.">
  </picture>
  <br>
  <sub>Local demo with fictional data · <a href="docs/images/signup.png">Still image</a> · <a href="docs/images/retry.png">Password retry</a> · <a href="internal/labgate/demo.go">Demo source</a></sub>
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

Enter the **personal password** you just set. Run `whoami` to verify your identity.

<details>
<summary><strong>Form requirements, interrupted connections and authentication errors</strong></summary>

| Field or symptom | What to do |
| --- | --- |
| Name | Enter your name using 2–40 characters. |
| Username | Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| Personal password | Enter at least 6 characters and repeat the same password. Your host may enforce a stricter policy. |
| Disconnected after submission | A successful registration closes the connection. If you missed the result, try signing in before registering again. |
| `Permission denied (publickey)` | Check the registration account, host address and permitted network. Ask the administrator to check password authentication for that account. |

See the [troubleshooting guide (中文)](docs/USAGE.md) for more examples.

</details>

## <picture><img src="docs/images/icons/demo.svg" width="34" height="26" align="absmiddle" alt=""></picture>Local demo

**Linux x64** · [Download the Linux archive](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz), extract it and run `./bin/labgate-demo` from its directory. Use fictional data. The demo requires no sudo and creates no accounts.

**Windows x64** · [Download the Windows x64 package](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip), extract it and double-click `bin\LabGate-Demo.exe`. The demo runs without administrator privileges, Go or an SSH server. Use fictional data. It creates no accounts. Press Enter to exit.

## <picture><img src="docs/images/icons/deploy.svg" width="34" height="26" align="absmiddle" alt=""></picture>Deployment

> [!IMPORTANT]
> **v0.1.0-preview.2 is an unsigned prerelease.** Start with a VM snapshot and a local administrator console. Linux account creation was tested in an isolated filesystem. Live SSH sign-in and rollback on clean hosts still need verification. [Test coverage (中文)](docs/REVIEW.md)

### Linux x64 · Ubuntu 24.04 LTS

#### 1. Download and check the package

Save the [Linux x64 archive](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) and [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) in a new directory writable only by the administrator. Use a local-account Ubuntu 24.04 x64 host with systemd and OpenSSH Server. No Git or Go installation is required.

```bash
grep '  LabGate-v0\.1\.0-preview\.2-linux-x64\.tar\.gz$' SHA256SUMS.txt | sha256sum -c - &&
tar -xzf LabGate-v0.1.0-preview.2-linux-x64.tar.gz &&
cd LabGate-v0.1.0-preview.2-linux-x64 &&
./bin/labgate version
```

#### 2. Set the addresses and stage the service

Replace the server and client addresses. Start with a single trusted client using a `/32`. Preview the rules first.

```bash
server=192.168.33.8
network=192.168.33.20/32
./bin/labgate plan "$server" "$network"
```

Review the addresses, forced command and forwarding restrictions. Stage in the same Bash session. The gate stays locked and the existing SSH configuration stays unchanged.

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

#### 3. Merge the rules and verify access

Follow the [Linux deployment guide](docs/LINUX.en.md) to back up the active configuration and merge `/etc/labgate/sshd.fragment` at the end. Check allowed and blocked connections, administrator access and the service. Set the enrollment password, activate `labjoin` in isolation and test registration and personal sign-in.

### Windows x64

#### 1. Download and check the package

Download [LabGate-v0.1.0-preview.2-windows-x64.zip](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) and [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt). Choose the `windows-x64` ZIP. GitHub's automatic `Source code` archives contain no executables. **Deployment requires neither Git nor Go.**

Use a standalone Windows x64 workstation with a C: system drive, no domain membership and a running Windows OpenSSH Server. [Verify the ZIP checksum](docs/WINDOWS.en.md) and extract the entire archive into a fresh directory. Open **64-bit Windows PowerShell 5.1** as administrator in the directory containing `bin` and `deploy`.

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

Look for `LabGate 0.1.0-preview.2` and `Preview policy checks passed.`. If scripts are blocked or checks fail, consult the [deployment guide](docs/WINDOWS.en.md) before proceeding.

#### 2. Set the addresses and stage the service

Replace `$server` with the workstation's private IPv4 address and `$network` with the trusted client subnet. Start with a single test client using its address followed by `/32`. This preview leaves the host unchanged.

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

Verify the addresses, `Match User labjoin` and `ForceCommand`. Then run the next command in the same window. Enter a separate enrollment password of at least 20 characters when prompted.

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

Staging creates a disabled entry account, dedicated groups and a stopped service with manual startup. It writes `C:\ProgramData\LabGate\labgate.conf` and leaves the active SSH configuration unchanged.

#### 3. Merge the rules and verify access

Back up the active `sshd_config`. Follow the [activation and rollback procedure](docs/WINDOWS.en.md) to merge the fragment, check syntax, effective permissions and administrator access, start the service, restart SSH and enable `labjoin` in isolation. **Do not replace the entire configuration with the fragment.**

Use the test client to [register and sign in](#registration). Confirm that the shared account opens only the form. Once verified, give members the address and host fingerprint and share the enrollment password separately.

### Before opening registration

- **Access.** Use at least 20 characters for the shared password. Linux administrators check this length manually. It is reusable, names are self-reported and a person can register multiple accounts. Restrict access to trusted networks and rotate the password when members leave.
- **Permissions.** Confirm that `labjoin` opens only the form and that a personal account can sign in. SSH rules apply only to SSH sessions. Review SMB, shared folders and other services that accept local credentials.
- **Capacity.** Sessions last up to four minutes. Each service instance allows six successful registrations per rolling hour. Restarting the service resets the counter.

## <picture><img src="docs/images/icons/architecture.svg" width="34" height="26" align="absmiddle" alt=""></picture>How it works

LabGate handles local account provisioning for research labs. Each member runs programs under their own identity. The host controls file access. GPU allocation, job scheduling and resource isolation require separate tools or policies.

| Component | Responsibility |
| --- | --- |
| [Linux entry](internal/labgate/run_linux.go) | OpenSSH forces the dedicated login shell into the form. The client checks the SSH source and destination. |
| [Linux broker](internal/labgate/service_linux.go) | Both ends check Unix socket peer credentials. The [local account provider](internal/labgate/accounts_linux.go) creates an expired user and verifies group membership before activation. |
| [Windows entry](deploy/gate.rules) | `labjoin` is a standard account. `ForceCommand` starts only the form. The rules block SFTP and forwarding. |
| [Terminal form](internal/labgate/form.go) | Sends only a name, a username and a password. Members cannot choose groups or privilege levels. |
| [Windows transport](internal/labgate/service_windows.go) | A Windows named pipe restricts callers. The form verifies the [service instance](internal/labgate/identity.go) using TLS 1.3. |
| [Windows accounts](internal/labgate/accounts_windows.go) | `LabGateEnroll` runs as `LocalSystem`. It creates a disabled standard account, adds it to the local Users group and `labmembers`, then enables it. |

## <picture><img src="docs/images/icons/contribute.svg" width="34" height="26" align="absmiddle" alt=""></picture>Contributing

[Entry point](main.go) · [Source and tests](internal/labgate) · [Deployment scripts](deploy)

Open an [issue](https://github.com/Xplore-LAB/LabGate/issues) with relevant versions, minimal steps to reproduce the problem and redacted output. For security concerns, follow the [private reporting instructions (中文)](SECURITY.md).

<details>
<summary><strong>Run, build and test from source (Go required for development only)</strong></summary>

For development on Linux or Windows x64, install Git and Go 1.26 or later.

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go mod download
go mod verify
go run -tags preview .
```

On Linux x64, run these commands after cloning. Unit tests use simulated account management commands.

```bash
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate .
go build -trimpath -buildvcs=false -tags preview -o bin/labgate-demo .
```

Run these checks on Windows x64. Tests simulate account creation without creating Windows users. The full suite requires permission to create and connect to temporary local named pipes.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Test-Preview.ps1
```

Use the `preview` build tag to distribute the form on its own.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

</details>

[MIT License](LICENSE) · [Third-party notices](docs/licenses/README.md) · [简体中文](README.md)
