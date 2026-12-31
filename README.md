![LabGate · 从注册入口 labjoin 到个人账号 nova26](docs/images/labgate.svg)

**开发预览版** · [English](README.en.md) · [使用指南](docs/USAGE.md) · [部署与回退](docs/WINDOWS.md) · [安全](SECURITY.md)

# 通过 SSH 自助注册 Windows 本地账号

**实验室共用一台 GPU 工作站，每个人用自己的账号。** LabGate 让课题组新成员直接在 SSH 终端里设置用户名和密码。管理员配置好 Windows OpenSSH 后，无需逐个创建用户、分发初始密码，也不用搭建额外的 Web 服务。

首次连接 `labjoin` 时，终端只显示注册表单。注册成功后，终端给出个人登录命令并自动断开。以后用自己的账号连接同一个 SSH 端口。

*Self-service Windows account provisioning over SSH for research labs and shared GPU workstations.*

<p align="center">
  <a href="docs/images/signup.png"><img src="docs/images/signup.png" width="640" alt="LabGate 本地演示。李小明选择用户名 nova26，两次输入隐藏的密码，终端显示个人 SSH 登录命令。"></a>
</p>
<p align="center">
  本地演示 · 虚构数据 · <a href="docs/images/retry.png">窄屏下的密码重试</a>
</p>

## 在本机试用

在装有 Git 和 **Go 1.26 或更高版本**的 Windows x64 电脑上打开 PowerShell。试用无需管理员权限。

```powershell
git clone https://github.com/Xplore-LAB/LabGate.git
cd LabGate
go run -tags preview .
```

也可以[下载源码 ZIP](https://github.com/Xplore-LAB/LabGate/archive/refs/heads/main.zip)，解压后在含 `go.mod` 的目录执行最后一行。首次运行可能需要下载 Go 依赖。`preview` 构建不包含 Windows 账号管理代码或注册服务，不连接工作站。

**试试输错一次确认密码。** 用虚构信息填表。表单会保留姓名和用户名，只让你重填密码。看到「模拟完成，未创建任何账号」后，按回车退出。

## 在实验室工作站注册

管理员已启用 LabGate 时，直接在 Windows、macOS 或 Linux 的交互终端操作。将 `192.0.2.10` 换成实际地址，首次连接时向管理员核对 SSH 主机指纹。

### 1. 用组内口令进入注册表单

```sh
ssh labjoin@192.0.2.10
```

请保留交互终端，命令中不要加 `-T`。在 SSH 密码提示处输入管理员提供的**组内口令**。进入表单后填写姓名和自选用户名，例如 `nova26`。用户名以字母开头，由 2 至 20 位小写英文字母或数字组成。

**个人密码**至少 6 个字符，需输入两次，输入时不显示字符。Windows 可能有更严格的密码要求。

### 2. 用个人密码登录

看到「注册成功」后，回到本机终端，执行表单最后显示的命令。如果你选择了 `nova26`，以后只需运行这条命令。

```sh
ssh nova26@192.0.2.10
```

这次输入自己刚设置的**个人密码**。如果用户名已被占用、连接中断或出现 `Permission denied (publickey)`，请查阅[使用指南与常见问题](docs/USAGE.md)。

## 管理员部署前必读

> **开发预览版 · `0.1.0-dev`**
>
> 适配已有工作站的版本已验证真实注册和个人 SSH 登录。仓库中的通用部署与回退流程尚未在全新 Windows 主机上完成端到端验收。请先在隔离的虚拟机中演练，保留快照和本地管理员控制台。[查看测试范围](docs/REVIEW.md)

### 适用环境

| 项目 | 要求 |
| --- | --- |
| 工作站 | 未加入域的 Windows x64，系统盘为 C 盘，使用本地账号 |
| 运行环境 | Windows OpenSSH Server 已启动，使用 64 位 Windows PowerShell 5.1 执行预装脚本 |
| 网络 | 工作站的私有 IPv4 地址和一个可信的客户端内网网段（`/16` 至 `/32`） |

### 实验室算力共享时，LabGate 负责什么？

如果课题组把 Windows 工作站用作共享 GPU 服务器，LabGate 可以为每位成员创建普通本地账号。成员用自己的身份登录、运行程序，Windows 根据账号权限控制文件访问。GPU 分配、作业排队和资源隔离需另行配置。

### 编译并预览 OpenSSH 规则

在源码根目录运行以下命令。地址和网段仅供示例。最后一行只打印配置片段，不创建账号、不安装服务，也不重启 SSH。

```powershell
go mod download
go mod verify
go build -trimpath -buildvcs=false -o bin/labgate.exe .
.\deploy\Initialize-LabGate.ps1 -Server 192.168.33.8 -Network 192.168.33.0/24
```

接下来按[部署与回退指南](docs/WINDOWS.md)预装。预装后 `labjoin` 处于禁用状态。手动合并 SSH 规则，确认管理员仍可登录，再在隔离环境中启用注册并逐项验收。

### 为什么入口账号无需管理员权限？

1. **OpenSSH 限定入口。** [入口规则](deploy/gate.rules)通过 `ForceCommand` 让普通账号 `labjoin` 只运行 `labgate.exe signup`，限制自选命令、SFTP 和端口转发。
2. **表单提交注册请求。** 表单通过本机命名管道与服务通信。管道权限限制谁能提交请求，TLS 1.3 用于验证服务身份。请求中只有姓名、用户名和密码。
3. **本机服务创建用户。** `LabGateEnroll` 以 `LocalSystem` 运行，调用 Windows 账号 API。新账号初始为禁用状态，加入本地普通用户组和 `labmembers` 后才启用。

### 开放注册前的检查清单

- **口令与身份。** 组内口令可重复使用，预装时至少 20 个字符。姓名由成员自填，一人可以注册多个账号。仅向可信网段开放，成员离组时轮换口令。
- **其他登录途径。** SSH 限制只在 SSH 会话内生效。单独核查 SMB、共享目录及其他接受 Windows 本地账号的服务。详见[安全边界与隐私说明](SECURITY.md)。
- **集中注册。** 每次注册限时 4 分钟。每个服务实例在任意连续的 60 分钟内最多成功创建 6 个账号，重启服务会清空计数。多人入组时请分批安排。

## 开发与测试

在 Windows x64 上执行。测试使用模拟开户回调，不创建 Windows 用户。完整测试需要当前用户能创建和连接临时本机命名管道。

```powershell
go test -tags preview ./...
go test ./...
go vet ./...
.\deploy\Test-Preview.ps1
```

需要单独分发演示程序时，使用同一个 `preview` 构建标记。

```powershell
go build -trimpath -buildvcs=false -tags preview -o bin/LabGate-Demo.exe .
```

项目采用 [MIT 许可证](LICENSE)。依赖组件及其版权声明见[第三方许可](THIRD_PARTY.md)。
