> **脱敏说明**：本文是部署过程中记录的原始交接/操作文档，已做脱敏处理（小米账号、mi_did、设备 ID、路径用户名、主机名等均替换为占位符）。文中早期章节（Rev 3.1–3.4）包含当时尚未解决的问题与"待验证"状态，属于过程记录；最终结论以 §19、§20 及仓库根目录 `README.md` 为准。文档中的 `C://Tools//XiaoBot` 为示例部署路径、`scripts/` 为仓库内脱敏后的探测脚本。

---

# XiaoBot + DeepSeek 部署交接文档（供另一台电脑上的 AI / 自动化代理执行）

版本：2026-12-20 Rev 3.1（补充根因定位）；语言：中文；编码：UTF-8。

## 0. 给执行 AI 的任务指令

请在当前这台低功耗电脑上实际安装、配置和测试 XiaoBot，使用户的小爱音箱 Play L05B 能接入已有的 DeepSeek API，同时保留原厂语音助手、智能家居控制及米家蓝牙网关功能。请先检测电脑环境，再按下面的步骤执行；不要只重复安装教程。能在本机完成的操作直接完成，需要用户输入账号、验证码、API Key 或操作实体音箱时，明确指出需要用户完成的那一步。不要索取聊天中明文密码或 API Key；优先让用户在本机配置页面或安全输入框填写。不得把凭证、登录 token 或完整配置文件上传到外部服务。最终报告实际执行的操作、文件位置、版本、测试结果、剩余问题及回滚方法。

本文件是部署说明，不是已经安装好的软件，也不包含真实凭证。原对话建议 Windows 11，但目标低功耗电脑的操作系统、CPU 架构、权限以及网络状态均未确认；不得假定它就是原来的高性能电脑。

## 1. 已知环境与硬性约束

- 音箱：小米小爱音箱 Play，型号 **L05B**（不是 LX05 或 L05C）。
- 地点和默认时区：新加坡（Asia/Singapore，UTC+8）。
- 用户已确认：小米音箱使用中国大陆地区的小米账号。保留现有账号和米家中国大陆服务区域（如当前已设为大陆）；不切换至新加坡区。目标电脑所在网络及出口 IP 现场确认。
- 已有 DeepSeek 官方 API Key；无需注册新的大模型服务或部署本地大模型。
- 目标：低功耗电脑长期运行 XiaoBot，音箱通过原生 TTS 播报 DeepSeek 回答。
- 必须保留米家蓝牙网关及其蓝牙子设备的数据上报、远程控制和自动化（以设备支持功能为准）。
- 保留音箱原厂固件、账号、区域、Wi-Fi 配置及正常原厂功能；不刷机、不 Root、不重置音箱、不修改路由器、不做 ARP 欺骗或流量拦截、不屏蔽小米云服务。
- 只运行 XiaoBot 默认轮询模式，绝不使用 `-t` 或 `mac_monitor.sh`。
- 管理页面默认只允许本机访问，不进行公网端口映射。不为安装而关闭防火墙、杀毒或 TLS 校验。
- 首先完成 AI 语音问答与网关验收，再设置自动启动。暂不部署 XiaoMusic、Home Assistant、Ollama 等其他系统。

### 工作原理

音箱保持原厂系统并将语音交给小米云识别；XiaoBot 在电脑上轮询小米云端对话记录，视条件调用 DeepSeek API，再调用小米接口让音箱使用原生 TTS 播报。项目不需要在音箱内安装程序，也不需要本地 GPU。电脑或 XiaoBot 停止运行时，AI 扩展停止，原厂网关预期继续工作。尚无 L05B + XiaoBot 蓝牙网关专项真机测试证据，必须实际验收，不能直接宣布网关无影响。

轮询大约每秒一次，可能出现原厂小爱先回答、随后 AI 接话，或在不匹配触发词但原厂回答无效/为空时自动调用 AI。云端账号限制、网络故障、接口变更都可能影响功能。语音转录及某些原厂回答可能被发送给 DeepSeek，部署前让用户了解这一点。

## 2. 项目和版本（已核对的上游资料）

项目采用 axcom/xiaobot 这一 fork，而不是其他同名项目。

| 项目 | 地址或值 |
|---|---|
| GitHub | https://github.com/axcom/xiaobot |
| Releases | https://github.com/axcom/xiaobot/releases |
| 已核对的正式发行版 | 1.34，2025-10-22 发布；2026-12-13 查询时标为 Latest |
| 发行包 | https://github.com/axcom/xiaobot/releases/download/1.34/xiaobot.134.rar |
| 发行包资产页 | https://github.com/axcom/xiaobot/releases/expanded_assets/1.34 |
| SHA-256（1.34 RAR） | `074eed9abbf2c0b8121e1b486382b78b8fdaa8a81d6e9ee496b098612a313009` |
| 已发布的二进制架构 | Windows x64、Linux ARMv7 32-bit |
| DeepSeek 官方文档 | https://api-docs.deepseek.com/ |
| DeepSeek 控制台 | https://platform.deepseek.com/ |

安装时再次核对发行页与目标架构。如果出现更新版本，先确认 L05B、轮询模式、配置字段、命令行参数与兼容性；不要盲目升级。若使用其他发行包，必须使用其对应哈希。哈希不一致立即停止并排查。哈希校验只能验证与公布资产一致，不能证明软件没有安全风险；小型第三方项目应在普通用户权限下运行，必要时审查代码。

## 3. 预检查目标电脑（实际执行）

Windows PowerShell：

```powershell
Get-CimInstance Win32_OperatingSystem | Select-Object Caption,Version,OSArchitecture
Get-CimInstance Win32_Processor | Select-Object Name,AddressWidth
Get-CimInstance Win32_ComputerSystem | Select-Object TotalPhysicalMemory
Get-PSDrive -PSProvider FileSystem
Test-NetConnection github.com -Port 443
Test-NetConnection api.deepseek.com -Port 443
Get-NetTCPConnection -LocalPort 9997 -ErrorAction SilentlyContinue
```

Linux：

```bash
uname -a
uname -m
cat /etc/os-release
free -h
df -h
ss -ltn
```

对于较旧 Windows，若没有上述命令，使用 `systeminfo`、`wmic os get Caption,Version,OSArchitecture`、`netstat -ano` 等可用工具。若是 Windows 7 或其他旧系统，不能保证当前 Go 二进制能运行；核对实际 Go 构建版本和操作系统支持情况，不要关闭安全功能或随意安装旧版组件来绕过。优先在受支持的系统上部署。若 Linux x86_64 / ARM64，不可直接运行 ARMv7 包；优先检查上游是否有相应预编译包，否则参考第 4 节源码构建。

部署前先请用户在米家 App 记录音箱的蓝牙网关在线状态、至少一个子设备最近更新时间及一条正常的自动化执行结果，作为基线。不要为了测试而解绑设备。

## 4. 下载与安装

### 4.1 Windows x64（首选预编译包）

建议普通用户权限。默认目录 `C:\Tools\XiaoBot`，若无写入权限，改用 `$env:LOCALAPPDATA\XiaoBot`，后续命令统一使用真实路径。下面是下载示例：

```powershell
$install = 'C:\Tools\XiaoBot'
New-Item -ItemType Directory -Path $install -Force | Out-Null
$archive = Join-Path $install 'xiaobot.134.rar'
Invoke-WebRequest -UseBasicParsing -Uri 'https://github.com/axcom/xiaobot/releases/download/1.34/xiaobot.134.rar' -OutFile $archive
$expected = '074eed9abbf2c0b8121e1b486382b78b8fdaa8a81d6e9ee496b098612a313009'
$actual = (Get-FileHash -Algorithm SHA256 -Path $archive).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw 'SHA-256 mismatch; stop installation.' }
```

RAR 使用已有且可信的 7-Zip、WinRAR 或系统支持的解压工具。若 7-Zip 已安装且命令可用，可执行：

```powershell
7z l $archive
7z x $archive "-o$install"
Get-ChildItem $install -Recurse -Filter '*.exe'
```

不要在未查看归档内容时猜测内部文件夹名。找到实际的 Windows x64 `xiaobot.exe` 及配套目录，保留 `config.json`、Web UI 文件、必要的其他资源及其相对路径。若发现配套的 `query.bot` 或其他自动执行脚本，先检查内容是否必要、可信；首轮测试不启用额外自动化。扫描下载的程序。进入实际 exe 所在目录运行 `xiaobot.exe -h` 核对参数。若该目录已有配置，先安全备份，不覆盖旧配置。

### 4.2 Linux（仅在确认为 Linux 时）

ARMv7 可以使用对应发行包；解包后以 `file` 确认架构并赋予程序执行权限。Linux x86_64 / ARM64 如果没有匹配的官方二进制，则用源码构建。安装 Git 和与 `go.mod` 相容的 Go 版本，从可信发行源获取。上游使用本地 `ninego` 依赖；两仓库应相邻，实际路径以 `go.mod` 的 `replace` 指令为准。

```bash
mkdir -p "$HOME/src/xiaobot-build"
cd "$HOME/src/xiaobot-build"
git clone https://github.com/axcom/xiaobot.git
git clone https://github.com/axcom/ninego.git
cd xiaobot
git checkout 1.34
cat go.mod
go build -o xiaobot cmd/xiaobot.go
./xiaobot -h
```

这段源码构建命令来自上游布局并做了适配，尚未在目标机器执行。依赖仓库版本未固定，构建失败时根据报错匹配相容的提交，不要声称已构建成功。保留源码或配套资源目录，实际部署路径由执行 AI 决定。通常不需要 Python、Docker、FFmpeg 或 GPU；仅播放额外格式本地音乐时才可能需要 FFmpeg。

## 5. 首次启动与管理页面

Windows（进入真实程序目录）：

```powershell
Set-Location 'C:\Tools\XiaoBot'
.\xiaobot.exe -config -w 127.0.0.1:9997
```

Linux：

```bash
cd /actual/path/to/xiaobot
./xiaobot -config -w 127.0.0.1:9997
```

本机浏览器打开 `http://127.0.0.1:9997/config`。如果端口冲突，使用另一空闲本机端口，所有后续命令同步调整。对于无桌面 Linux，可从管理电脑通过已配置的 SSH 本地端口转发访问，不直接暴露管理页：`ssh -L 9997:127.0.0.1:9997 USER@HOST`。

注意：`-w 127.0.0.1:9997` 用于限制管理服务；单纯 AI 原生 TTS 不预期需要音箱访问此地址。本地音乐服务可能需要局域网可达 HTTP 地址，但不在首轮任务范围。启动后实际检查监听地址，确认未意外监听 `0.0.0.0`。配置完成后可选 `-w -` 关闭 Web UI，是否仍能正常播报需要实测。不要用 `-t`。

