![LabGate · Register as labjoin, then sign in as nova26](docs/images/labgate.svg)

**Preview** · [简体中文](README.md) · [Guide](docs/USAGE.md) · [Deploy](docs/WINDOWS.md) · [Security](SECURITY.md)

# Windows account registration over SSH

**Lab members share a GPU workstation and sign in with individual accounts.** LabGate lets researchers and students choose a username and set a password in an SSH terminal. Administrators configure Windows OpenSSH once, without having to create each account or distribute temporary passwords.

**Register through `labjoin` once. Use your own account from then on.** The shared account can only open the registration form over SSH. On success, the form prints the new SSH login command and the session closes. LabGate uses the existing SSH port. Members need only an interactive SSH client.

<p align="center">
  <a href="docs/images/signup.png"><img src="docs/images/signup.png" width="640" alt="The LabGate demo accepts a name and username, hides both password entries and prints ssh nova26@192.0.2.10."></a>
</p>
<p align="center">
  Local demo · <a href="docs/images/retry.png">Password retry in a narrow terminal</a>
</p>

The form and linked guides are in Simplified Chinese. See the English prompt translations below.

## Try the form locally

Open PowerShell as a regular user on Windows x64 with Git and **Go 1.26 or later** installed.

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

Alternatively, [download the source ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip), extract it and run the last command in the folder containing `go.mod`. The first run may download Go dependencies. The `preview` build excludes the Windows account APIs and enrollment service. It never connects to a workstation.

**Try a mismatched password.** Use fictional details and deliberately mistype the confirmation. The form keeps your name and username and asks for both passwords again. When you see `模拟完成，未创建任何账号` (demo complete, no account created), press Enter to exit.

## Register on a configured workstation

Use an interactive terminal on Windows, macOS or Linux. Replace `192.0.2.10` with the address provided by your administrator. Verify the SSH host key fingerprint with them before accepting a new key.

### 1. Enter the shared enrollment password

```sh
ssh labjoin@192.0.2.10
```

Keep the terminal enabled by omitting `-T`. At the SSH password prompt, enter the **shared password** provided by the administrator. Complete the form using your own details.

| Prompt | What to enter |
| --- | --- |
| 真实姓名 | Your name, 2–40 characters. |
| 用户名 | A username such as `nova26`. Use 2–20 lowercase ASCII letters or digits, starting with a letter. |
| 个人密码 | A personal password of at least 6 characters. Windows policy may require more. Input is hidden. |
| 确认密码 | Repeat your personal password. |

### 2. Sign in with your personal password

After `注册成功` (registration successful), the session closes. Run the command shown by the form in your own terminal. For example, if you chose `nova26`, use this command for all future sessions.

```sh
ssh nova26@192.0.2.10
```

Enter the **personal password** you just chose. If the connection dropped after submission, try signing in once before registering again. If the registration step failed with `Permission denied (publickey)`, ask the administrator to check password authentication for `labjoin`.

## Evaluate a deployment

> **Developer preview · `0.1.0-dev`**
>
> A customized build has completed a real registration and personal SSH login on an existing workstation. The generic staging and rollback procedure still needs end-to-end validation on a clean Windows host. Start with an isolated VM snapshot and keep a local administrator console open. [Test coverage (中文)](docs/REVIEW.md)

### Host requirements

| Component | Requirement |
| --- | --- |
| Workstation | Standalone Windows x64 with local accounts, a C: system drive and no domain membership |
| Software | A running Windows OpenSSH Server and 64-bit Windows PowerShell 5.1 for staging |
| Network | A private IPv4 destination and one trusted private client subnet, `/16` through `/32` |

### How does LabGate fit into a shared computing environment?

When a research group uses a Windows workstation as a shared GPU server, LabGate creates a standard local account for each member. Researchers sign in and run programs under their own Windows identities. Windows controls file access. GPU allocation, job scheduling and resource isolation require separate tools or policies.

### Build and preview the OpenSSH rules

Run these commands from the repository root. The example addresses are for the preview. The last command prints a configuration fragment without creating users, installing services or restarting SSH.

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

Read the [deployment and rollback guide (中文)](docs/WINDOWS.md) before staging. Staging leaves `labjoin` disabled. Merge the rules manually, confirm that administrators can still log in, then enable and test registration in isolation.

### How does a standard account register new users?

1. **OpenSSH restricts the entry point.** The [supplied rules](deploy/gate.rules) use `ForceCommand` to run only `labgate.exe signup` for `labjoin`. They block arbitrary commands, SFTP and forwarding.
2. **The form sends a fixed request.** It verifies the service instance using TLS 1.3 over a local Windows named pipe with access controls. The request contains only a name, a username and a password.
3. **A local service creates the account.** `LabGateEnroll` runs as `LocalSystem` and calls the Windows account APIs. It creates a disabled account, adds it to the local Users group and `labmembers`, then enables it.

### Before opening registration

- **Credentials and identity.** Staging requires a reusable enrollment password of at least 20 characters. Members supply their own names and can register more than once. Restrict access to trusted networks and rotate the password when members leave.
- **Other access paths.** SSH restrictions apply only to SSH sessions. Review SMB, shared folders and other services that accept Windows credentials. See [security and privacy (中文)](SECURITY.md).
- **Group onboarding.** Each session lasts up to four minutes. Each service instance allows six successful registrations per rolling hour. Restarting the service resets the counter. Plan larger intakes in batches.

## Development and testing

Run on Windows x64. Tests simulate account creation. The full suite requires permission to create and connect to temporary local named pipes.

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

To build a standalone demo with the same `preview` tag, run the following command.

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

Released under the [MIT License](LICENSE). See [third-party notices](THIRD_PARTY.md) for dependency licenses.
