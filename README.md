# smtpRouterToMysubmail

`smtpRouterToMysubmail` 是一个本地 SMTP 转发程序。程序监听本地明文 SMTP 端口，接收传统 SMTP 客户端提交的邮件，再将邮件内容解析后通过 MySubMail 的 HTTP 接口发出。

当前实现属于 **Vibe Coding 产物**，适合作为本地转发器、业务系统适配层或内网邮件出口组件。

## 项目目标

项目解决的是协议适配问题。

很多系统只能以 SMTP 协议投递邮件，而目标发送平台提供的是 HTTP API。该程序在两者之间提供一层稳定转换：

1. 接收本地 SMTP 会话
2. 保存 SMTP 信封信息
3. 解析 RFC 822 邮件正文与 MIME 附件
4. 调用 MySubMail `mail/send.json` 接口完成发送

当前实现默认以普通明文 SMTP 工作，会话模型按传统 25 端口协议处理。通过 `enable_starttls` 与 `enable_tls` 两个配置项可以决定是否额外兼容 `STARTTLS`，以及是否启用隐式 TLS 监听。

## SMTP 认证行为

程序会公布并接受 `AUTH LOGIN` 与 `AUTH PLAIN` 两种认证机制。

这里的认证是兼容型接入策略，目的是让依赖 SMTP 用户名与密码的旧客户端可以顺利建立会话。当前实现对用户名和密码一律接受，不做校验、不写入配置、不参与后续转发逻辑。

这意味着：

1. 任意 SMTP 账号与密码组合都可以完成登录
2. 认证结果只用于兼容客户端行为
3. 当前模式适合本地回环地址、内网环境或受控部署环境

当 `enable_starttls: true` 时，客户端也可以先升级到 `STARTTLS`，再继续执行 `AUTH` 与投递流程。  
当 `enable_tls: true` 时，连接建立后立即进入 TLS，会表现为隐式 TLS 监听。

## 项目构成

### 目录结构

```text
.
├── config.yml
├── config.local.yml
├── dist/
├── internal/
│   ├── app/
│   ├── config/
│   ├── message/
│   ├── mysubmail/
│   └── smtpserver/
├── scripts/
│   ├── build.bat
│   └── cross-build.bat
├── tests/
├── LICENSE
└── README.md
```

### 模块职责

`[internal/app/app.go](D:/dev/goland/smtpRouterToMysubmail/internal/app/app.go)`  
负责程序装配，创建 SMTP 服务实例并绑定监听参数。

`[internal/config/config.go](D:/dev/goland/smtpRouterToMysubmail/internal/config/config.go)`  
负责读取 `config.yml`，并在存在 `config.local.yml` 时进行同目录覆盖合并，再完成配置校验。

`[internal/smtpserver/server.go](D:/dev/goland/smtpRouterToMysubmail/internal/smtpserver/server.go)`  
负责 SMTP 会话状态管理，采集 `MAIL FROM`、`RCPT TO` 与 `DATA` 原文。

`[internal/message/message.go](D:/dev/goland/smtpRouterToMysubmail/internal/message/message.go)`  
负责解析 RFC 822 邮件内容，提取主题、纯文本正文、HTML 正文、Reply-To 与附件。

`[internal/mysubmail/client.go](D:/dev/goland/smtpRouterToMysubmail/internal/mysubmail/client.go)`  
负责按 MySubMail 接口要求构造 `multipart/form-data` 请求并发送。

`[tests](D:/dev/goland/smtpRouterToMysubmail/tests)`  
集中保存单元测试与 mock 集成测试。

`[scripts/build.bat](D:/dev/goland/smtpRouterToMysubmail/scripts/build.bat)`  
用于当前 Windows 环境构建。

`[scripts/cross-build.bat](D:/dev/goland/smtpRouterToMysubmail/scripts/cross-build.bat)`  
用于在 Windows 环境下生成 `windows/amd64` 与 `linux/amd64` 两个平台产物。

## 工作原理

程序运行后在本地监听配置文件中的地址，当前默认值为 `127.0.0.1:6666`。SMTP 客户端建立连接后，服务端按 SMTP 会话顺序接收命令：

1. `HELO` 或 `EHLO`
2. `MAIL FROM`
3. 一个或多个 `RCPT TO`
4. `DATA`
5. `QUIT`