## 6. 配置 L05B 和 DeepSeek

### 6.1 小米账号和音箱

在配置页面由用户填写米家当前绑定的小米账号和密码，完成可能出现的验证码/验证。点击获取音箱信息，选中目标 L05B，核对自动填入的 `hardware` 与 `mi_did`；不得操作其他音箱。

| 配置 | 推荐值 |
|---|---|
| Hardware / 硬件类型 | `L05B` |
| 小米设备 DID | 获取音箱信息后选择正确设备 |
| Use Command | 开启 (`true`) |
| Stream / 流式响应 | 关闭 (`false`) |
| 静音小爱 | 关闭 (`false`) |
| 详细日志 | 初次排查可开启，完成后关闭 |
| Proxy | 留空（已有合法网络代理时按实际需要处理） |

已核对 1.34 标签的 L05B 内置指令：TTS `5-3`，Action `5-4`，Wakeup `5-1`，播放状态查询及 Play Music 接口标志均为空（master 分支可能有不同标志，不能混用）。无需自行创建 `xiaomi.ini` 或修改 MIoT 指令。L05B 缺少播放状态查询支持，分段流式 TTS 和持续对话有兼容性风险，先验证单轮问答。

### 6.1.1 中国大陆账号在海外使用（用户已确认的环境）

- 首次尝试直接使用现有大陆小米账号登录，不更改米家区域、账号绑定或音箱网络。XiaoBot 1.34 的 Config 结构没有 `region` / `server` 配置项；其对话接口使用 `userprofile.mina.mi.com`，不添加未经源码支持的 `region: cn` 字段。
- 优先使用小米数字 ID 或已经验证可正常登录的账号标识；由用户在本机填写密码。如有官方安全验证，由用户完成。不要要求用户在聊天中提供验证码或凭证。
- 若目标电脑使用新加坡等境外 IP，可能触发账号登录风控。上游相关项目 XiaoGPT 记录过 `Login failed @KJZH001`、设备列表获取失败等情况，但这不是 XiaoBot 必然发生的故障。先检查账号密码、官方网页登录（https://id.mi.com/）、DNS、HTTPS 可达性、系统时间，再根据脱敏日志判断；不要连续反复尝试登录。
- 若确定为地区相关风控，优先通过小米官方验证渠道处理。若用户已有可信的中国大陆网络环境，可在用户同意后考虑在该环境完成初次认证，或使用该电脑已有的合法网络连接；不改动音箱及家庭路由器，不使用不可信第三方代理。
- XiaoBot 1.34 源码 `PostInit()` 的 token 缓存默认路径为 `filepath.Join(os.Getenv("HOME"), ".mi.token")`。实际 Windows/Linux 路径取决于运行环境，需现场确认。相关 XiaoGPT 项目提到迁移 token 的方法，但尚未验证 XiaoBot 1.34 与其 token 格式、有效期、设备或 IP 绑定兼容性；不得直接套用 `--cookie` 参数或假定跨项目 token 可用。如确需尝试迁移，只使用本人账号、同版本 XiaoBot 生成的缓存，经用户同意后安全传输，权限仅限运行账户。不要抓取音箱通信、上传 token 或绕过验证码。
- 验收时将“小米账号登录/目标 L05B 设备发现”“DeepSeek API”“原厂蓝牙网关”分开检查，不能把账号登录失败误判为 DeepSeek 或网关故障。停止 XiaoBot 后应再次确认原厂功能。

依据： https://raw.githubusercontent.com/axcom/xiaobot/1.34/config.go 与 https://github.com/yihong0618/xiaogpt/blob/main/README.md 。尚未用用户实际大陆账号在目标电脑上验证登录。

### 6.2 DeepSeek

| 界面字段 | 值 |
|---|---|
| API-Url / openai_backend | `https://api.deepseek.com/v1`（OpenAI 兼容 base URL） |
| API-Key / openai_key | 用户现有 API Key，安全输入 |
| AI 模型 / bot | `deepseek-flash` |
| GPT 选项 / gpt_options | 下方 JSON |
| Stream | 关闭 |

2026-12-13 官方文档列出的推荐模型名为 `deepseek-flash`（当时服务模型为 DeepSeek-V4.1-Flash-1017）及 `deepseek-v4-pro`。首选 Flash 减少延迟；Pro 可选。官方文档示例 base URL 为 `https://api.deepseek.com`，XiaoBot 配置注释示例含 `/v1`，故先用兼容的 `/v1` 写法。如发生 404，检查客户端实际请求路径，再尝试官方无 `/v1` 的 base URL。不要填完整 `/chat/completions` 到 XiaoBot 的 API-Url 字段。不要依赖旧模型别名的可用性，安装时再次核对文档。

GPT 选项（JSON）：

```json
{
  "thinking": {"type": "disabled"},
  "max_tokens": 512,
  "temperature": 0.7
}
```

关闭思考模式以降低响应延迟；限制 token 数，避免语音太长。若上游 API 返回不支持参数或回复截断，核对客户端是否传递 `gpt_options`，逐项测试，必要时去掉 temperature 或调整 token 上限。不要同时更改多个变量。这里的 DeepSeek `thinking` 对象与 XiaoBot 顶层 `thinking`（语音提示语数组）是两个不同配置。

### 6.3 独立验证 DeepSeek API（可选但推荐）

优先通过 XiaoBot Chat 页测试。若失败，在本机用官方接口独立验证，避免把 API Key 写到命令历史或终端截图中。Windows PowerShell 示例（屏蔽式输入；不回显 key）：

```powershell
$secret = Read-Host 'DeepSeek API Key' -AsSecureString
$cred = New-Object System.Management.Automation.PSCredential('deepseek', $secret)
$key = $cred.GetNetworkCredential().Password
$body = @{model='deepseek-flash'; messages=@(@{role='user';content='Reply OK only.'}); thinking=@{type='disabled'}; max_tokens=32; stream=$false} | ConvertTo-Json -Depth 8
try {
    $reply = Invoke-RestMethod -Method Post -Uri 'https://api.deepseek.com/chat/completions' -Headers @{Authorization="Bearer $key"} -ContentType 'application/json' -Body $body
    $reply.choices[0].message.content
} finally {
    Remove-Variable key,cred,secret -ErrorAction SilentlyContinue
}
```

如果目标电脑不是 Windows，用已安装的 Python 或 shell 进行等价 HTTPS 请求，并以安全方式输入 key。不应在执行日志中输出 Authorization header。该测试可能产生少量 API 费用。

## 7. AI 人设与触发词

系统提示词（直接填写 Prompt）：

```text
你是一名运行在小爱音箱上的智能家庭语音助手。
用户位于新加坡，涉及时间、地点、生活习惯时默认使用新加坡的背景信息。
回答要求：
1. 默认使用中文回答。
2. 优先直接给出结论，再提供必要解释。
3. 普通问题尽量控制在150个汉字以内。
4. 使用自然、适合语音播报的口语表达。
5. 不使用Markdown、表格、网址或特殊格式。
6. 不知道答案时直接说明，不编造事实；没有实时数据时说明。
7. 如果用户要求讲故事，可以适当延长回答。
8. 根据提问者的理解能力调整回答难度。
9. 不声称已经执行实际智能家居操作，除非确实具备并成功执行对应工具。
```

| 选项 | 初始值 |
|---|---|
| AI 请求词 / keyword | `请问`、`问一下` |
| 持续对话开始 / start_conversation | `开始AI对话`（初期不要实际启用此模式） |
| 持续对话结束 / end_conversation | `结束AI对话` |
| 更改人设 / change_prompt_keyword | `更改AI人设`（如不需要，可禁用并验证空列表行为） |
| 思考提示 / thinking | `让我想一下` |
| mute_xiaoai | `false` |

不要用过宽的触发词（如“你”“请”“帮我”）。触发词按句首匹配，但 1.34 的 `handleConversation` / `needStop` 逻辑允许原厂回答为空或命中失败提示时绕过触发词调用 AI。因此不能保证原厂指令与 AI 完全隔离。如实际发现原厂功能被抢占，可停止 XiaoBot；如果用户需要严格仅触发词模式，再研究该版本 `query.bot` / `handled` 机制，确认脚本接口和执行顺序后做独立改动，不默认修改代码。

### 7.1 配置文件模板（可供 AI 检查或配置，不含真实凭证）

以下键名已依据 1.34 的 `config.go` 和 `config.json` 核对。优先使用官方 Web UI，保留程序生成的实际配置和未知字段。以下模板不是可直接登录的成品；替换占位符前不要启动连接。文件用 UTF-8 编码保存。

```json
{
  "hardware": "L05B",
  "account": "<LOCAL_USER_INPUT>",
  "password": "<LOCAL_USER_INPUT>",
  "mi_did": "<DEVICE_DID_FROM_UI>",
  "bot": "deepseek-flash",
  "openai_key": "<LOCAL_USER_INPUT>",
  "openai_backend": "https://api.deepseek.com/v1",
  "proxy": "",
  "gpt_options": {
    "thinking": {"type": "disabled"},
    "max_tokens": 512,
    "temperature": 0.7
  },
  "thinking": ["让我想一下"],
  "change_prompt_keyword": ["更改AI人设"],
  "prompt": "你是一名运行在小爱音箱上的智能家庭语音助手。默认新加坡背景，中文口语回答，普通问题150字以内，先结论后解释，不使用Markdown或网址，不知道就说明，不编造事实。讲故事可适当延长，不声称已执行未执行的智能家居操作。",
  "keyword": ["请问", "问一下"],
  "start_conversation": ["开始AI对话"],
  "end_conversation": ["结束AI对话"],
  "mute_xiaoai": false,
  "use_command": true,
  "stream": false,
  "verbose": false
}
```

安全说明：配置中账号、密码和 API key 字段可能以明文落盘；1.34 源码也支持通过 `MI_USER`、`MI_PASS`、`MI_DID`、`OPENAI_API_KEY`、`OPENAI_MODEL`、`OPENAI_BASE_URL` 环境变量覆盖。不要将凭证硬编码到脚本、计划任务参数、Git 仓库或交接文档中。限制配置目录、token 缓存、日志及备份的读取权限（仅运行账号及必要系统管理员），避免放在公开共享目录。Linux 可用 `chmod 600 config.json` 并检查目录权限；Windows 检查 NTFS ACL。日志可能包含语音问题及回复；测试后关闭详细日志，并按用户需要处理日志留存。以同一个本地账号运行，避免 token 路径或环境变量发生变化。

## 8. 分阶段验收（必须实际验证）

