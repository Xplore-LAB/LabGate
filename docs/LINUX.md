# 在 Ubuntu 24.04 上部署 LabGate

[English](LINUX.en.md) · [Linux x64 部署包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-linux-x64.tar.gz) · [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt) · [成员注册](USAGE.md) · [Windows 指南](WINDOWS.md)

> [!IMPORTANT]
> **v0.1.0-preview.2 是未签名的预发布版。** 首次部署请使用隔离虚拟机，保留快照、本地管理员控制台和现有管理会话。已测试隔离文件系统中的开户流程。尚未在独立主机完成真实 SSH 登录、systemd 启动和回退验收。[验证记录](REVIEW.md)

## 1. 校验并解压

适用于 **Ubuntu Server 24.04 LTS x86-64**，使用本地用户与组、默认 PAM、systemd 和已运行的 OpenSSH Server，TCP 端口为 22。工作站与客户端使用内网 IPv4。部署无需 Go、Git、容器或额外监听端口。

- 先审查主机的账号与组、SSH 规则、PAM、sudoers、文件归属和其他接受本机密码的服务。仅用于受信实验室内网。登记姓名无法证明身份。
- 需要独占账号及组名 `labjoin`、组名 `labmembers`、本机目录 `/home` 和常规 UID/GID 范围。仅支持全新安装。跳过域账号、LDAP、共享家目录、重名遗留权限、已有同名服务或自定义身份策略的主机。请勿为使用预览版取消已有 MFA。
- 下载上方两个文件，放在仅管理员可写的新目录。在同一 Bash 窗口执行。先对照发布页上的散列值，只有显示 `OK` 且版本为 `LabGate 0.1.0-preview.2` 时再继续。

```bash
grep '  LabGate-v0\.1\.0-preview\.2-linux-x64\.tar\.gz$' SHA256SUMS.txt | sha256sum -c - &&
tar -xzf LabGate-v0.1.0-preview.2-linux-x64.tar.gz &&
cd LabGate-v0.1.0-preview.2-linux-x64 &&
./bin/labgate version
```

只看界面可直接运行 `./bin/labgate-demo`，使用虚构资料。无需 sudo，也不会创建账号。到这里就可以停止。

## 2. 预览并预装

将示例地址换成工作站 IP 和允许注册的测试客户端 IP。首次只授权一台测试机，用 `/32` 表示。此处的地址限制同时适用于注册入口和个人 SSH 账号。

```bash
server=192.168.33.8
network=192.168.33.20/32
./bin/labgate plan "$server" "$network"
```

核对输出的网段、目标地址、`ForceCommand labgate signup` 和 `DisableForwarding yes`。预览只打印规则。确认解压目录、上级目录和文件均无法被其他用户修改，再预装。

```bash
sudo bash deploy/linux/stage.sh "$server" "$network"
```

| 预装结果 | 作用 |
| --- | --- |
| `labjoin` | 密码锁定、账号过期。登录 shell 固定为 `/usr/local/libexec/labgate/labgate`，主目录 `/var/lib/labgate` 由 root 持有 |
| `labmembers` | 新个人账号的附加组，不能授予管理权限 |
| `/etc/labgate/settings` | 记录目标 IP、来源网段、入口 UID 和两个组的 GID，不含密码 |
| `/etc/labgate/sshd.fragment` | 待审核的 OpenSSH 配置片段 |
| `/etc/systemd/system/labgate.service` | 本机开户服务，预装后未启动。运行时通过 `/run/labgate/enroll.sock` 接收入口请求 |

预装不会设置组内口令、重启 SSH 或覆盖现有配置。遇错立即停止，核对已建立的对象。不要直接重跑或删除重名对象。

## 3. 核对 SSH 权限，再开放注册

### 合并并检查

先记录原有管理员的生效规则，备份正在使用的配置。以下命令适用于默认路径。保留备份名称。

