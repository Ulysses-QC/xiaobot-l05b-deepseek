# 小爱音箱 L05B × XiaoBot × DeepSeek（3 岁半宝宝陪伴版）

把 **小米小爱音箱 Play（L05B）** 接入 **DeepSeek** 的个人部署方案与补丁源码。

- **原生只保留音乐控制**：点歌、播放、暂停、继续、切歌、音量等指令直接交给小爱原生处理。
- **其余所有提问都交给大模型**：不需要再说“请问”开头；小爱原生最多说半句就会被原生“停止播放”指令打断，随后由 DeepSeek 用温柔、简短的口语回答，并通过音箱原生 TTS 播报。
- **默认人设是 3 岁半宝宝的语音小伙伴**：普通回答一两句话、不超过 40 字，不用专业术语，讲故事约 100 字、温暖有好结局。
- **不影响原厂功能**：不刷机、不 Root、不改路由器，保留米家 App、蓝牙网关与子设备上报。

> 本仓库基于 [`axcom/xiaobot`](https://github.com/axcom/xiaobot) 的 **1.34** 发行版（tag `1.34`，commit `1a09315`）修改，并附带部署过程中用到的诊断脚本和完整记录。所有凭证、设备标识、个人网络信息均已脱敏。

---

## 一、我的运行环境

| 项目 | 实际配置 |
|---|---|
| 音箱 | 小米小爱音箱 Play，型号 **L05B**，原厂固件，未刷机/未 Root |
| 账号 / 地区 | 中国大陆小米账号，在新加坡使用（默认时区 Asia/Singapore，UTC+8） |
| 主机 | Windows 11 专业版（10.0.26300，64 位），AMD Ryzen 7 6800H（8 核 16 线程），27.7 GB 内存 |
| 部署目录 | `C:\Tools\XiaoBot`（`xiaobot.exe`、`config.json`、`.mi.token`、`.device_id`、日志） |
| 运行方式 | Windows 任务计划程序任务 **`XiaoBot`**：当前用户登录时触发（AtLogOn），`cmd.exe /c cd /d C:\Tools\XiaoBot && xiaobot.exe -w 127.0.0.1:9997 >> run.log 2>> run.err.log`，单实例（IgnoreNew） |
| 监听地址 | 仅 `127.0.0.1:9997`（配置管理页 `http://127.0.0.1:9997/config`），不做公网映射 |
| 程序版本 | XiaoBot 1.34 + 本仓库补丁（`src/xiaobot-1.34` 三个文件改动，见 `patches/`） |
| 构建环境 | Go 1.27.5 windows/amd64（`go.mod` 声明 `go 1.24.0`），`go build -ldflags "-s -w"`，产物约 24 MB |
| 大模型 | DeepSeek 官方 API，`model = deepseek-flash`（即 V4.1-Flash），`openai_backend = https://api.deepseek.com/v1` |
| 运行模式 | 默认轮询模式（**不使用** `-t` 或 `mac_monitor.sh`） |
| 系统提示词 | 宝宝陪伴人设，见 [`config/prompt-baby.txt`](config/prompt-baby.txt) |

---

## 二、它是怎么工作的

1. 音箱保持原厂系统，唤醒词仍是“小爱同学”，语音识别和原生回答由小米云完成。
2. XiaoBot 在电脑上大约每秒轮询一次云端对话记录。识别到新提问后按规则分流：
   - **音乐/播放控制**（`isNativeMusicControl`）→ 直接放行，不打断、不接管，由小爱原生应答和执行；
   - **其他一切提问** → 发送 MIoT 原生指令“停止播放”（`siid=5, aiid=4`）打断小爱当前的播报/待播媒体，然后调用 DeepSeek 生成回答，再用 MIoT TTS（`siid=5, aiid=3`）让音箱按原声音色播报；播报时长按“估算秒数 × 1.15 + 1 秒”等待结束。
3. 整个 AI 回答流程**不发送任何 `PlayerPause` / 静音循环**，只靠“停止播放”这一次性原生命令，原因见下文。

```
你说：“小爱同学，兔子喜欢吃什么”
  → 小米云 ASR
  → XiaoBot 轮询到记录
  → 判定：不是音乐控制 → 交给大模型
  → MIoT 5-4 “停止播放”（打断小爱原生播报，无语音应答）
  → DeepSeek 生成回答（系统提示词 = 宝宝陪伴人设）
  → MIoT 5-3 TTS 播报
  → 轮询忽略“停止播放”记录（无 answers），不当作新问题
```

---

## 三、相对原版 1.34 的改动与特别设置（重点）

### 1. MIoT 接口 UA 补丁（`miservice/io.go`）

原版使用旧版 iOS 客户端 UA 请求 `api.io.mi.com`，会被云端拒绝并返回 **`code -127 client withdraw`**，表现为 TTS 指令发不出去。补丁改为仍在服务的安卓客户端 UA，并动态带上设备 `deviceId`：

```
Android-7.1.1-1.0.0-ONEPLUS A3010-136-<deviceId> APP/xiaomi.smarthome APPV/62830
```

同时 `prepareData` 中设置 `cookies["PassportDeviceId"] = token.DeviceId`。

### 2. 对话路由：原生只留音乐控制，其余全给大模型（`xiaotalk.go`）

- 新增 `isNativeMusicControl(query)`，三层判定：
  1. **疑问句式优先判给大模型**：包含“请问、为什么、怎么、如何、什么、啥、哪个、哪里、谁、多少、吗、呢、能不能、是不是、要不要、介绍、解释、翻译、帮我写”等时，即使出现音乐词也交给 AI（避免“为什么播放不了音乐”被原生接走）。
  2. **极短指令与英文**：`停`、`暂停`、`继续`、`播放`、`闭嘴`、`安静`、`静音` 等；`stop / pause / resume / next / previous / skip / shut up / mute / volume / play / music`。
  3. **分组控制词**：播放/暂停/继续/重播；停歌、安静与情绪化说法（不要放了、别吵了、闭嘴、住嘴、吵死了、关了、不听了…）；切歌与播放模式（下一首、单曲循环、随机播放、歌单…）；收藏/歌词/下载；音量（大声点、调大、静音…）；点歌/听歌/唱歌句式；音源与曲风（喜马拉雅、QQ 音乐、电台、儿歌、轻音乐…）。
  - “想听 / 我要听 / 给我唱”只有在含“歌/曲”或是 9 字以内短句、且不含“建议/意见/看法/想法/你的”时才判为点歌，避免“我想听听你的建议”被误判。
- 删除了原版“必须以 `keyword`（请问/问一下）开头才问 AI”的门槛：除音乐控制外所有提问都由大模型回答。`keyword` 仍保留在配置里，但实际不再作为门槛。
- 入口处命中音乐控制直接 `return`，不发送“停止播放”，完全保留小爱原生行为。

### 3. 所有 AI 回答全程不发 `PlayerPause`（`xiaotalk.go` / `xiaobot.go`）

这是踩坑最多的地方，也是本仓库最重要的经验：

- 原版在播报期间会启动“静音循环”，每 250ms 发一次 `player_play_operation pause`。实测发现两个致命副作用：
  1. **网络慢时 `pause` 晚到**，会把刚发出的 MIoT TTS 立刻暂停 → 用户听到“小爱说完后没有 AI 回答”或完全无声；
  2. **打断 TTS 后，小爱原生技能会继续执行下一步** → “讲故事”类问题会把队列里的喜马拉雅音频放出来，造成叠音/插播；
  3. 另外，MIoT TTS 与原生媒体**共用播放器**，`pause` 对原生内容只是“暂停”而非“取消”，解除静音后原生内容会继续。
- 实测确认：**TTS 自然播完不会让已暂停的喜马拉雅队列恢复**，因此最终方案是：
  - 有 AI 配置时，任何回答都**不启动静音循环、不发 `PlayerPause`**（仅未配置 AI 的旧模式保留原逻辑）；
  - 新增 `cancelNativeMedia()`：只发 MIoT 原生指令“停止播放”（`siid=5, aiid=4`，无语音应答），等待约 1.2 秒；所有 AI 提问在作答前都调用一次；
  - 检测到原生回答含 `type: AUDIO`（如“讲故事”触发的喜马拉雅列表）时，`hasMediaAnswer()` 为真：不把小爱推荐语当作“答案”交给模型（避免模型原样复述“好呀，小白兔的故事｜睡前故事…来咯”），由 AI 自己作答；播报结束后**再补发一次**“停止播放”，清掉播报结束、音频通道释放后才启动的原生音频；
  - `miTTS(message, waitForFinish, keepPlayer...)` 增加可变参数：媒体/AI 路径传 `keepPlayer=true`，跳过开头和结尾的 `activeSpeakerVoice` / `stopSpeaker`；
  - 等待时长修正：`calculateTtsElapse` 返回的 `Duration` 数值实际按“秒”使用，现在按 `float64(calculateTtsElapse(value)) * 1.15 + 1.0` 秒等待，并在日志打印“估算/实际等待”，避免等待过短截断尾音或过长。
- `pollLatestAsk` 忽略 `query == "停止播放"` 且无 `answers` 的记录，防止“停止播放”指令留下的记录被当成新问题再触发一轮 AI（日志里曾出现过 AI 回答“好的，已经停止播放”）。
- 有 AI 配置时**始终播报大模型回答**：因为作答前已用“停止播放”打断原生播报，如果此时又因为“原生回答看起来有效”而不播 AI 回答，会出现两边都没声。
- 不再需要 `thinking` 提示语（思考提示与正文是两条 MIoT TTS，相隔约 0.18 秒会互相顶掉，正文被截断），所以配置里 `thinking = []`。

### 4. `config.json` 关键字段（完整脱敏模板见 `config/config.example.json`）

| 字段 | 值 | 原因 |
|---|---|---|
| `hardware` | `"L05B"` | 设备型号 |
| `mi_did` | 你的音箱 DID | 米家设备列表里的音箱 did |
| `account` / `password` | 你的小米账号密码 | **明文保存**，注意目录 ACL，不要提交 |
| `bot` | `"deepseek-flash"` | DeepSeek 的 V4.1-Flash 模型名 |
| `openai_backend` | `"https://api.deepseek.com/v1"` | OpenAI 兼容接口 |
| `openai_key` | 你的 DeepSeek API Key | 明文保存，建议用限额专用 Key，不要提交 |
| `gpt_options` | `{"thinking":{"type":"disabled"},"max_tokens":512,"temperature":0.7}` | 关闭思考模式；限制最大输出；口语化随机度 |
| `thinking` | `[]` | 空数组：关闭“思考提示语”，避免与正文 TTS 互顶 |
| `keyword` | `["请问","问一下"]` | 原版触发词，现在不再作为门槛，保留兼容 |
| `change_prompt_keyword` | `["更改AI人设"]` | 说“更改AI人设：……”可在运行时临时换人设 |
| `start_conversation` / `end_conversation` | `["开始AI对话"]` / `["结束AI对话"]` | 多轮连续对话控制词 |
| `prompt` | 宝宝陪伴人设 | 见 `config/prompt-baby.txt` |
| `mute_xiaoai` | `false` | 保留小爱原生应答（音乐控制依赖原生；也避免唤醒词被吞） |
| `use_command` | `true` | 使用 MIoT TTS 指令播报（Mina 的 `text_to_speech` 对 L05B 返回成功但无声） |
| `stream` | `false` | 关闭流式；L05B 查不到播放状态，流式分片会互相打断 |
| `verbose` | `false` | 关闭调试日志 |

> 程序在加载 `prompt` 时还会在末尾自动追加一句：“以下请只回答文字不要带链接，回答内容尽量精明简短，不要超过100字”，与“短答”人设方向一致。

### 5. 小米账号登录的特别处理（很重要）

- 在海外 IP 登录大陆账号会触发安全验证：登录接口返回 `code=0` 但 `location` 为空、`securityStatus=16`，原版 `secureUrl()` 会拼出无协议的 `&clientSign=...`，导致 `unsupported protocol scheme ""` 并 panic；短信验证也因 1.34 每次随机 `deviceId` 而无法落地。
- 实际可行的做法：
  1. 在浏览器完成小米登录（含短信/安全验证）；
  2. 把浏览器的 `passToken` 写入 `C:\Tools\XiaoBot\.mi.token`（JSON 包含 `device_id`、`user_id`、`pass_token`、`sids` 下的 `micoapi` 与 `xiaomiio` 等字段，服务程序会自动换取/续期 `service_token`）；
  3. 写入固定 16 位 `.device_id`，避免随机 deviceId 导致登录校验失效。
- `.mi.token`、`.device_id`、`config.json` 建议用 icacls 限制为仅当前用户 / Administrators / SYSTEM 可读，**绝对不要提交到任何仓库**。

### 6. 提示词（3 岁半宝宝陪伴）

完整文本见 [`config/prompt-baby.txt`](config/prompt-baby.txt)，要点：

- 用温柔、亲切、像面对面聊天的语气；始终中文、简单短句，不用专业术语、书面语和大人的口气；
- 普通问题只说一两句、**不超过 40 字**，不列点、不长篇解释、不讲大道理；
- 不用 Markdown、括号、网址、表情和复杂数字，适合直接念出来；
- 讲故事：温暖、简单、有好结局的小故事，约 100 字，句子短，主角可以是小动物；
- 没听清或不知道就温柔反问或直接说不知道，不编造；
- 默认新加坡背景；涉及危险或吓人的话题先提醒去找爸爸妈妈；
- 不声称自己做过开灯、关空调之类的实际操作。

---

## 四、构建与部署

```powershell
# 1) 克隆本仓库后进入源码目录（go.mod 通过 replace 引用同级的 ../ninego）
cd src\xiaobot-1.34
go build -ldflags "-s -w" -o xiaobot.exe .\cmd\xiaobot.go
```

1. 新建 `C:\Tools\XiaoBot`，放入 `xiaobot.exe`；复制 `config/config.example.json` 为 `C:\Tools\XiaoBot\config.json`，填入你的 `account`、`password`、`mi_did`、`openai_key`（或启动后在管理页填写保存）。
2. 启动：`C:\Tools\XiaoBot\xiaobot.exe -w 127.0.0.1:9997`；打开 `http://127.0.0.1:9997/config` 检查配置，日志在 `run.log` / `run.err.log`。
3. 首次登录如遇 `securityStatus=16` / `unsupported protocol scheme ""`，按上文“小米账号登录的特别处理”预置 `.mi.token` 与 `.device_id`。
4. 开机自启（任务计划程序，示例）：

```powershell
$action = New-ScheduledTaskAction -Execute 'cmd.exe' `
  -Argument '/c cd /d C:\Tools\XiaoBot && C:\Tools\XiaoBot\xiaobot.exe -w 127.0.0.1:9997 >> C:\Tools\XiaoBot\run.log 2>> C:\Tools\XiaoBot\run.err.log' `
  -WorkingDirectory 'C:\Tools\XiaoBot'
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName XiaoBot -Action $action -Trigger $trigger -Settings $settings -Force
```

5. 诊断脚本（`scripts/`）默认读取 `XIAOBOT_HOME`（默认 `C:/Tools/XiaoBot`）下的 `.mi.token` 与 `config.json`，设备 ID 自动从 `device_list` 获取或通过 `XIAOBOT_DEVICE_ID` 指定，不再硬编码：

```powershell
$env:XIAOBOT_HOME = 'C:\Tools\XiaoBot'
python scripts\player_probe.py status      # 查看音箱播放器状态（只读）
python scripts\check_online.py             # 查询云端设备在线状态（只读）
python scripts\mi_action_probe.py list     # 回读最近对话记录（只读）
python scripts\mi_action_probe.py action "停止播放"   # 发送 MIoT 原生指令（会操作音箱）
```

---

## 五、验收结果（A–K）

| 项 | 内容 | 结论 | 依据 |
|---|---|---|---|
| A | Web Chat / `/chat` 文字问答 | 通过 | DeepSeek 约 0.7s 返回正常中文回答 |
| B | L05B TTS 播报清晰完整 | 通过 | 短问答、长故事多次实测语音清晰完整 |
| C | 语音触发 + AI 播报 | 通过 | “天空为什么是蓝色”单次 MIoT TTS `code 0`，完整播完 |
| D | 语音问答（恐龙灭绝） | 通过 | 用户确认正常 |
| E | 讲故事（长回答 + 媒体技能） | 通过 | 87 字故事自然播完至结尾，无叠音、无喜马拉雅插播（最终方案） |
| F | 原厂灯具指令 | 用户声明用不到，跳过 | 用户明确“F 我用不到，不测了” |
| G | 点歌（音乐播放） | 通过 | 用户确认能正常点歌 |
| H | 原厂功能 / 米家 App 正常 | 通过 | 用户确认米家 App 正常 |
| I | 蓝牙网关子设备上报 | 通过 | 用户确认米家 App 内设备在线/正常 |
| J | 停服务后网关保持在线 | 通过 | 两次停掉 `xiaobot.exe`（进程数为 0）期间云端 `presence='online'` |
| K | 开机自启 | 通过 | 系统重启后自动启动；经计划任务反复重启均自动拉起 |

---

## 六、使用说明与注意事项

1. **唤醒与说话**：先说“小爱同学”，等应答后把整句一口气说完，中间不要停顿；长句可能被 ASR 截断成半句（例如“请问给我讲个”），此时会答非所问。
2. **音乐控制全部交给小爱原生**：点歌、播放、暂停、继续、切歌、下一首、音量、闭嘴/安静/别吵了等都不会被大模型接走。若某句口语被分错，可调整 `isNativeMusicControl()` 的词表或告诉我补充。
3. **AI 回答的固定节奏**：媒体类/普通提问时，小爱原生可能先说半句（如“好啊，小兔子…”），随即被“停止播放”打断，安静约 1–3 秒后播出 DeepSeek 的回答——这是轮询模式的正常现象，不是故障。
4. **不要使用 `-t` 或 `mac_monitor.sh`**：本部署只使用默认轮询模式；不做 ARP 欺骗、流量拦截、屏蔽小米云、路由器改动。
5. **播放器暂停语义**：不要在任何自动流程中对正在播报的音箱发 `pause`；它既会掐停 TTS，也会让原生技能续播喜马拉雅。原生“讲故事”后播放器里可能残留一个处于暂停状态的旧播放列表（这是小米播放器行为），不影响后续使用，也不会自行播放。
6. **网络抖动**：本机到小米云偶发 TLS 握手超时（2–13 秒），会导致该次轮询/指令延迟，重试可恢复；如长时间无响应，先看 `run.err.log` 和 `run.log`。
7. **隐私**：语音会被小米云识别并保存在小米账号的对话记录中；提问文本（及部分场景下小爱的原生回答文本）会发送给 DeepSeek。请知悉并自行评估。`config.json` 里的密码与 API Key 是明文，`.mi.token` 含登录态，注意本机权限与备份安全；建议为 XiaoBot 使用单独的、限额的 DeepSeek Key，并定期轮换小米密码/API Key（泄露后立即修改）。
8. **不要公开部署面**：管理页只监听 `127.0.0.1:9997`，不要做公网端口映射或反向代理暴露；不要把真实 `config.json`、`.mi.token`、`.device_id`、日志、Cookie 提交到仓库。
9. **只适用于 L05B**：`siid=5` 的 `aiid=3`（TTS）和 `aiid=4`（动作指令“停止播放”）以及“story 触发喜马拉雅”的行为是在 L05B 上实测的，其他型号的 MIoT 属性编号可能不同，需重新验证。
10. **变更范围**：如果修改了 Go 源码，需要重新构建并替换 `xiaobot.exe`；如需回滚，停掉进程、覆盖旧版 exe、重新启动计划任务即可。

---

## 七、已知限制

- 采用轮询（约 1 秒一次）+ 打断原生播报的方式，AI 接话有约 1–3 秒空档，且小爱原生常会先说半句。
- ASR 对长句/停顿敏感，偶尔只识别到半句。
- 媒体类回答播报结束后会再发一次“停止播放”，极少数网络上较慢时也可能延迟（视觉上表现为迟到的“安静指令”，不会有语音应答）。
- 仅在 Windows 11 + L05B 上验证；Linux/systemd 方案来自原始文档，未实测。
- 诊断脚本会读取 `.mi.token`，仅用于本机排障，请勿在不可信环境运行。

---

## 八、仓库结构

```
.
├── README.md                          # 主文档（本文件）
├── .gitignore
├── config/
│   ├── config.example.json            # 脱敏配置模板（凭证留空）
│   └── prompt-baby.txt                # 3 岁半宝宝陪伴系统提示词
├── docs/
│   └── DEPLOYMENT_NOTES.md            # 脱敏后的完整部署交接记录（含踩坑、时间线、验收）
├── patches/
│   ├── 00-xiaobot-1.34-L05B-DeepSeek-full.diff   # 相对上游 1.34 的完整补丁
│   ├── patch_ua_miot.diff                        # 补丁 1：MIoT 安卓 UA
│   └── patch_ua_miot_tts_guard.diff              # 早期 TTS/静音保护补丁（历史存档）
├── scripts/                           # 只读探测/诊断脚本（已脱敏、去硬编码）
│   ├── check_online.py                # 查设备云端在线状态
│   ├── conv_probe.py                  # 查最近对话记录结构
│   ├── mi_action_probe.py             # 发 MIoT 原生指令（5-4）/ 回读记录
│   ├── miot_probe.py                  # MIoT TTS / action / prop 探测
│   ├── mina_probe.py                  # Mina 设备列表 / text_to_speech
│   ├── player_probe.py                # 播放器状态查询 / 操作（ubus）
│   ├── probe_xiaomi_login.py          # 小米登录流程只读诊断
│   └── tts_resume_probe.py            # TTS 与暂停队列相互影响诊断
└── src/
    ├── ninego/                        # 上游 ninego 依赖（go.mod replace 引用）
    └── xiaobot-1.34/                  # XiaoBot 1.34 + 本仓库补丁
```

---

## 九、脱敏声明

本仓库已对原始部署数据做脱敏：

- **不包含**：真实 `config.json`（小米账号密码、`mi_did`、DeepSeek API Key）、`.mi.token`（passToken / serviceToken / userId / device_id）、`.device_id`、浏览器 Cookie 文件、验证链接、运行日志、编译产物 exe、备份二进制、`output/` 下的探测输出；
- **占位符替换**：部署记录中出现过的 `mi_did`、设备 `deviceID`、小米账号 ID、公网 IP、Windows 用户名与主机名，统一替换为 `<...已脱敏>` 形式；
- **脚本去硬编码**：所有 Python 脚本移除了硬编码的设备 UUID 与绝对 token 路径，改为 `XIAOBOT_HOME` 环境变量 + 自动从 `device_list` 获取设备 ID（或 `XIAOBOT_DEVICE_ID` 指定）；
- `config/config.example.json` 中 `account`、`password`、`mi_did`、`openai_key` 均为空字符串，`src/xiaobot-1.34/config.json` 为上游自带的空模板；
- 已全仓库扫描确认无真实账号/密码/Key/设备 ID/Token/个人 IP 残留。`docs/DEPLOYMENT_NOTES.md` 为过程记录，早期章节中“待验证/阻断”等状态以最终验收结论为准。

---

## 十、上游、许可与免责

- 上游项目：[`axcom/xiaobot`](https://github.com/axcom/xiaobot)（Apache License 2.0，见 `src/xiaobot-1.34/LICENSE`），基于 `longbai/xiaobot`、`yihong0618/xiaogpt` 思路的 Go 实现；依赖 [`axcom/ninego`](https://github.com/axcom/ninego)（见 `src/ninego/LICENSE`）。
- 本仓库的补丁与脚本由个人部署调试产生，仅用于自用与经验分享，不提供任何担保；使用小米/DeepSeek 服务需遵守其各自的服务条款，账号风险与费用自行承担。
- 本项目与小米、DeepSeek 官方无关。