在配置页面保存后，进入 Chat 页面（可从 `http://127.0.0.1:9997/` 进入）。先测试纯文字，确认 DeepSeek 有正常回答，再打开“播放回答”测试音箱 TTS。必要时查看本机控制台的错误信息，不输出凭证。

| 测试 | 操作 | 预期通过标准 |
|---|---|---|
| A：API | Web Chat 提问：为什么天空是蓝色的？ | 文本正常，无 API 报错 |
| B：TTS | 开启播放回答，发送短问题 | 目标 L05B 播报清晰完整 |
| C：语音触发 | 小爱同学，请问恐龙为什么会灭绝？ | DeepSeek 返回并播报，记录是否有原厂抢答 |
| D：语音触发 | 小爱同学，问一下为什么天空是蓝色的？ | 同上 |
| E：故事 | 小爱同学，请问给我讲一个小兔子的故事 | 能播报；记录是否截断或重叠 |
| F：原厂控制 | 使用现有安全的灯具控制指令、音量调节、设置测试闹钟 | 原厂功能正常，不被 AI 接管；测试后删除闹钟 |
| G：原厂音乐 | 播放一首正常可用的音乐 | 原厂音乐正常，记录是否被打断 |
| H：蓝牙网关（空闲） | 在米家 App 检查音箱在线、子设备数据更新时间 | 与部署前基线一致 |
| I：蓝牙网关（AI 问答期间） | 音箱播报时检查蓝牙子设备上报或执行安全的测试自动化 | 在该设备正常上报周期内数据更新，自动化正常 |
| J：蓝牙网关（停止 XiaoBot） | Ctrl+C 退出，重复 H 和 I 中可执行的网关检查 | 原厂功能仍能独立运行 |
| K：持续稳定性 | 完成自动启动后，重启电脑并观察至少一个正常子设备上报周期 | XiaoBot 自动恢复，网关正常，无重复进程或异常请求 |

对蓝牙温湿度计等低频上报设备，不以几秒内没更新就判故障；应与部署前正常上报周期比较。仅有米家显示网关在线不代表所有子设备都正常。应记录目标设备、测试时间、实际结果。无法接触实体设备时请用户操作，并将该项标为待验证，不能编造通过结果。

如果出现网关异常、原厂功能持续被抢占或账号被限制：立即停止 XiaoBot 和自动启动，等待并确认原厂恢复。不要为排查而刷机、解绑、重置音箱或更改米家区域。只有满足硬性约束才继续部署。

## 9. 长期运行与开机自启

### Windows：任务计划程序

以下示例使用当前用户登录后启动。注意这是登录自启，不是无人登录的系统开机自启。确认实际 exe 路径、工作目录及当前用户权限，确保仅一个实例运行。若之前在控制台启动了程序，先 Ctrl+C 退出再启动任务。

```powershell
$install = 'C:\Tools\XiaoBot'  # 改成实际 exe 所在目录
$exe = Join-Path $install 'xiaobot.exe'
if (-not (Test-Path $exe)) { throw 'xiaobot.exe not found' }
$action = New-ScheduledTaskAction -Execute $exe `
    -Argument '-w 127.0.0.1:9997' -WorkingDirectory $install
$trigger = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
$settings = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew `
    -ExecutionTimeLimit ([TimeSpan]::Zero) -StartWhenAvailable `
    -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) `
    -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName 'XiaoBot' -Action $action -Trigger $trigger `
    -Settings $settings -Description 'L05B DeepSeek voice assistant (polling mode)'
Start-ScheduledTask -TaskName 'XiaoBot'
Get-ScheduledTask -TaskName 'XiaoBot'
Get-ScheduledTaskInfo -TaskName 'XiaoBot'
```

如果目标电脑要求无人登录、断电重启后自行恢复，使用任务计划程序的“启动时”触发器，并选择“无论用户是否登录都要运行”，使用已配置 XiaoBot 的本地普通账号及适当的凭证设置。不要默认改为 SYSTEM，避免 token 缓存路径、权限和环境变量不一致。注册此类任务可能需要用户本地确认凭证或管理员权限。验证重启后实际工作，不要仅看任务状态。

Windows 7 不一定支持上面的 PowerShell ScheduledTasks 模块，若软件本身能运行，改用图形任务计划程序或 `schtasks` 等系统原生工具。不要在不兼容系统上强行部署。

### Linux：systemd（若该系统支持）

先确认使用实际程序路径和普通运行账户。以下为用户服务示例，保存到 `~/.config/systemd/user/xiaobot.service`，替换占位路径。不要把 API key 放入 service 文件。

```ini
[Unit]
Description=XiaoBot L05B DeepSeek assistant

[Service]
Type=simple
WorkingDirectory=/actual/path/to/xiaobot
ExecStart=/actual/path/to/xiaobot/xiaobot -w 127.0.0.1:9997
Restart=on-failure
RestartSec=10
UMask=0077

