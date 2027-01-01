# Deploy LabGate on Ubuntu 24.04

[中文](LINUX.md) · [Linux x64 package](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) · [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) · [Registration](../README.en.md#registration) · [Windows](WINDOWS.en.md)

> [!IMPORTANT]
> **Unsigned preview v0.1.0-preview.2.** Start with an isolated VM snapshot, a local administrator console and an existing management session. Account creation was tested in a disposable filesystem. Systemd startup, live SSH sign-in and rollback still need end-to-end validation on a fresh host.

## 1. Verify and extract

Use **Ubuntu Server 24.04 LTS x86-64**, local accounts, default PAM, systemd, a running OpenSSH server on TCP 22 and private IPv4 addresses. No Go, Git, container or additional listener is required.

- Review local privileges, SSH rules, sudoers, old file ownership and services that accept local passwords. Limit enrollment to a trusted lab network. Names are self-reported.
- Use a new installation with local `/home`, standard UID/GID ranges and unused names `labjoin` and `labmembers`. Avoid domain accounts, LDAP, shared homes and pre-existing grants for names that new members might select. Keep existing MFA requirements intact.
- Save both downloads in a new directory writable only by the administrator. Compare the checksum with the release page. Continue in the same Bash session only after seeing `OK` and `LabGate 0.1.0-preview.2`.

```bash
grep '  LabGate-v0\.1\.0-preview\.2-linux-x64\.tar\.gz$' SHA256SUMS.txt | sha256sum -c - &&
tar -xzf LabGate-v0.1.0-preview.2-linux-x64.tar.gz &&
cd LabGate-v0.1.0-preview.2-linux-x64 &&
./bin/labgate version
```

To try just the form, run `./bin/labgate-demo` as an ordinary user with fictional information. The demo creates no accounts. You can stop here.

## 2. Preview and stage

Replace the server IP and the client network. Start with a single test client using a `/32`. Both registration and member SSH access use these restrictions.

```bash
server=192.168.33.8
network=192.168.33.20/32
./bin/labgate plan "$server" "$network"
```

Check the addresses, `ForceCommand labgate signup` and `DisableForwarding yes`. The plan only prints rules. Ensure other users cannot modify the extracted files or parent directories, then run the installer.

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

| Staged object | Purpose |
| --- | --- |
| `labjoin` | Locked, expired account with `/usr/local/libexec/labgate/labgate` as its shell and root-owned `/var/lib/labgate` as its home |
| `labmembers` | Supplementary group for new members. Keep it unprivileged. |
| `/etc/labgate/settings` | Server, client network and numeric gate and group identities. Contains no password. |
| `/etc/labgate/sshd.fragment` | SSH rules for manual review |
| `/etc/systemd/system/labgate.service` | Stopped local broker. It accepts gate requests over `/run/labgate/enroll.sock` when running. |

The installer leaves SSH unchanged and sets no shared password. On failure, stop and review partial objects before any retry. Preserve existing accounts and files.

## 3. Check access and open registration

### Merge and inspect

Record the administrator's effective SSH settings before editing. Back up the active configuration and retain the backup name. These commands assume the default path.

```bash
backup="/etc/ssh/sshd_config.before-labgate.$(date +%Y%m%d%H%M%S)"
sudo cp -p /etc/ssh/sshd_config "$backup" && echo "$backup"
cat /etc/labgate/sshd.fragment
sudoedit /etc/ssh/sshd_config
```

Place the reviewed fragment **at the end** of the main file. Avoid loading its `Match` blocks through a wildcard include at the beginning. Check existing conditional rules, user and group allow/deny lists, authentication policies and environment handling. Never allow clients to override SSH session metadata. Keep the gate on its dedicated shell.

Replace the examples with an allowed pair, a blocked source and a different destination. Also run `check_ssh` for the administrator with the real connection addresses and compare against the previous configuration. Keep the gate expired if any check fails.

```bash
sudo /usr/sbin/sshd -t
check_ssh() {
  sudo /usr/sbin/sshd -T -C "user=$1,host=client,addr=$2,laddr=$3,lport=22" |
    grep -E '^(forcecommand|disableforwarding|permituserrc|permittty|permittunnel|passwordauthentication|authenticationmethods|pubkeyauthentication|kbdinteractiveauthentication|denyusers|denygroups|allowusers|allowgroups|maxsessions) '
}
check_ssh labjoin 192.168.33.20 192.168.33.8
check_ssh labjoin 192.168.33.21 192.168.33.8
check_ssh labjoin 192.168.33.20 192.168.33.9
```

Expect `forcecommand labgate signup`, `authenticationmethods password`, `passwordauthentication yes`, `permittty yes`, `disableforwarding yes`, `permituserrc no`, `permittunnel no`, `maxsessions 1` and no matching denial for the approved connection. Both blocked cases must show `denyusers labjoin`. Preserve the administrator's authentication requirements and access.

### Start and verify

```bash
sudo systemctl start labgate.service &&
sudo systemctl is-active labgate.service &&
sudo test -S /run/labgate/enroll.sock &&
sudo systemctl reload ssh.service
```

**Keep the existing session open and verify administrator access in another terminal.** In the isolated network, choose a separate random enrollment password of at least 20 characters. The administrator is responsible for checking its length. Enter it at the system prompt only.

```bash
sudo passwd labjoin && sudo usermod --expiredate '' labjoin
```

1. Connect with `ssh labjoin@192.168.33.8` and verify the host fingerprint. Use the interactive form to enter a name, a username and the personal password twice. Omit `-T`. Verify that commands, SFTP, forwarding and out-of-scope connections are blocked.
2. Sign in as the new user, for example `ssh nova26@192.168.33.8`. Check `id` for the private primary group and `labmembers` only. Verify home permissions are `0700`. Repeat all three SSH checks for that username. Blocked cases must show `denygroups labmembers`.
3. Share the address and fingerprint after validation. Send the enrollment password separately. For automatic startup, run `sudo systemctl enable labgate.service` and repeat checks after a test reboot.

## Stop and roll back

Keep local administrator access. These commands preserve member accounts and files. Review existing sessions separately because locking the gate does not disconnect them.

```bash
sudo usermod --expiredate 1970-01-02 labjoin
sudo passwd -l labjoin
sudo systemctl disable --now labgate.service
```

- To pause enrollment, retain the gate restrictions and member access rules. Verify registration is closed.
- For rollback, compare the backup with the current SSH configuration. Preserve later edits and establish equivalent member access policies before removing the fragment. Restore with `sudoedit /etc/ssh/sshd_config`, then run `sudo /usr/sbin/sshd -t && sudo systemctl reload ssh.service`. Verify administrator and member access. A disposable test VM can be restored from its snapshot.
- An interrupted enrollment or PAM rejection can leave an expired account and home. Administrators should check `id USERNAME`, `sudo passwd -S USERNAME` and `sudo chage -l USERNAME`. Confirm ownership before enabling or reusing any identity. Preserve member files and review UID/GID references during removal.

References · [Ubuntu OpenSSH](https://documentation.ubuntu.com/server/how-to/security/openssh-server/) · [sshd_config](https://man.openbsd.org/sshd_config) · [chpasswd](https://manpages.ubuntu.com/manpages/noble/man8/chpasswd.8.html)