```bash
backup="/etc/ssh/sshd_config.before-labgate.$(date +%Y%m%d%H%M%S)"
sudo cp -p /etc/ssh/sshd_config "$backup" && echo "$backup"
cat /etc/labgate/sshd.fragment
sudoedit /etc/ssh/sshd_config
```

将审核后的片段放在主配置**末尾**，保留原规则。含 `Match` 的片段不要放进文件开头加载的通配目录。已有 `Match`、`AllowUsers`、`AllowGroups`、`DenyUsers`、`DenyGroups` 和认证策略都可能改变结果。确认环境变量白名单无法覆盖 SSH 会话信息，入口未配置其他认证方式或通用 shell。

把下方三组地址分别替换为允许的组合、未授权来源、不同目标。使用管理员的真实登录名和连接地址额外运行一次 `check_ssh`，与变更前的结果比较。任一检查失败时保持入口禁用。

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

允许的入口应显示 `forcecommand labgate signup`、`authenticationmethods password`、`passwordauthentication yes`、`permittty yes`、`disableforwarding yes`、`permituserrc no`、`permittunnel no`、`maxsessions 1`，且没有拒绝入口的规则。两组越界连接都必须命中 `denyusers labjoin`。管理员权限和认证方式应保持原样。

### 启动并验收

```bash
sudo systemctl start labgate.service &&
sudo systemctl is-active labgate.service &&
sudo test -S /run/labgate/enroll.sock &&
sudo systemctl reload ssh.service
```

**保留当前管理会话，另开终端确认管理员仍然能登录。** 在隔离网络内运行下列命令。通过系统提示设置独立随机组内口令，至少 20 个字符。由管理员核对长度，密码不要写在命令行、文档或配置里。

```bash
sudo passwd labjoin && sudo usermod --expiredate '' labjoin
```

1. 在允许的客户端执行 `ssh labjoin@192.168.33.8`。核对指纹后进入表单，输入姓名、用户名和两次个人密码。不要加 `-T`。核对命令执行、SFTP、端口转发与越界连接均被拒绝。
2. 以新用户名运行 `ssh nova26@192.168.33.8`，用 `id` 确认只有个人主组与 `labmembers`，主目录权限为 `0700`。对新用户名重复上方三组检查，越界连接应命中 `denygroups labmembers`。
3. 全部通过后才向成员分发地址和指纹，单独传递组内口令。如需开机启动可运行 `sudo systemctl enable labgate.service` 并在测试机重启复查。

## 停用与回退

先关闭入口，保持管理员控制台可用。下列操作不会删除任何成员或其文件。密码锁定不会终止已经建立的连接，需单独核对活动会话。

```bash
sudo usermod --expiredate 1970-01-02 labjoin
sudo passwd -l labjoin
sudo systemctl disable --now labgate.service
```

- 只停用注册时，保留入口的限制规则与个人账号的网段限制。先检查所有服务都已停止接受注册。
- 若需完整回退，比较备份和当前配置，保留后续修改。移除规则前先为个人账号建立等效访问策略，避免扩大权限或影响登录。用 `sudoedit /etc/ssh/sshd_config` 恢复后运行 `sudo /usr/sbin/sshd -t && sudo systemctl reload ssh.service`。重新验证管理员与成员登录。全新测试机也可恢复快照。
- 开户中断或 PAM 拒绝时可能留下过期账号和目录。只由管理员核对 `id 用户名`、`sudo passwd -S 用户名` 和 `sudo chage -l 用户名`。确认归属前不要启用、删除或复用。卸载时同样保留个人文件并检查 UID、GID 的引用。

参考 [Ubuntu OpenSSH](https://documentation.ubuntu.com/server/how-to/security/openssh-server/) · [sshd_config](https://man.openbsd.org/sshd_config) · [chpasswd](https://manpages.ubuntu.com/manpages/noble/man8/chpasswd.8.html)