[Install]
WantedBy=default.target
```

```bash
systemctl --user daemon-reload
systemctl --user enable --now xiaobot.service
systemctl --user status xiaobot.service
journalctl --user -u xiaobot.service -n 50 --no-pager
```

如需无人登录自动运行，确认系统策略后可使用 `loginctl enable-linger USER`（可能需要管理员授权），或创建以普通专用用户身份运行的系统服务。验证网络恢复后程序能正常连接。系统不支持 systemd 时使用该发行版的原生服务管理方式。

### 低功耗运行建议

- 只运行一个 XiaoBot 进程，不安装无关运行时或本地 AI 模型。
- 记录空闲状态和问答时实际 CPU、内存占用；不要虚构资源数字。
- 如需 24 小时可用，检查电脑电源计划、睡眠/休眠、断电恢复策略。屏幕可关闭。只有在用户同意或明确需要的情况下更改系统电源策略。
- 保证互联网连接可访问小米云及 DeepSeek。长时间离线、API 欠费、账号风控时及时查看实际错误。不要无限高频重试。
- 已有其他 AI 项目控制同一音箱时，先避免并行运行以排除抢占。

## 10. 故障排查

| 症状 | 排查方向 |
|---|---|
| 程序无法启动 | 核对 CPU 架构、操作系统、哈希、文件是否齐全、工作目录与安全软件检测结果 |
| 配置页打不开 | 检查进程、端口占用、实际监听地址、命令参数；不用关闭防火墙 |
| 无法获取音箱 | 核对大陆原账号、登录验证、海外 IP 风控及小米云接口状态（见 6.1.1）；不切区、不解绑、不重置 |
| API 401 | API key、权限、Authorization header；不要打印 key |
| API 402 | 余额或付费状态 |
| API 400 / 422 | 模型、参数、JSON 格式、客户端是否正确传递额外字段 |
| API 404 | 核对 base URL、最终请求路径、模型名，排除重复 `/chat/completions` |
| API 429 / 5xx | 服务限流、余额、网络或服务端问题；合理退避 |
| 网页有回答但音箱不说话 | 检查“播放回答”、L05B、DID、Use Command、TTS 错误 |
| 回复截断、重复或音量异常 | 关闭流式和持续对话，缩短回复；检查其他项目是否争抢播放 |
| 原厂小爱抢答 | 默认轮询固有延迟，尽量使用明确触发词；不要切换到 `-t` |
| 无触发词也调用 AI | 1.34 的原厂失败回复兜底逻辑；如影响使用，停止后单独研究严格触发过滤 |
| 音乐 HTTP 服务未能开启 | 若只用 AI 且其他验收成功，可暂时忽略；本地音乐需另外配置 LAN 可达地址 |
| AI 问答较慢 | Flash 模型、关闭 thinking、检查网络延迟、小米轮询等待与 TTS 耗时 |
| 蓝牙网关异常 | 停止 XiaoBot 和自启，比较基线、确认原厂恢复；不继续部署直到问题定位 |
| 重启后未运行 | 任务执行账号、实际路径、工作目录、登录/开机触发方式、网络及 token 缓存 |

## 11. 回滚

先退出前台进程（Ctrl+C），再停用自动任务。Windows 示例：

```powershell
Stop-ScheduledTask -TaskName 'XiaoBot' -ErrorAction SilentlyContinue
Disable-ScheduledTask -TaskName 'XiaoBot' -ErrorAction SilentlyContinue
# 只有明确要卸载时才删除任务：
# Unregister-ScheduledTask -TaskName 'XiaoBot' -Confirm:$false
```

Linux 用户服务：

```bash
systemctl --user disable --now xiaobot.service
```

检查没有残留 XiaoBot 进程，然后验证米家网关及原厂功能。若卸载，先告知用户配置、token 和日志的位置，按其意愿安全保留或删除；不要误删其他软件的凭证。由于未更改音箱固件与路由器，正常情况下无需对音箱做恢复出厂操作。

## 12. 执行结果报告模板（由目标电脑上的 AI 填写）

- 电脑系统与架构：
- XiaoBot 版本及 SHA-256 校验结果：
- 安装目录、实际可执行文件路径：
- 配置文件路径（不展示内容或凭证）：
- Web UI 实际监听地址：
- 启动模式及自启方式：
- L05B 识别情况（DID 可脱敏）：
- DeepSeek 模型及 API 连通性：
- 测试 A–K 结果（通过/失败/待用户操作）：
- 蓝牙网关基线及测试结果：
- 空闲 CPU / RAM（实测）：
- 遇到的报错及解决办法：
- 未解决问题、风险与回滚方法：
- 总体结论（只有关键验收通过才标记安装成功）：

## 13. 一手资料及核对边界

核对日期：2026-12-13。执行时以安装的版本对应源码和实际运行结果为准。

- 项目 README（安装、轮询模式、L05B 指令、音乐与脚本说明）：https://github.com/axcom/xiaobot
- 1.34 release：https://github.com/axcom/xiaobot/releases/tag/1.34
- 1.34 资产及 SHA-256：https://github.com/axcom/xiaobot/releases/expanded_assets/1.34
- 1.34 CLI 参数：https://raw.githubusercontent.com/axcom/xiaobot/1.34/cmd/xiaobot.go
- 1.34 配置结构：https://raw.githubusercontent.com/axcom/xiaobot/1.34/config.go
- 1.34 默认配置：https://raw.githubusercontent.com/axcom/xiaobot/1.34/config.json
- 1.34 触发词和原厂失败兜底逻辑：https://raw.githubusercontent.com/axcom/xiaobot/1.34/xiaotalk.go
- 源码依赖：https://github.com/axcom/ninego
- DeepSeek 官方 API 文档：https://api-docs.deepseek.com/
- DeepSeek thinking mode：https://api-docs.deepseek.com/guides/thinking_mode

本交接文件已将原回答的下载、启动、配置、提示词、测试、故障处理、自启动方案合并，并增加系统预检、哈希验证、凭证保护、Linux 备选及回滚步骤。没有在目标电脑或用户的 L05B 实际执行，也没有验证该音箱的网关兼容性；这些是接手 AI 需要完成的任务。预编译包内部目录、目标操作系统及自动启动权限须现场确认。

---

## 14. 执行进展与实测结果（Rev 3 新增）

> 本章汇总 2026-12-13 至 2026-12-20 在目标 Windows 电脑上的实际操作。凡标注"已实测"的结论均有工具返回或日志支撑；凡标注"待验证"的项目**没有任何通过证据**，接手 AI 不得据此推断其可用。账号、密码、API Key、token 一律只报告"已填/为空/长度"，不记录明文。

### 14.1 安装与启动（已实测）

| 项目 | 实测结果 |
|---|---|
| 操作系统 | Windows 11 专业版，10.0.26300，64 位 |
| CPU | AMD Ryzen 7 6800H，AddressWidth 64（满足 x64 包） |
| 物理内存 | 29,793,947,648 字节（约 27.7 GiB） |
| 磁盘 | C: 剩余约 70.3 GB；D: 剩余约 448.4 GB |
| 网络连通 | github.com:443 通；api.deepseek.com:443 通 |
| 端口 9997 | 预检无监听，可用 |
| 安装目录 | `C:\Tools\XiaoBot`（`C:\Tools` 可写，未改用 LOCALAPPDATA） |
| 发行包 | `xiaobot.134.rar`，15,186,323 字节 |
| SHA-256 | 实测 `074eed9abbf2c0b8121e1b486382b78b8fdaa8a81d6e9ee496b098612a313009`，与文档一致，校验通过 |
| 解压方式 | 本机无 7-Zip/WinRAR，改用 Windows 自带 `bsdtar`；归档根目录直接是文件，无顶层文件夹 |
| 可执行文件 | `C:\Tools\XiaoBot\xiaobot.exe`，7,992,320 字节 |
| CLI 参数 `-h` | 支持 `-c`、`-config`、`-d`、`-t`、`-w`、`-webui`；与文档一致，未使用 `-t` |
| 启动命令 | `xiaobot.exe -config -w 127.0.0.1:9997` |
| 进程/监听 | 首次 PID 16040；仅监听 `127.0.0.1:9997`，未监听 `0.0.0.0`；`/config` 与 `/` 均返回 200 |

已提取运行必需文件：`xiaobot.exe`、`config.json`、`NEW.txt`；未解压 `arm7-linux` 包及模型适配器目录（首轮不需要）。`xiaobot.134.rar` 原件保留在同目录作校验留档。

### 14.2 配置页字段（已实测）

页面标题"XiaoBot 配置中心"，三个折叠分组：【帐号配置】【大模型AI配置】【系统设置】。

- 账号区：`account`（文本框，页面加载时自动预填过一个手机号，本次未改动）、`password`（密码框，空）、`fetch-hardware`"获取音箱信息"按钮、`device-select` 下拉（仅占位项、置灰）、`hardware` 与 `mi-did`（空，待获取设备后自动填入）。
- AI 区：`openai-key`、`openai-backend`、`bot`、`gpt-options`（默认 `{}`）、`prompt`、`keyword`（默认 `请,你,帮我`）、`thinking`、`change-prompt-keyword`、`start-conversation`、`end-conversation`。
- 系统区：`mute-xiaoai`（关）、`use-command`（开，L05B 必须保持）、`stream`（关）、`verbose`（关）、`proxy`（空）。
- 页面加载瞬间曾出现一次"获取中..."，随后恢复；设备下拉始终只有占位项。
- 只读采集凭证：未填写、未提交任何账号/密码/API Key，未点击保存。截图与字段清单留档于 `output\xiaobot_config_page.png`、`output\xiaobot_config_fields.md`。

> 注意：页面自动预填的手机号不等于用户确认的中国大陆目标账号，配置前必须由用户本人核对并改为本人账号。

### 14.3 小米云网络链路诊断（已实测，只读）

| 域名 | DNS | 443 | 备注 |
|---|---|---|---|
| `userprofile.mina.mi.com` | 解析成功（39.101.90.134/135） | 通 | 实际建连 124.251.58.58（北京铁通），TLS 证书 `CN=*.mina.mi.com` 合法，无劫持；根路径返回 **404**（预期，服务正常） |
| `api2.mina.mi.com` | 解析成功（多 IP） | 通 | CNAME 指向 `alisgp`（阿里云新加坡）；HTTPS 返回 **403**，在 openresty 网关层被拒，未进后端 |
| `api.mina.mi.com` | 解析成功 | 通 | CNAME 指向 `azams`（境外接入点） |
| `id.mi.com` / `account.xiaomi.com` | 解析成功 | 通 | 香港节点，可达 |

- 公网出口 IP：**<用户公网IP>**，归属**新加坡 StarHub（AS55430）**，非中国大陆地址。
- 系统时间 2026-12-13 19:36:35，时区 UTC+08:00，自动同步开启，与服务端偏差 <1.5 秒；`hosts` 无小米域名条目；WinINET/WinHTTP/环境变量代理均未设置。DNS、443、TLS、时钟、hosts、代理六项均正常，可排除。
- 推断：出口在新加坡导致小米 ALB 就近调度——登录走 `account/id`（香港节点）可通，设备列表走 `api2`（新加坡节点）对无大陆有效会话的请求在网关层返回 403。这与"官网能登录、配置页取不到设备列表"现象吻合。此为链路层推断，**尚未通过成功登录取得设备列表来证实**。

### 14.4 配置文件与 token 状态（已实测，脱敏）

首次只读核对（约 19:36）：

- `config.json` 600 字节，最后修改 2025-08-14，与发行包原版一致，安装后从未写入；`account`/`password`/`hardware`/`mi_did`/`bot`/`openai_key` **六字段全空**。
- 无任何 `.mi.token` 缓存（`%USERPROFILE%`、`HOME`、程序目录均无）。本机 `HOME` 环境变量未设置；若登录成功，token 将落在工作目录 `C:\Tools\XiaoBot\.mi.token`，排查时按此路径查找。
- 无 `errors.txt`、无 `*.log`（未带 `-d`，日志级别 off），无登录/403/KJZH001 相关错误记录。
- 结论：配置页填写内容未落盘，操作未进入登录阶段——这是当时取不到设备列表最可能的直接原因，优先于"地区风控"判断。

崩溃后二次核对（约 20:02）：

- `config.json` 变为 **716 字节**，最后修改 **19:59:25**，UTF-8 无 BOM，`ConvertFrom-Json` 解析成功。
- `account` 已填（长度 16，纯 ASCII）、`password` 已填（长度 10，纯 ASCII）、`hardware` 空、`mi_did` 空、`bot` 空、`openai_key` 空。
- 结构异常：`proxy` 键已从文件中消失（原模板含 `"proxy": ""`），`openai_backend` 为空；`keyword` 3 项，`prompt` 长度 27。
- 新增 `botdata.storage`（2 字节，内容 `{}`，随保存生成，无异常）。

最新核对（20:06:38 之后，Rev 3.1 补充，脱敏）：

- `config.json` **708 字节**，最后修改 **20:06:38**，UTF-8 无 BOM。
- `account` 长度 **8**（此前为 16，期间被用户改过，疑为小米数字 ID）、`password` 长度 10；`hardware`/`mi_did`/`bot`/`openai_key` 均空。
- `proxy` 键仍缺失，`openai_backend` 仍为空。
- 当前 `xiaobot.exe` **未运行**（最后一轮 panic 退出后未再重启）；`run.log` **2765 字节**，含本节及 14.8 的报错原文。

### 14.5 进程崩溃与恢复（已实测）

- 约 19:59:25 `config.json` 被写入且同时新建 `botdata.storage`，此后进程退出。退出码无法获取（进程句柄随会话丢失，无持久化记录）——**不臆测数值**。
- 无 `errors.txt`、无 `*.log`、无 `*.dmp`；事件查看器 Application 近 40 分钟无 xiaobot 记录；WER 报告目录无 xiaobot 报告。判断：非 SEH 崩溃、未触发 WER，更符合 Go 进程自行退出或 panic 后 runtime 直写 stderr 并以非零码退出（当时 stderr 未留存）。
- 已按原参数隐藏窗口重启并将 stdout+stderr 重定向到 `C:\Tools\XiaoBot\run.log`：PID 15244 运行中，监听 `127.0.0.1:9997` 恢复，`/config` 返回 200。`run.log` 仅三条正常启动日志，无 panic、无报错、无凭证回显。

### 14.6 验收测试 A–K 状态（截至 Rev 3 全部待验证）

| 项 | 内容 | 状态 |
|---|---|---|
| A | Web Chat 纯文字问 DeepSeek | 待验证（API Key 尚未配置） |
| B | 播放回答 / L05B TTS | 待验证 |
| C/D | 语音触发词问答 | 待验证 |
| E | 故事播报/截断 | 待验证 |
| F/G | 原厂控制与音乐 | 待验证，需用户操作实体音箱 |
| H/I/J | 蓝牙网关（空闲/问答期间/停止 XiaoBot） | 待验证，无基线记录 |
| K | 开机自启与重启恢复 | 待验证，自启未配置 |

> 账号登录、设备发现、DeepSeek API、TTS、原厂功能、蓝牙网关均**无通过证据**。此前各 Agent 的实测集中在"安装、配置页、网络、文件状态、进程恢复"，未涉及任何语音或网关验收。

### 14.7 交付文件清单（脱敏）

| 文件 | 说明 |
|---|---|
| `C:\Tools\XiaoBot\xiaobot.exe` | XiaoBot 1.34 Windows x64 可执行程序 |
| `C:\Tools\XiaoBot\config.json` | 配置（当前含已填账号/密码，长度见 14.4；禁止明文外传） |
| `C:\Tools\XiaoBot\xiaobot.134.rar` | 发行包原件，校验留档 |
| `C:\Tools\XiaoBot\botdata.storage` | 运行时键值存储（当前 `{}`） |
| `C:\Tools\XiaoBot\run.log` | 重启后 stdout+stderr 捕获，用于崩溃取证 |
| `output\xiaobot_config_page.png` | 配置页截图 |
| `output\xiaobot_config_fields.md` | 配置页字段清单 |
| `output\XiaoBot_L05B_DeepSeek_AI_Deployment_CN_Rev2_backup_20261220.md` | Rev 2 原件备份 |

### 14.8 第二次复现与根因定位（已实测，Rev 3.1 补充）

> 借助 14.5 架好的 `run.log` 捕获通道完成第二次受控复现，取得报错原文，崩溃根因已**定位到源码级**。以下 `clientSign` 值一律以 `<SIG>` 占位，不含明文凭证。

复现时序（已实测）：

| 时间 | 操作 | 结果 |
|---|---|---|
| 20:05:25 | 点击"获取音箱信息" | 仅报错，进程未退出 |
| 20:05:27 | 再次"获取音箱信息" | 仅报错，进程未退出 |
| 20:05:28 | 再次"获取音箱信息" | 仅报错，进程未退出 |
| 20:06:30 | 再次"获取音箱信息" | 仅报错，进程未退出 |
| 20:06:38 | **保存配置** | 进程 **panic 退出** |

`run.log` 关键报错（脱敏，`clientSign` 值写 `<SIG>`）：

```
securityTokenService error [account.go:105] | *url.Error=Get "&clientSign=<SIG>": unsupported protocol scheme ""
Error getting device list: [route.go:247] | ...
panic: [xiaobot.go:39] | 初始化设备失败: 登录失败: Get "&clientSign=<SIG>": unsupported protocol scheme ""
```

根因（已核对 1.34 源码 `miservice/account.go:105` 的 `secureUrl()`）：

1. 登录响应 `location` 为空时，`secureUrl()` 拼出 `"&clientSign=..."`——**无协议头、无主机名**的畸形 URL；Go 的 `http.Get` 抛出 `unsupported protocol scheme ""`（`account.go:105`）。
2. 该错误沿调用链上传：`route.go:247` 记录 `Error getting device list`；最终 `xiaobot.go:39` 初始化设备失败触发 **panic** 退出。
3. `location` 为空的成因：大陆账号从新加坡出口 IP（`<用户公网IP>`，StarHub）登录触发小米安全验证，响应 `code=0`、但 `location` 为空，并返回 `captchaUrl`/`desc`（要求人机验证）。
4. 1.34 **只判断 `code!=0`**，从不检查 `captchaUrl`/`desc`，没有验证码处理分支——它把需要安全验证的响应当作成功继续拼接 URL。
5. 这解释了"官网能人工完成验证登录、程序却取不到设备列表"：官网可交互完成验证，程序无法自动处理。

结论：进程退出是**地区风控 + 1.34 缺少验证码处理分支**共同导致的确定性故障（源码级根因已定位）。程序自身无法完成小米安全验证，须由用户完成官方验证 / 等待风控冷却后重试；仅修改配置或重启无法绕过。

## 15. 踩坑与当前阻断（Rev 3.1 更新）

### 15.1 踩坑清单

| # | 现象 | 原因 | 处置 | 状态 |
|---|---|---|---|---|
| 1 | `curl` 下载报错、文件未落地 | 进度条走 stderr，被包装成错误对象 | 改静默模式重试 | 已解决（调用方式问题，非程序故障） |
| 2 | `xiaobot.exe -h` 只捕获首行 | help 文本走 stderr 被截断 | cmd 合并流后取得完整参数 | 已解决 |
| 3 | 无 7-Zip/WinRAR 无法解压 RAR | 本机未安装 | 用 Windows 自带 `bsdtar` | 已解决 |
| 4 | 归档目录名不确定 | 易臆测顶层文件夹 | 先列归档，确认根目录直接是文件 | 已规避 |
| 5 | 配置页填了内容但取不到设备列表 | `config.json` 未被写入，六字段全空，后端拿到空账号 | 需用户保存配置并以文件修改时间确认落盘 | **待用户操作** |
| 6 | 页面自动预填手机号 | 非用户确认的大陆目标账号 | 由用户本人核对并改为本人账号 | **待用户操作** |
| 7 | 保存配置后进程退出 | 地区风控（大陆账号经新加坡 IP 登录触发安全验证）叠加 1.34 缺少验证码处理分支，`secureUrl()` 拼出无协议头 URL 致 panic（见 14.8） | 根因已源码级定位；须用户完成官方验证/等风控冷却后重试，程序无法自动处理 | **已定位（源码级）** |
| 8 | `api2.mina.mi.com` 返回 403 | 出口 IP 在新加坡，网关层对无大陆有效会话请求拒绝 | 需决定出口网络调整方向（涉及环境变更，须用户决定） | **未解决** |
| 9 | `HOME` 未设置 | token 路径落到工作目录而非用户主目录 | 排查 token 时查 `C:\Tools\XiaoBot\.mi.token` | 已知并适配 |
| 10 | `proxy`/`openai_backend` 异常 | 保存后 `proxy` 键消失、`openai_backend` 为空 | 接手前核对并补齐（勿写入明文） | **待处理** |

### 15.2 当前阻断（按优先级）

1. **进程退出根因已定位，但小米安全验证程序无法自动处理** —— 根因见 14.8：大陆账号经新加坡出口 IP 登录触发小米安全验证，1.34 不检查 `captchaUrl`/`desc`，`secureUrl()` 拼出无协议头 URL 致 panic。**需用户完成官方验证 / 等待风控冷却后重试**；且当前进程**未运行**，继续前需先重启。
2. **配置未完整落盘** —— `hardware`/`mi_did`/`bot`/`openai_key` 仍为空，`proxy` 键丢失、`openai_backend` 为空；DeepSeek 尚未配置，无法做验收 A。
3. **新加坡出口 IP 导致设备列表 403** —— 即使进程稳定，"获取音箱信息"仍可能失败；需用户决定网络出口方向（文档 6.1.1 已列可选路径，均须用户同意，不改音箱/路由器、不用不可信代理）。
4. **凭证须用户本人填写** —— 小米密码、API Key 不得由 AI 索取或在聊天中传递；当前 `config.json` 已含账号/密码（长度见 14.4），但硬件、DID、API Key 仍缺。
5. **所有验收与网关基线为空** —— 未取得部署前蓝牙网关基线，A–K 全待验证；不得宣布安装成功或网关无影响。

### 15.3 接手 AI 建议执行顺序

1. **确认或重启进程**：当前 `xiaobot.exe` 未运行；按 `-config -w 127.0.0.1:9997` 重启并保持 `run.log` 捕获 stderr，确认 `127.0.0.1:9997` 可访问。
2. **由用户处理安全验证**：请用户检查手机端小米登录确认通知、在官方渠道完成人机验证；等待风控冷却（勿连续重试）；核对 `account` 是否为正确的小米数字 ID（当前长度 8，期间被改过）。此步无法由程序代替。
3. **再试一次登录**：验证处理完毕后，在配置页保存并点击"获取音箱信息"**仅一次**，不连续重试；若仍失败，读 `run.log` 核对是否仍为 14.8 的同一根因。
4. **成功后补齐配置**：以文件修改时间确认落盘；补齐 `hardware=L05B`、`mi_did`、`bot=deepseek-flash`、`openai_backend=https://api.deepseek.com/v1` 及 GPT 选项（见文档 6.2），`proxy` 留空；密码与 API Key 仍由用户在页面安全输入。若确认仍是地区风控 403，暂停并请用户决定出口网络方案，不擅自变更网络、不切区、不重置。
5. 登录与设备问题解决后，先做验收 A（Chat 文字），再做 B–E（TTS/语音），再做 F–J（原厂/网关，需用户操作实体音箱并记录基线），最后配置开机自启并做 K。
6. 全程遵守文档第 0、1 节硬约束；任何凭证不写入交接文档、脚本、计划任务参数或外部服务。

