# Windows x64 部署与回退

[English](WINDOWS.en.md) · [下载部署包](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) · [发布说明](https://github.com/Xplore-LAB/LabGate/releases/tag/v0.1.0-preview.2)

LabGate 处于开发预览阶段。部署包已包含可执行程序，部署无需 Go 或 Git。以下部署步骤尚未在全新测试机上完成全流程验收。请先用虚拟机快照测试，保留本地管理员控制台和原 SSH 配置。不要直接覆盖现有工作站。

## 一、部署前提

目标环境为独立的 Windows x64 工作站、系统盘 C、64 位 Windows PowerShell 5.1、本地账号和已运行的 Windows OpenSSH。示例使用一个私有 IPv4 目的地址和一个可信来源网段。只允许对登记专用账号应用强制命令。请核对本机服务二进制、启动参数、实际读取的配置文件与上级安全策略。

| 标识 | 功能 |
| --- | --- |
| `labjoin` | 新建的 SSH 注册专用普通账号，仅用于填写表单 |
| `labregistrars` | 仅含上述账号，拒绝本地交互、远程桌面、批处理及服务登录 |
| `labmembers` | 新增普通成员，配合 SSH 个人登录规则 |
| `LabGateEnroll` | 使用 LocalSystem 的开户服务，通过限制访问的本机命名管道接收请求 |

SSH 注册账号无法区分不同持有者。请单独传递组内口令，离组时更换，平时可禁用。**如果工作站有 SMB 等其他接受本机密码的网络服务，须另外限制这些服务和文件资源的权限。** SSH 的限制只在 SSH 会话内生效。

独立模板默认关闭两个组的 SSH 转发。只为需要的个人账号单独审核调整，入口限制保持不变。

## 二、校验下载并预装

### 1. 核对文件并解压

下载 [LabGate-v0.1.0-preview.2-windows-x64.zip](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/LabGate-v0.1.0-preview.2-windows-x64.zip) 和 [SHA256SUMS.txt](https://github.com/Xplore-LAB/LabGate/releases/download/v0.1.0-preview.2/SHA256SUMS.txt)。在下载目录打开 PowerShell，执行下方命令并与发布页及校验文件中的完整散列值比对。不一致时停止使用。

```powershell
(Get-FileHash -Algorithm SHA256 -LiteralPath '.\LabGate-v0.1.0-preview.2-windows-x64.zip').Hash
```

本预发布包未做 Authenticode 签名。请核对来源、检查脚本并遵守组织策略。若 Windows 标记了互联网来源，仅在确认可信且组织允许时，在 ZIP 的属性中选择“解除锁定”，再完整解压到仅由管理员控制的新目录。不要从压缩包内直接运行文件。

在包含 `bin`、`deploy` 和 `docs` 的目录，打开管理员 **64 位 Windows PowerShell 5.1**。若提示禁止脚本，使用 `Get-ExecutionPolicy -List` 查看策略。若只是本地默认限制且组织允许，可仅为当前窗口执行 `Set-ExecutionPolicy -Scope Process -ExecutionPolicy RemoteSigned`。若组织要求签名或组策略限制运行，请停止并联系管理员。[执行策略说明](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-5.1)

```powershell
.\bin\labgate.exe version
.\deploy\Test-Preview.ps1
```

确认版本为 `LabGate 0.1.0-preview.2`，配置测试输出 `Preview policy checks passed.`。要单独体验表单，可双击 `bin\LabGate-Demo.exe`，仅填写虚构内容。

### 2. 预览并预装

工作站地址使用实际私有 IPv4。来源网段允许 `/16` 至 `/32`，首次用一台测试客户端的 IP 加 `/32`。以下两个地址仅为示例，核对后替换。预览只打印配置片段。

```powershell
$server = '192.168.33.8'
$network = '192.168.33.20/32'
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network
```

确认 `labjoin`、组名、系统目录和服务名均未被占用。请在同一个管理员窗口运行下方命令，按提示输入至少 20 个字符的独立组内口令。

```powershell
.\deploy\Initialize-LabGate.ps1 -Server $server -Network $network -Stage
```

脚本创建禁用账号、专用组、拒绝桌面登录的规则、受限目录和手动启动的服务。它不会自动改写 SSH 配置、开放防火墙、启用注册或重启服务。预装出错可能留下部分禁用资源，先查验再处理，切勿覆盖已有同名对象。

## 三、合并规则、验证与启用

1. 在管理员控制台保留现有 `sshd_config` 的受保护备份。手动合并 `C:\ProgramData\LabGate\labgate.conf`。放在全局指令之后、与之冲突的 Match 块之前。若已有 AllowUsers 或 AllowGroups，保留管理员原有规则并单独核对新增身份。不要直接删除原有允许名单。
2. 先将来源限制为测试客户端的单一地址，例如用 /32 生成片段。关闭外部网络暴露，核实所有已经生效的认证、转发及组规则。使用实际安装的 sshd 路径和配置文件执行以下只读检查。将 `addr` 换成测试客户端 IP、`laddr` 换成工作站 IP，端口使用实际值。参见 [Windows OpenSSH 配置说明](https://learn.microsoft.com/en-us/windows-server/administration/openssh/openssh-server-configuration)。某些版本无法在账号禁用时正确解析用户组，启用后仍须复查。

```powershell
$config = 'C:\ProgramData\ssh\sshd_config'
sshd.exe -t -f $config
if ($LASTEXITCODE -ne 0) { throw 'Fix SSH configuration first.' }
sshd.exe -T -f $config -C 'user=labjoin,host=lab,addr=192.168.33.20,laddr=192.168.33.8,lport=22'
if ($LASTEXITCODE -ne 0) { throw 'Check effective SSH rules.' }
Get-LocalGroupMember labregistrars
Get-LocalGroupMember -SID S-1-5-32-544
```

3. 确认输出中包含 `ForceCommand C:\ProgramData\LabGate\labgate.exe signup`、`PermitTTY yes`、`DisableForwarding yes`、`PermitUserRC no` 和密码认证。确认规则对两个组都限制了目标地址和客户端网段，管理员规则保持原样。权限不符合预期时保持禁用。
4. 仅在隔离测试机上启动服务，按下方顺序验证。若重启 SSH 会影响他人，先安排维护时间。接入前还需审核服务程序、文件父目录和服务管理权限，普通用户不得替换程序、配置、证书或服务路径。

```powershell
Start-Service LabGateEnroll -ErrorAction Stop
if ((Get-Service LabGateEnroll).Status -ne 'Running') { throw 'Check LabGateEnroll.' }
Restart-Service sshd -ErrorAction Stop
Get-Service LabGateEnroll,sshd
```

两项服务均为 `Running` 且已从另一连接确认管理员仍可登录后，仅在隔离测试环境，以管理员身份执行以下命令。任何检查失败均保持入口禁用。

```powershell
Enable-LocalUser labjoin -ErrorAction Stop
```

再检查有效规则，实测正常注册、密码不一致、取消、重名、重复连接、非交互连接和新用户首次登录。独立核对注册账号无法获得 Shell、执行自选命令、传文件、转发端口或登录桌面。核对新账号仅属于本机普通用户组及指定学生组。检查普通成员能登录自己的账号并访问个人目录。不要仅凭退出码判断强制命令是否生效。

5. 审查通过才考虑扩大到小范围受信来源。重启后若需自动恢复服务，应由管理员另行设置服务启动类型。注册连接每次限 4 分钟。个人密码至少 6 个字符，输入两次确认。创建账号时仍须通过 Windows 本机密码策略检查。

## 四、暂停与回退

先执行 `Disable-LocalUser labjoin`，确认没有待处理的创建操作，再执行 `Stop-Service LabGateEnroll`。管理员保留本地控制台，恢复原 SSH 配置、检查语法并重启服务。禁用注册不会删除已创建的用户。恢复旧策略前先评估这些账号的访问范围，必要时逐个禁用。

如需卸载，先核对安装记录、SID、服务路径及组成员。在新开的管理员 PowerShell 内加载 `. .\deploy\Deny-Desktop.ps1`，核对后可用 `Set-LabLogonDeny (Get-LocalGroup labregistrars).SID $false` 撤销本工具对专用组设置的四项拒绝登录权限。随后按组织策略移除本次创建的服务、禁用的入口、空组和受保护目录。保留已注册成员和个人文件，切勿按名称批量删除。
