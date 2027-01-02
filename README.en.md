<div align="center">

<img src="docs/images/wordmark.svg" alt="LabGate" width="75%">

<p>One shared GPU workstation. A personal account for every lab member.<br>
<em>Self-service SSH registration for Linux and Windows</em></p>

[![GitHub Stars][badge-stars]](https://github.com/Xplore-LAB/LabGate/stargazers) [![GitHub Watchers][badge-watchers]](https://github.com/Xplore-LAB/LabGate/watchers) [![GitHub Forks][badge-forks]](https://github.com/Xplore-LAB/LabGate/forks) [![Go 1.26+][badge-go]](go.mod) [![MIT License][badge-license]](LICENSE)

[![GitHub Release][badge-release]](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) [![Download Linux x64][badge-linux]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz "Download Linux x64") [![Download Windows x64][badge-win]](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip "Download Windows x64")

[简体中文](README.md) | [English](README.en.md) | [Register](#registration) | [Deploy](#deployment)

</div>

## ⚡ Overview

**LabGate** lets lab members create their own local accounts on a shared Linux or Windows workstation over SSH. An administrator sets it up once. New members choose a username and a password in their terminal, then sign in under their own name.

Registration and sign-in share the existing OpenSSH port. The `labjoin` account opens only the registration form and disconnects when registration is complete.

<p align="center">
  <a name="local-demo"></a>
  <picture>
    <source media="(prefers-reduced-motion: reduce)" srcset="docs/images/signup.png">
    <img src="docs/images/registration.gif" width="600" alt="A member enters a name, chooses nova26, confirms a hidden password and sees the personal SSH command.">
  </picture>
  <br>
  <sub>Local demo · No account created · <a href="docs/images/signup.png">Still image</a> · <a href="docs/images/retry.png">Password retry</a></sub>
</p>

<details>
<summary><strong>Try the form on your own computer</strong></summary>

Download the package for your platform above, check the SHA-256 digest on the [release page](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) and extract the archive. The demo needs no administrator privileges or SSH server. Use fictional information only.

- **Linux x64** — Run `./bin/labgate-demo` from the extracted directory.
- **Windows x64** — Double-click `bin\LabGate-Demo.exe` and press Enter to exit.

[View demo source](internal/labgate/demo.go)

</details>

## <a name="registration"></a>🔑 Registration

If your lab already runs LabGate, **you don't need to download anything**. Open a terminal and replace `192.0.2.10` with the workstation address from your administrator.

**1. Open the registration form**

```sh
ssh labjoin@192.0.2.10
```

Verify the host fingerprint with your administrator on first connection. Enter the **shared enrollment password** at the SSH prompt. In the form, enter your name and username, then type your **personal password** twice. Both entries are hidden.

**2. Sign in to your account**

Copy the command the form displays. For example, a member who chose `nova26` signs in with the following command.

```sh
ssh nova26@192.0.2.10
```

Enter your personal password. Run `whoami` to check your identity.

<details>
<summary><strong>Usernames, passwords and connection issues</strong></summary>

| Field or symptom | What to do |
| --- | --- |
| Name | Enter 2–40 characters. |
| Username | Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| Personal password | Enter at least 6 characters twice. The host may require more. |
| Interactive terminal required | Omit `-T` so the form can hide password input. |
| Disconnected after submission | The session closes after registration. If you missed the result, try signing in before registering again. |
| `Permission denied (publickey)` | Check the account, address and permitted network. Ask the administrator to verify password authentication. |

[Member guide in Chinese](docs/USAGE.md)

</details>

## <a name="deployment"></a>🚀 Deployment

Choose the package for the workstation. Both include prebuilt binaries and require neither Git nor Go.

| Workstation | Download | Setup and rollback |
| --- | --- | --- |
| Ubuntu 24.04 LTS x64 | [Linux · tar.gz](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) | [Linux guide](docs/LINUX.en.md) |
| Windows x64 | [Windows · ZIP](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) | [Windows guide](docs/WINDOWS.en.md) |

> [!IMPORTANT]
> [v0.1.0-preview.2](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2) is an unsigned prerelease. End-to-end sign-in and rollback still need clean-host validation. Test in an isolated VM with a snapshot and local administrator access. [Test coverage in Chinese](docs/REVIEW.md)

1. **Verify and extract.** Check the archive against [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt), extract it and open `START-HERE.txt`.
2. **Preview and stage.** Set the server address and trusted client subnet. Review the rules before staging. Registration stays disabled.
3. **Validate and activate.** Back up and merge SSH rules, confirm administrator access and gate restrictions, then test registration and personal sign-in.

<details>
<summary><strong>Linux x64 · Ubuntu 24.04 LTS · Bash commands</strong></summary>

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

</details>

<details>
<summary><strong>Windows x64 · PowerShell 5.1 commands</strong></summary>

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

</details>

## <a name="how-it-works"></a>🔒 Access and limits

- **Shared entry.** Restrict `labjoin` to trusted networks. Choose a separate enrollment password of at least 20 characters. Linux administrators check its length manually. Rotate it when members leave.
- **Personal accounts.** New users join `labmembers`. Host permissions govern file access. Review shared directories, SMB and other services accepting local credentials. GPU allocation, job scheduling and resource isolation require separate configuration.
- **Registration limits.** Each session lasts up to four minutes. A service instance allows six successful registrations per rolling hour. Restarting resets the counter. Names are self-reported and the shared password does not enforce one account per person.

<details>
<summary><strong>How the gate and the privileged service work</strong></summary>

The [terminal form](internal/labgate/form.go) sends only a name, username and password. Members cannot choose privileges or groups.

| Platform | Gate and local transport | Provisioning |
| --- | --- | --- |
| Linux | The [login shell](internal/labgate/run_linux.go) checks connection addresses. Both ends check [Unix socket](internal/labgate/service_linux.go) peer credentials. | The [account provider](internal/labgate/accounts_linux.go) creates an expired account and checks its groups before setting the password and activating it. |
| Windows | [SSH rules](deploy/gate.rules) force the form. A [named pipe](internal/labgate/service_windows.go) restricts callers. TLS 1.3 verifies the [service identity](internal/labgate/identity.go). | The [LocalSystem service](internal/labgate/accounts_windows.go) adds the disabled account to Users and labmembers before activation. |

</details>

## <a name="contributing"></a>🛠️ Contributing

[Entry point](main.go) · [Source and tests](internal/labgate) · [Deployment scripts](deploy) · [Report an issue](https://github.com/Xplore-LAB/LabGate/issues)

Include the version, minimal steps to reproduce and redacted output. Report security concerns privately using the [security guide in Chinese](SECURITY.md).

<details>
<summary><strong>Run, build and test from source (Go required for development only)</strong></summary>

For development on Linux or Windows x64, install Git and Go 1.26 or later.

```sh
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

[badge-stars]: https://img.shields.io/github/stars/Xplore-LAB/LabGate?style=flat-square&color=DAA520
[badge-watchers]: https://img.shields.io/github/watchers/Xplore-LAB/LabGate?style=flat-square
[badge-forks]: https://img.shields.io/github/forks/Xplore-LAB/LabGate?style=flat-square
[badge-go]: https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go&logoColor=white
[badge-license]: https://img.shields.io/github/license/Xplore-LAB/LabGate?style=flat-square
[badge-release]: https://img.shields.io/github/v/release/Xplore-LAB/LabGate?include_prereleases&style=flat-square&logo=github&logoColor=white&label=release
[badge-linux]: https://img.shields.io/badge/Linux-x64-E95420?style=flat-square&logo=linux&logoColor=white
[badge-win]: https://img.shields.io/badge/Windows-x64-0078D4?style=flat-square&logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0id2hpdGUiPjxwYXRoIGQ9Ik0wIDBoMTEuNHYxMS40SDB6TTEyLjYgMEgyNHYxMS40SDEyLjZ6TTAgMTIuNmgxMS40VjI0SDB6bTEyLjYgMEgyNFYyNEgxMi42eiIvPjwvc3ZnPg%3D%3D