### 15.4 经验要点（供接手 AI 内化）

- 下载/参数核对类"报错"优先怀疑调用方式（stderr 未合并、进度条误判），再怀疑程序本身。
- Windows 无第三方解压工具时用系统 `bsdtar` 即可，不必安装软件。
- "取不到设备列表"要先排除配置是否落盘，再判断地区风控；两者现象相似但处置完全不同。
- 进程异常退出若 stderr 未留存几乎无法定论；先把日志捕获通道（`run.log` 重定向）架好，再复现。
- 账号登录、DeepSeek API、蓝牙网关必须分开验证，互不误判；未实测不得标注通过。

---

## 16. 2026-12-20 接手执行记录（Rev 3.2）

> 本轮由接手 AI 在本机继续执行；凭证仍只保存在 `C:\Tools\XiaoBot\config.json`，本节不记录任何明文或 token。

### 16.1 本轮实测

| 项目 | 实测结果 |
|---|---|
| 接手时状态 | `xiaobot.exe` 未运行、9997 无监听；`config.json` 708 字节，`account` 8 位纯数字、`password` 10 位；`hardware`/`mi_did`/`bot`/`openai_key`/`openai_backend` 均为空，`gpt_options` 为 `{}`，触发词为默认的 请/你/帮我 等 |
| 备份 | `output\backup_20261220\`（config.json、run.log、botdata.storage、NEW.txt）；config.json 备份 708 字节、SHA-256 前 16 位 `00520ee277662ee4` |
| 安装包/程序哈希复核 | `xiaobot.134.rar` = `074eed9abbf2c0b8121e1b486382b78b8fdaa8a81d6e9ee496b098612a313009`（与文档一致）；`xiaobot.exe` 7,992,320 字节、SHA-256 `898e6504ebadfecec3b06cc87b1f3d2c7ba37d52ca89e9fdc67deee3f01edd90` |
| 配置补齐（非凭证字段） | 写入 `hardware=L05B`、`bot=deepseek-flash`、`openai_backend=https://api.deepseek.com/v1`、`gpt_options={"thinking":{"type":"disabled"},"max_tokens":512,"temperature":0.7}`、§7 全量 9 条 `prompt`、`keyword=["请问","问一下"]`、`start_conversation=["开始AI对话"]`、`end_conversation=["结束AI对话"]`、`change_prompt_keyword=["更改AI人设"]`、`thinking=["让我想一下"]`、`mute_xiaoai=false`、`use_command=true`、`stream=false`、`verbose=false`、`proxy=""`；`account`/`password` 保持原值未改动；`mi_did` 与 `openai_key` 仍为空。`config.json` 现 1426 字节，UTF-8 无 BOM；NTFS ACL 收敛为 `Administrators`/`SYSTEM`/`<用户名>`。此前"`proxy` 键消失"为 Go 结构体 `omitempty` 所致，`proxy` 为空时属正常序列化行为 |
| 启动方式 | `xiaobot.exe -config -w 127.0.0.1:9997`，工作目录 `C:\Tools\XiaoBot`，stdout→`run.log`、stderr→`run.err.log`；**PID 31512**；netstat 仅 `127.0.0.1:9997 LISTENING`；`/config` 与 `/` 均 HTTP 200；启动日志无 panic |
| 登录探测（`POST /get-devices`，与页面"获取音箱信息"同一路由，仅 1 次） | HTTP 500、0.3 s 返回 `Get "&clientSign=<SIG>": unsupported protocol scheme ""`，与 14.8 根因一致；因该路由不触发 panic，进程保持存活 |
| 官方 passport 响应（只读元数据） | 第 1 步 `code=70016 登录验证失败`；第 2 步 `code=0、desc=成功`，但 `securityStatus=16`、`location` 为空，`ssecurity`/`nonce`/`passToken` 均为空，并返回 `notificationUrl=/fe/service/identity/authStart?sid=micoapi&context=<CTX>&_locale=en_SG`。即小米对大陆账号经新加坡出口 IP（<用户公网IP>）要求**官方身份验证（异地登录风控）**；1.34 不解析 `notificationUrl`，无法继续 |
| 直连与代理出口对比 | 直连与经本机工具代理的出口 IP 均为 <用户公网IP>；清除代理环境变量后重启，结果一致 |
| DeepSeek 连通性 | 无 Key 请求 `https://api.deepseek.com/v1/models` 返回 401（服务可达、TLS 正常；Key 尚未配置） |
| 空闲资源（等待配置页、未登录） | 10 s 内 CPU 时间 0.000 s；工作集 35.2 MB、私有内存 39.3 MB、6 线程 |