在 `DATA` 阶段接收到的整封邮件会被保存为 RFC 822 原文，并交给 MIME 解析器处理。解析后得到的主题、正文和附件会与 SMTP 信封中的收件人一起拼装为 MySubMail 请求字段。其中 `RCPT TO` 会按原样作为 MySubMail 的 `to` 字段，不进行地址重写。

### 数据流

```mermaid
flowchart TD
    A["SMTP 客户端"] --> B["本地监听 127.0.0.1:6666"]
    B --> C["SMTP 会话处理"]
    C --> C1["可选 AUTH LOGIN / AUTH PLAIN"]
    C1 --> D["采集 MAIL FROM / RCPT TO / DATA"]
    D --> E["RFC 822 与 MIME 解析"]
    E --> F["提取 Subject / Text / HTML / Attachments"]
    F --> G["构造 MySubMail multipart/form-data 请求"]
    G --> H["调用 /mail/send.json"]
    H --> I["解析接口响应"]
    I --> J["返回 SMTP 投递结果"]
```

### 组件关系

```mermaid
flowchart LR
    A["main.go"] --> B["internal/app"]
    B --> C["internal/config"]
    B --> D["internal/smtpserver"]
    D --> E["internal/message"]
    D --> F["internal/mysubmail"]
    G["tests"] --> C
    G --> D
    G --> E
    G --> F
```

## 配置说明

主配置文件是 `[config.yml](D:/dev/goland/smtpRouterToMysubmail/config.yml)`。

本地覆盖文件是 `config.local.yml`。如果该文件存在，程序会先读取 `config.yml`，再读取 `config.local.yml` 并覆盖同名字段。这个文件已经加入 Git 忽略，适合保存本地凭据。

`enable_starttls` 用于决定是否向客户端宣布 `STARTTLS`。  
`enable_tls` 用于决定是否在连接建立后立即进入 TLS。

只要 `enable_starttls` 或 `enable_tls` 任一开启，程序都会在启动阶段准备一套本地 CA 与服务器证书，并据此构造 SMTP 服务器的 TLS 配置。

证书文件会保存到运行目录下的 `./cert`：

`./cert/ca.crt`  
`./cert/ca.key`  
`./cert/server.crt`  
`./cert/server.key`

其中 `server.crt` 由本地 CA 证书 `ca.crt` 签发。

如果这些文件已经存在，程序会优先直接读取，不再重复生成。这样下一次启动时，证书内容可以保持稳定。

组合关系如下：

`enable_tls: false` 且 `enable_starttls: false`  
纯明文 SMTP

`enable_tls: false` 且 `enable_starttls: true`  
明文连接后允许 `STARTTLS` 升级

`enable_tls: true`  
隐式 TLS 监听。此时连接已经位于 TLS 内部，客户端侧通常不会再看到 `STARTTLS` 扩展

配置示例：

```yaml
server:
  listen: "127.0.0.1:6666"
  hostname: "localhost"
  enable_tls: false
  enable_starttls: false
  read_timeout: 30s
  write_timeout: 30s
  max_message_bytes: 10485760
  max_recipients: 100

mysubmail:
  api_base: "https://api-v4.mysubmail.com"
  appid: "replace-with-appid"
  appkey: "replace-with-appkey"
  use_md5_signature: false
  from: "sender@example.com"
  from_name: "SMTP Router"

logging:
  level: "info"
```

## 构建与运行

### 运行测试

```powershell
$env:GOROOT='C:\Users\Zerek\.version-fox\cache\golang\v-1.25.4\golang-1.25.4'
& "$env:USERPROFILE\.version-fox\shims\go.exe" test ./...
```

### 本机构建

```bat
scripts\build.bat
```

生成产物：

`dist\smtp-router.exe`

### 交叉编译

```bat
scripts\cross-build.bat
```

生成产物：

`dist\smtp-router-windows-amd64.exe`  
`dist\smtp-router-linux-amd64`

### 启动程序

```powershell
.\dist\smtp-router.exe -config .\config.yml
```

## 测试策略

测试集中放在 `[tests](D:/dev/goland/smtpRouterToMysubmail/tests)` 目录，覆盖以下内容：

1. 配置加载与 `config.local.yml` 覆盖逻辑
2. MIME 解析与附件提取
3. MySubMail HTTP 请求字段组装
4. SMTP 会话到发送请求的转换
5. mock MySubMail 接口的端到端集成测试

## 许可证

项目采用 **Apache License 2.0**。许可证全文位于 `[LICENSE](D:/dev/goland/smtpRouterToMysubmail/LICENSE)`。