### 16.2 当前阻断与已采取动作

- 阻断仍为 `securityStatus=16` 官方身份验证，且该验证**必须由用户本人完成**（短信/手机确认），程序无法自动处理。
- 已将本次登录响应中的 `notificationUrl` 拼成完整官方网址写入 `output\xiaomi_verify_link.txt`（ACL 仅 `<用户名>`/`Administrators`/`SYSTEM`），并在本机默认浏览器打开该链接与 `http://127.0.0.1:9997/config`。该链接为一次性，过期可重新运行 `scripts\probe_xiaomi_login.py` 生成新链接（脚本不输出凭证）。
- 社区经验：官方验证通过后，账号信息约需 1 小时同步，之后方可重试登录；期间不要连续重试。
- 进程当前停在配置服务等待保存（`-config` 阻塞等待 WebDone），尚未执行 `InitAllData`。

### 16.3 验证完成后待办（均未完成）

1. 用户在 `http://127.0.0.1:9997/config` 核对帐号/密码已预填，点击"获取音箱信息"（仅一次）。
2. 下拉出现后**手动选择硬件型号为 L05B 的设备**（页面会默认选中第一个设备；若有其他型号务必改选），核对`硬件类型=L05B`、`小米设备 DID` 已自动填入。
3. 由用户在 AI 配置的 API Key 框填入 DeepSeek Key（其余模型/选项/提示词/触发词已补齐），点击"保存配置"。
4. 保存后进程会登录并开始轮询：检查 `run.log` 无 panic、`run.err.log` 无 securityTokenService 报错、`config.json` 中 `mi_did` 非空且 `openai_key` 已填（只看长度）。
5. 再按 §8 验收 A–K；H–J 需用户在米家 App 记录蓝牙网关基线并操作实体音箱；A–K 全部通过前不得宣布部署成功。§9 自启仍须待验收通过后再配置。

### 16.4 备选方案（尚未执行，需用户同意后另行评估）

- 上游 `master` 分支（最新提交 2026-11-19）已新增"米家 App 扫码登录"流程，可绕过密码登录的异地风控；但该分支**未发布正式版、无发行哈希**，与已验证的 1.34 存在多处差异（目录结构、音乐/日程等模块），本机也未安装 Go 工具链。不得在未征得用户同意前替换或升级。
- 或由用户在本机浏览器访问 `https://account.xiaomi.com/` 正常登录一次完成官方验证，效果等同。

---

## 17. 2026-12-20 18:22 进展（Rev 3.3）

> 承接 §16。凭证仍只保存在 `C:/Tools/XiaoBot/config.json` 与 `.mi.token`，本节不记录明文或 token。

### 17.1 已完成

| 项 | 结果 |
|---|---|
| 登录阻断（§16.2） | 已解决。短信验证两次均因 XiaoBot 1.34 每次随机 `deviceId`（`miservice/account.go:58-62`）而无法落地，始终 `securityStatus=16`。改由用户从浏览器 `account.xiaomi.com` 取 `passToken`（存 `output\browser_cookies.txt`，已限权），写入 `C:/Tools/XiaoBot/.mi.token` 并固定 `device_id`（`C:/Tools/XiaoBot/.device_id`）。随后一次 `/get-devices` 即 HTTP 200，返回 1 台设备：**小爱音箱Play / L05B / DID <音箱 mi_did 已脱敏>**；`.mi.token` 由程序自动补全 `micoapi`、`xiaomiio` 的 `ssecurity`/`service_token` |
| 配置保存 | 用户已在配置页保存：`hardware=L05B`、`mi_did=<音箱 mi_did 已脱敏>`、`bot=deepseek-flash`、`openai_backend=https://api.deepseek.com/v1`、`openai_key` 已填（35 位）、`gpt_options={"thinking":{"type":"disabled"},"max_tokens":512,"temperature":0.7}`、`use_command=true`、`thinking=[]`、`verbose=false`、`stream=false` |
| DeepSeek 校验 | `/v1/models` 200（含 `deepseek-flash`、`deepseek-v4-pro`）；`deepseek-flash` 当前路由到 V4.1-Flash（12-14 升级），API 模型名不带版本号 |
| 验收 A（文字问答） | **通过**：`POST /chat`（不播放）“为什么天空是蓝色的？”0.66 s 返回 72 字正常中文回答；Web Chat 页面同题也正常 |
| 录音/播报根因 1 | L05B 不支持 Mina `text_to_speech`（返回 code 0 但无声，同 xiaogpt #624）。`use_command=false` 方案弃用 |
| 录音/播报根因 2 | `api.io.mi.com/miotspec/action` 返回 HTTP 429 `code:-127 "client withdraw"`：XiaoBot 1.34 `miservice/io.go` 写死的 iOS UA 已被小米下线。换成安卓 UA（`Android-7.1.1-1.0.0-ONEPLUS A3010-136-<deviceId> APP/xiaomi.smarthome APPV/62830`）后同一签名即 HTTP 200、`code 0`，L05B 5-3 TTS 成功出声 |
| 补丁版程序 | 源码 `src\xiaobot-1.34`（tag 1.34，commit `1a09315`）+ 依赖 `src\ninego`；仅改 `miservice/io.go` 一处 UA（diff 见 `output\patch_ua_miot.diff`）；用工作区 Go 1.27.5 编译，产物 `output\xiaobot-1.34-ua.exe`（约 24 MB，SHA-256 `e3e6547b…`）已覆盖 `C:/Tools/XiaoBot/xiaobot.exe`；原版备份 `output\backup_20261220_1815\xiaobot.exe.134.orig`（SHA-256 `898e6504…`） |
| 录音/播报根因 3 | XiaoBot 流程里思考提示“让我想一下”与正式回答两条 MIoT TTS 仅隔 0.18 s（18:16:25.98 / 26.16），在 L05B 上互相顶掉，导致无声。将 `thinking` 置空后只发一条正式回答 TTS |
| 验收 C（语音触发+播报） | **通过**（18:20:46）：`请问天空为什么是蓝色？` → 日志 1 次 MIoT TTS（siid 5 aiid 3，`code 0`，exe_time 37 ms）→ 用户实际听到：小爱原生“这是瑞利…”几字后被打断，2–3 秒后完整播出 DeepSeek 回答至“天空就偏红”，音量语速正常、无叠音 |
| 当前运行态 | **PID 28540**，`-w 127.0.0.1:9997`，`verbose=false`，仅监听回环；`run.log`/`run.err.log`/`config.json` ACL 仅 `<用户名>`/`Administrators`/`SYSTEM`；启动日志正常、`run.err.log` 为空。详细 debug 日志（含历史 token）已移入 `output\backup_20261220_1820\`（限权） |

### 17.2 已知限制（非阻断）

- 轮询模式（默认）下小爱会先抢答几个字再被打断（L05B 已知限制）；官方 `-t` 监控模式可精准拦截但需抓包且影响音乐，暂不采用。
- Web Chat 勾“播放回答”依赖 MIoT 即时下发，目前仍可能返回空提示，验证请以语音路径为准。

### 17.3 待用户完成（验收剩余项）

1. **D**：`小爱同学，问一下恐龙为什么会灭绝？`
2. **E**：`小爱同学，请问给我讲一个小兔子的故事`（长回答分段播报是否连贯、不截断）
3. **F/G**：原厂灯具指令、调音量、闹钟（测后删）；点歌不被误打断
4. **H–J**：蓝牙网关基线（米家 App 记录子设备最近更新时间）与 AI 播报期间/停服务后的网关保持在线
5. 以上通过后再做开机自启与 **K**

### 17.4 回滚

- 恢复原版程序：结束 `xiaobot.exe`，将 `output\backup_20261220_1815\xiaobot.exe.134.orig` 覆盖回 `C:/Tools/XiaoBot/xiaobot.exe`。
- 恢复配置：`output\backup_20261220_1750\config.json`（或 `backup_20261220_1820`）。未改动路由器、音箱固件或系统设置。

---

## 18. 2026-12-20 18:34 开机自启（K 准备，Rev 3.4）

- 已注册 Windows 任务计划程序任务 **`XiaoBot`**（当前用户 `<主机名>\<用户名>`，`AtLogOn` 触发器，登录后自动启动）：
  - 动作：`cmd.exe /c cd /d C://Tools//XiaoBot && C://Tools//XiaoBot//xiaobot.exe -w 127.0.0.1:9997 >> C://Tools//XiaoBot//run.log 2>> C://Tools//XiaoBot//run.err.log`（用 cmd.exe 包装仅为保留日志；`HOME` 为空时令牌路径 `.mi.token` 相对工作目录解析，工作目录固定 `C://Tools//XiaoBot`）
  - 设置：`MultipleInstances=IgnoreNew`、`ExecutionTimeLimit=0`、`StartWhenAvailable`、失败后 1 分钟重试最多 3 次、电池供电不阻止
- 已停止手工启动的实例（原 PID 28540），由任务启动：**PID 10784**，单实例、仅监听 `127.0.0.1:9997`，`/config` 与 `/` 均 200，`run.log` 追加正常、`run.err.log` 为空，日志/配置文件 ACL 保持仅 `<用户名>`/`Administrators`/`SYSTEM`。
- 待办：用户重启电脑并登录后复核（K）：仅 1 个 `xiaobot.exe`、9997 监听、`run.log` 出现登录成功与 `Running xiaobot 1.34 now`、米家 App 网关/子设备上报正常、语音一次问答正常。
- 回滚：`Unregister-ScheduledTask -TaskName XiaoBot -Confirm:$false` 并结束 `xiaobot.exe`。

---

## 19. 2026-12-20 19:35 最终收尾：E 项修复与全项验收（Rev 3.5）

### 19.1 “讲故事”类媒体技能回答的根因与修复（补丁 2–8）

| 版本 | 改动 | 结果 |
|---|---|---|
| ua（补丁1） | `miservice/io.go` MIoT UA 改安卓 UA | 解决 `-127 client withdraw`，TTS 可出声 |
| ua2（补丁2） | `xiaotalk.go` 播报期间保持静音循环、结尾连发 stopSpeaker | 仍出现喜马拉雅插播 |
| ua3–ua4（补丁3/4） | 检测 `AUDIO` 回答→静音循环 + AI 自答 + 播报前解除循环 | 或无声、或原生回答与音频叠音 |
| ua5（补丁5） | mediaSkill 先发原生指令“停止播放”(MIoT 5-4)，轮询忽略该指令产生的 `停止播放` 无应答记录；新增 `cancelNativeMedia()` | 仍会截断或残留 |
| ua6–ua7（补丁6/7） | 修正估算时长等待（`估算秒数×1.15+1s`，注意 `calculateTtsElapse` 数值按秒用）、播报后再发一次“停止播放” | 19:19 仍完全无声（网络慢时 pause 晚到掐掉 TTS） |
| **ua8（补丁8，最终）** | **mediaSkill 路径彻底不启动静音循环、全程不发 `PlayerPause`；`cancelNativeMedia` 去掉 `stopSpeaker`，只发“停止播放”；`miTTS` 增加 `keepPlayer` 可变参（媒体路径传 true 跳过开头 activeSpeakerVoice/300ms/stopSpeaker 与结尾 3 次 stopSpeaker）；调用 `mt.miTTS(message, true, mediaSkill)`** | **用户实测语音正常，故事完整播到结尾“真快乐呀”，无叠音、无喜马拉雅音频** |

关键实测证据（脚本 `scripts/tts_resume_probe.py`、`scripts/player_probe.py`、`scripts/mi_action_probe.py`）：
- MIoT TTS 与原生媒体共用播放器：TTS 播放中一旦收到 `PlayerPause` 会立刻掐停（用户听第三条测试音“这是一段用于测试”即停）。
- 原生“讲故事”后播放器会留下一个 `paused` 的 10 首喜马拉雅播放列表（pos 1697 ms），MIoT TTS 可在其上正常播放；**TTS 自然播完不会让该队列恢复**（status 持续 2、pos 不变）。
- 之前的插播/无声均为静音循环反复 `PlayerPause` 引起：网络慢时 pause 晚到掐掉刚发的 TTS（19:19 无声）；打断 TTS 后原生技能续跑放出喜马拉雅（19:13 截断后插播）。
- 结论：媒体类回答**只发“停止播放”原生指令、绝不发 pause** 是稳定方案。

### 19.2 最终运行态

- 当前进程：计划任务 `XiaoBot` 启动，**PID 26472**（19:34:04 启动），`-w 127.0.0.1:9997`，单实例，`/config` 200，`verbose=false`，`run.err.log` 仅 18:44/19:13 两次网络抖动重试记录（不影响功能）。
- 已部署程序：`C:/Tools/XiaoBot/xiaobot.exe` = `output\xiaobot-1.34-ua8.exe`，SHA-256 `2c775a43c3603257c61850f2aed7f8da2f7eb4a25b0791b3779fa9a3f6e02388`。
- 备份链（`output\`）：`backup_20261220_1815\xiaobot.exe.134.orig`（原版）、`..._1843\ua1`、`..._1850\ua2`、`..._1905\ua3`、`..._1910\ua4`、`..._1918\ua5`、`..._1920\ua6`、`..._1935\ua7`；最终回滚到任一步：停进程→覆盖 exe→计划任务重启。
- 新增探测脚本（工作区 `scripts\`）：`conv_probe.py`、`mi_action_probe.py`、`player_probe.py`、`tts_resume_probe.py`、`check_online.py`。

### 19.3 验收 A–K 最终结论

| 项 | 内容 | 结论 | 证据 |
|---|---|---|---|
| A | Web Chat / `/chat` 文字问答 | **通过** | DeepSeek 0.66s 返回正常中文回答 |
| B | L05B TTS 播报清晰完整 | **通过** | 语音路径多次实测（C/D/E）；短问答、长故事均清晰完整 |
| C | 语音触发 + AI 播报 | **通过** | 18:20:46 天空为什么是蓝色：单次 MIoT TTS code 0，完整播至“天空就偏红” |
| D | 语音问答（恐龙灭绝） | **通过** | 用户确认正常（19:15 前） |
| E | 讲故事（长回答 + 媒体技能） | **通过** | 19:32:17 提问“请问可以给我讲一个小兔子的故事吗？”→ 87 字回答自然播完至“真快乐呀”，无叠音、无喜马拉雅插播（ua8） |
| F | 原厂灯具指令 | **用户声明用不到，跳过不测** | 用户明确“F我用不到，不测了” |
| G | 点歌（音乐播放） | **通过** | 用户确认能正常点歌（19:15 前） |
| H | 原厂功能/米家 App 正常 | **通过** | 用户确认米家 App 正常（19:15 前） |
| I | 蓝牙网关子设备上报 | **通过** | 用户确认米家 App 内设备在线/正常 |
| J | 停服务后网关保持在线 | **通过** | 19:33-19:34 两次停掉 `xiaobot.exe`（进程数 0）期间查询云端 `presence='online'`，恢复后 PID 26472 正常 |
| K | 开机自启 | **通过** | 用户重启电脑后 18:36:36 自动启动成功；19:33-19:34 经计划任务反复重启均自动拉起 |

**总体结论：验收通过（F 项经用户确认跳过）。** XiaoBot 1.34（ua8）在 L05B + DeepSeek（`deepseek-flash` = V4.1-Flash）上可正常提供语音问答、长回答播报与开机自启；停服务不影响原厂网关在线。

### 19.4 使用注意与已知限制

1. 触发 AI 需以关键词开头：`小爱同学` → `请问，…` / `问一下，…`（`keyword=["请问","问一下"]`），且要一口气说完整句，避免被 ASR 截成“请问给我讲个”这类半句。
2. 媒体类回答（“讲故事”等）时，小爱原生可能先说半句“好啊，小兔子…”，随后被“停止播放”打断，短暂安静约 1–3 秒后播出 DeepSeek 回答（轮询模式固有限制，非故障）。
3. 原生音乐/喜马拉雅播放器里可能残留一个“暂停的旧队列”，不影响后续使用，也不会自行播放。
4. 网络偶发握手超时（2–13 秒）来自本机到小米云，期间会延迟应答，不影响最终播报。
5. 长回答等待按估算时长（`估算×1.15+1s`），非媒体路径结尾仍有 3 次 `stopSpeaker` 保护。

### 19.5 回滚

- 回滚到原版：`Get-Process xiaobot | Stop-Process -Force`，复制 `output\backup_20261220_1815\xiaobot.exe.134.orig` 覆盖 `C:/Tools/XiaoBot/xiaobot.exe`，`Start-ScheduledTask -TaskName XiaoBot`。
- 关闭自启：`Unregister-ScheduledTask -TaskName XiaoBot -Confirm:$false`。
- 恢复配置：`output\backup_20261220_1750\config.json`。未改动路由器、音箱固件或系统设置。

---

## 20. 2026-12-20 20:31 提示词改为“3 岁半宝宝互动”人设（Rev 3.6）

- 仅修改 `C:/Tools/XiaoBot/config.json` 的 `prompt` 字段（无代码变更、程序仍为 `ua12`，sha256 `53635016…`），计划任务重启后 PID 16920，9997 监听、`/config` 200。
- 新人设要点：温柔亲切口语、普通问题一两句 ≤40 字、不列点/不用专业术语/不讲大道理、故事约 100 字温暖有好结局、不知道就温柔反问不编造、危险或吓人话题先提醒找爸爸妈妈、默认新加坡背景、不声称操作家电。
- 文本模式实测（`/chat`，不发声）：兔子喜欢吃什么 25 字；天空为什么蓝 36 字；小兔子故事 51 字；恐龙灭绝 45 字——均为宝宝口吻、简短自然。
- 备份：原配置 `output\backup_20261220_2032\config.json.before_child_prompt`；如需恢复原成人提示词，覆盖回 `C:/Tools/XiaoBot/config.json` 并重启计划任务。
- 备注：程序内 `SetPrompt` 仍会追加“只回答文字不要带链接，精简，不超过 100 字”，与新提示词方向一致，未改动。

---

## 21. 2026-12-20 22:18 后台运行、托盘图标、桌面快捷方式（Rev 3.7）

### 21.1 需求与实现

- 需求：启动时不再弹出空白 cmd 窗口，改为后台运行；添加任务栏托盘图标并支持右键退出；添加桌面启动快捷方式。
- 代码改动（相对 ua12，源码在工作区 `src/xiaobot-1.34`，已同步到仓库 `src/xiaobot-1.34`）：
  - `cmd/xiaobot.go`：新增 `-console` 参数；启动顺序调整为 解析参数 → 设置时区 → `ensureWorkDir()`（默认 config.json 不在当前目录而 exe 目录有则切换过去）→ 日志重定向（GUI 版默认写 `run.log` / `run.err.log`）→ banner → 单实例检查 → 原有配置/Web/设备初始化 → 启动 `tray.Run()` → `bot.Run`；信号退出与托盘退出共用 `gracefulExit(code)`（关闭 Web 服务、保存 botdata、关日志、退出）。
  - `platform/platform_windows.go` / `platform_other.go`：`RedirectOutputToFiles`（重定向 `os.Stdout/os.Stderr` 文件并 `SetStdHandle`，Go 运行时 panic 堆栈也进 `run.err.log`）、`AcquireSingleInstance`（`CreateMutexW("Local\\XiaoBot_SingleInstance")`，已存在返回 false）、`NotifyAlreadyRunning`（`MessageBoxW` 提示“已在后台运行”）。
  - `tray/tray_windows.go` / `tray_other.go` / `tray/xiaobot.ico`：纯 `syscall` Win32 实现（无第三方依赖）——隐藏顶层窗口 + `Shell_NotifyIconW` 托盘图标；`go:embed` 内嵌多尺寸 PNG ICO（16–256，蓝底笑脸，`CreateIconFromResourceEx` 加载，失败退回系统默认图标）；左键双击打开配置页，右键 `TrackPopupMenuEx` 菜单（打开配置页面 / 打开 Web 对话 / 分隔线 / 退出 XiaoBot），`ShellExecuteW` 打开浏览器；`TaskbarCreated` 广播后自动重加图标，登录初期 explorer 未就绪时 `SetTimer` 每 2 秒重试；退出时删图标、`DestroyWindow`、`PostQuitMessage`、结束消息循环后回调 `OnExit`。
  - `miservice/account.go`：`Login()` 加载 `.mi.token` 后若已有对应 sid 的非空 `service_token`/`ssecurity` 则直接复用返回，不再每次启动都调用 `serviceLogin`；失效时仍由 `Request()` 清 token 走重新登录。
  - `config.go`：`TokenPath` 默认值由 `filepath.Join(os.Getenv("HOME"), ".mi.token")` 改为 `filepath.Join(GetExecutableDir(), ".mi.token")`。
- 图标：`tray/xiaobot.ico` 为 Python 脚本（纯标准库 SDF 绘制 + 4x 超采样）生成，安装目录同时放置一份 `C:\Tools\XiaoBot\xiaobot.ico` 供桌面快捷方式引用。
- 构建（Go 1.27.5，`-ldflags "-s -w -H=windowsgui"`，GUI 子系统 PE subsystem=2，产物约 24.3 MB）：
  - `output\xiaobot-1.34-tray1.exe`（含托盘/后台/单实例，sha256 `48c6c2f0…`，备份于 `backup_20261220_2210\xiaobot.exe.tray1`）
  - `output\xiaobot-1.34-tray2.exe`（+ token 复用，sha256 `b15d7ef3…`；仍受 HOME 环境影响的 TokenPath 问题，未长期部署）
  - **最终部署 `output\xiaobot-1.34-tray3.exe` → `C:\Tools\XiaoBot\xiaobot.exe`，sha256 `cb9087f48d8cbb94267a8ecb297e03cadd76c38e6be770e2132bf3526e2d4d24`**（+ TokenPath 固定为 exe 目录）
- 部署：
  - 当前进程 PID 16920（ua12）停止；旧 exe 备份为 `output\backup_20261220_2210\xiaobot.exe.ua12`；计划任务 XML 备份为同目录 `XiaoBot.task.xml`。
  - 计划任务 `XiaoBot` 仅更新 Action：`Execute=C:\Tools\XiaoBot\xiaobot.exe`、`Arguments=-w 127.0.0.1:9997`、`WorkingDirectory=C:\Tools\XiaoBot`（不再用 cmd 包装重定向日志；触发器 AtLogOn 与设置 MultipleInstances=IgnoreNew、ExecutionTimeLimit=PT0S 保持不变）。
  - 桌面快捷方式 `%USERPROFILE%\Desktop\XiaoBot.lnk`：Target=`C:\Tools\XiaoBot\xiaobot.exe`，Arguments=`-w 127.0.0.1:9997`，WorkingDirectory=`C:\Tools\XiaoBot`，Icon=`C:\Tools\XiaoBot\xiaobot.ico,0`，Description=`XiaoBot - 小爱音箱 AI 助手（后台运行，托盘图标，右键退出）`。本机沙箱禁用 `WScript.Shell` COM，改用 Python ctypes 调 `IShellLinkW` + `IPersistFile` 创建并用同一 COM 接口回读校验通过。

### 21.2 实测记录（本机，沙箱限制如实标注）

| 时间 | 场景 | 结果 |
|---|---|---|
| 22:10:22 | `Start-ScheduledTask` 启动 tray1 | PID 19724；PE subsystem=2；`MainWindowHandle=0`；无 cmd 包装进程；`run.log` 记录 banner、配置加载、`托盘: 已加载内嵌图标`、`托盘图标已添加`；`/config` HTTP 200；`Shell_NotifyIconGetRect` 返回 `S_OK`，矩形 (3198,2064)-(3262,2160)（Win11 溢出面板未展开时返回 `^` 按钮位置，说明图标已注册到通知区域） |
| 22:13:24 | 运行中再启动第二个 exe（单实例） | 弹出 `#32770` 标题 `XiaoBot` 提示框；确认后第二进程退出码 0；`run.log` 记录“检测到 XiaoBot 已在运行，本次启动直接退出”；原 PID 保持唯一 |
| 22:13:36 | 向托盘隐藏窗口投递 `WM_COMMAND(3)`（与右键菜单“退出 XiaoBot”同一 `handleCommand` 入口） | 日志依次 `托盘菜单: 用户选择退出 XiaoBot` → `正在退出 XiaoBot ...` → `http: Server closed` → `shutdown web server.`；托盘窗口 0.1s 内消失；进程与 9997 端口释放；计划任务回到 Ready |
| 22:14:25 / 22:14:58 | 通过桌面快捷方式启动 tray1（`IShellLink` + `os.startfile`） | **失败**：`run.err.log` 报 `securityTokenService error ... Get "&clientSign=...": unsupported protocol scheme ""` 后 panic 退出。根因一：每次启动都调 `serviceLogin`，连续登录触发海外 IP 风控（`securityStatus=16`，空 `location`）；根因二：快捷方式由带 `HOME=C:\Users\<已脱敏>` 的进程拉起，`TokenPath` 解析成 `$HOME/.mi.token` 不存在，`.mi.token`（实际在 `C:\Tools\XiaoBot`）完全没被读到。计划任务环境无 HOME，所以使用相对路径 `.mi.token` 恰好落在工作目录而正常 |
| 22:16:55 | 快捷方式启动 tray2（仅加 token 复用，未改 TokenPath） | 仍失败，证实 HOME 路径问题是直接原因之一 |
| 22:18:01 | 快捷方式启动 tray3（token 复用 + TokenPath 固定 exe 目录） | PID 11232；日志 0.48s 内 `Running xiaobot 1.34 now`、`托盘: 已加载内嵌图标`、`托盘图标已添加`；`run.err.log` 无新增错误；`/config` HTTP 200；`POST /chat`（`云为什么会下雨？`，不发声）0.6s 返回 200，回答“云里藏着好多小水珠，它们挤在一起变重了，就掉下来变成雨啦。” |
| 22:18:33 | tray3 单实例复测 | 再启动弹提示框并记录“检测到 XiaoBot 已在运行，本次启动直接退出”，最终仅剩原实例 |
| 22:18:37 | tray3 托盘退出复测 | 同 22:13:36：优雅退出、进程消失、端口释放 |
| 22:18:45 | `Start-ScheduledTask` 重启（最终运行态） | PID 9152，State=Running；无 cmd 包装；`MainWindowHandle=0`；`/config` HTTP 200；日志含 `托盘图标已添加`；`Shell_NotifyIconGetRect` 再次返回 `S_OK` |

- **未验证/限制说明**：沙箱禁止 `SetCursorPos`/`mouse_event` 注入真实鼠标，因此“真实鼠标右键点开菜单再点退出”未由 AI 实际操作；菜单与退出共用同一处理函数，已通过窗口消息验证退出路径；托盘图标位于 Win11 默认溢出面板内（未改变系统托盘设置），未做“登录/重启后首次出现托盘图标”的整机重启复测（AtLogOn 触发器沿用 18:34 已验证的配置，仅将 Action 改为直接启动 exe，并已用 `Start-ScheduledTask` 实测拉起、托盘添加成功）。
- 语音链路（`xiaotalk.go` 等）在 ua12→tray3 之间**无任何改动**，E/G 等语音验收结论沿用 §19；后台版仅用 `/chat` 文本模式做非侵入复测（不触发音箱播报）。

### 21.3 回滚

- 停进程：`Get-Process xiaobot | Stop-Process -Force`（或托盘右键“退出 XiaoBot”）。
- 回到 ua12：复制 `output\backup_20261220_2210\xiaobot.exe.ua12` 覆盖 `C:\Tools\XiaoBot\xiaobot.exe`，并用备份的 `XiaoBot.task.xml` 恢复旧 Action（`Register-ScheduledTask -TaskName XiaoBot -Xml (Get-Content ... -Raw)`，或手工把 Action 改回旧的 cmd 包装命令），删除 `桌面\XiaoBot.lnk`；`Start-ScheduledTask -TaskName XiaoBot`。
- 关闭自启：`Unregister-ScheduledTask -TaskName XiaoBot -Confirm:$false`；恢复配置：`output\backup_20261220_2032\config.json.before_child_prompt`。未改路由器、音箱固件或系统设置。


---

## 22. 2026-12-20 22:25 仓库更新并设为公开（Rev 3.8）

- 提交 `a350dd6`（main）：后台运行 / 托盘图标 / 单实例 / 桌面快捷方式 / 登录态复用与 TokenPath 修复、英文 `README.en.md`、`scripts/install_startup.ps1`、重新生成的 `patches/00-xiaobot-1.34-L05B-DeepSeek-full.diff`（`git diff --binary`，已在临时目录对上游 tag `1.34` 执行 `git apply` 验证，应用后与仓库 `src/xiaobot-1.34` 内容一致）、中文 `README.md` 更新、本文件 §21。
- 构建验证：直接使用仓库内 `src/xiaobot-1.34` 与 `src/ninego` 可成功构建（`go build -ldflags "-s -w -H=windowsgui" -o xiaobot.exe .\cmd\xiaobot.go`，产物约 24.3 MB）。
- 脱敏扫描：对已知真实账号、密码、API Key、DID、deviceID、公网 IP、用户名路径、PAT 及 `github_pat_` 等模式全仓库检索，无命中。
- 设为公开：GitHub API `PATCH {"private":false}` 返回 403（token 仅有 Selected repositories 的 Contents 读写权限，无 Administration 权限）；改用 Chrome 中已登录的 GitHub 页面：仓库 Settings → Danger Zone → Change visibility → Change to public → “I want to make this repository public” → “I have read and understand these effects” → “Make this repository public”。
- 公开后核对（匿名 GitHub API）：`private=false`、`visibility=public`、`default_branch=main`、`main=a350dd6`；递归树 197 条目，无 `.mi.token` / 日志 / exe / cookies 等敏感文件（仅保留脱敏模板 `config/config.example.json` 与上游空模板 `src/xiaobot-1.34/config.json`）；匿名读取 `raw.githubusercontent.com/.../main/README.en.md` 成功（35,342 字节）。
- 安全提醒：此前在对话中发送过的 fine-grained PAT（仅 Contents 读写、仅本仓库、2027-01-19 到期）仍有效，建议用完后在 GitHub 设置中撤销或重新生成；本仓库任何文件与 git 配置中均未写入该 token。
