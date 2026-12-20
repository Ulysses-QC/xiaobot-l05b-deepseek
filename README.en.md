# Xiaomi XiaoAi Speaker L05B × XiaoBot × DeepSeek (voice companion for a 3.5-year-old)

Personal deployment of **XiaoBot 1.34** patched for the **Xiaomi XiaoAi Speaker Play (L05B)** with **DeepSeek**, plus the diagnostic scripts and full deployment records gathered while making it work.

- **Native XiaoAi keeps only music control**: play / pause / resume / next / previous / volume / stop / "be quiet" etc. are passed straight to XiaoAi untouched.
- **Everything else goes to the LLM**: no "请问" wake-word prefix is required any more; XiaoAi may start a half-sentence reply which is then interrupted by the native "停止播放" (stop playback) MIoT command, and DeepSeek answers in a gentle, short, spoken style through the speaker's native TTS.
- **Default persona: a voice buddy for a 3.5-year-old**: ordinary answers are one or two short sentences (≤ 40 Chinese characters), no jargon; stories are ~100 characters with a warm ending.
- **No impact on stock features**: no flashing, no root, no router changes; Mi Home app, Bluetooth gateway and child-device reporting keep working.
- **Background running + system tray icon + desktop shortcut**: built as a Windows GUI-subsystem executable, so auto-start no longer pops up a black `cmd.exe` window. The tray icon has a right-click menu to open the config/chat page or **exit XiaoBot**; a desktop shortcut `XiaoBot.lnk` starts it on demand; launching a second copy only shows an "already running in the background" prompt instead of starting a second instance.

> Based on [`axcom/xiaobot`](https://github.com/axcom/xiaobot) release **1.34** (tag `1.34`, commit `1a09315`). All credentials, device identifiers and personal network details have been redacted.
>
> 中文主文档：[`README.md`](README.md)

---

## 1. My environment

| Item | Actual setup |
|---|---|
| Speaker | Xiaomi XiaoAi Speaker Play, model **L05B**, stock firmware, not flashed / not rooted |
| Account / region | Mainland China Xiaomi account, used from Singapore (default time zone Asia/Singapore, UTC+8) |
| Host | Windows 11 Pro (10.0.26300, 64-bit), AMD Ryzen 7 6800H (8C/16T), 27.7 GB RAM |
| Install directory | `C:\Tools\XiaoBot` (`xiaobot.exe`, `xiaobot.ico`, `config.json`, `.mi.token`, `.device_id`, logs) |
| Startup | Windows Task Scheduler task **`XiaoBot`**: trigger AtLogOn, **directly runs** `C:\Tools\XiaoBot\xiaobot.exe -w 127.0.0.1:9997` (working directory `C:\Tools\XiaoBot`, single instance `IgnoreNew`). GUI-subsystem binary, **no cmd window**; the program appends its own logs to `run.log` / `run.err.log` |
| Tray icon | Notification area (in Windows 11 it lands in the hidden-icons overflow by default; drag it onto the taskbar to pin it). Tooltip `XiaoBot · 小爱音箱 AI 助手`; right-click menu: `打开配置页面` (open config page) / `打开 Web 对话` (open Web chat) / `退出 XiaoBot` (exit); left double-click opens the config page |
| Desktop shortcut | `XiaoBot.lnk` on the desktop → target `C:\Tools\XiaoBot\xiaobot.exe`, arguments `-w 127.0.0.1:9997`, working directory `C:\Tools\XiaoBot`, icon `xiaobot.ico`; starts XiaoBot manually, and if it is already running just shows an "already running" message |
| Listen address | `127.0.0.1:9997` only (config page `http://127.0.0.1:9997/config`), never exposed to the internet |
| Version | XiaoBot 1.34 + patches in this repo (6 files changed under `src/xiaobot-1.34` plus new `tray/` and `platform/`, see `patches/`) |
| Build | Go 1.27.5 windows/amd64 (`go.mod` says `go 1.24.0`), `go build -ldflags "-s -w -H=windowsgui" -o xiaobot.exe .\cmd\xiaobot.go`, output ≈ 24 MB |
| LLM | DeepSeek official API, `model = deepseek-flash` (V4.1-Flash), `openai_backend = https://api.deepseek.com/v1` |
| Run mode | Default polling mode (do **not** use `-t` or `mac_monitor.sh`) |
| System prompt | Toddler-companion persona, see [`config/prompt-baby.txt`](config/prompt-baby.txt) |

---

## 2. How it works

1. The speaker keeps its stock firmware; the wake word is still "小爱同学", ASR and XiaoAi's own answers come from Xiaomi Cloud.
2. XiaoBot polls Xiaomi Cloud conversation records about once per second. A new query is routed in two ways:
   - **Music / playback control** (`isNativeMusicControl`) → pass through; XiaoBot does not interrupt or take over, XiaoAi answers and executes natively;
   - **Everything else** → send the native MIoT action "停止播放" (`siid=5, aiid=4`, silent) to cut off XiaoAi's current reply or queued media, call DeepSeek, then speak the answer through MIoT TTS (`siid=5, aiid=3`) in the speaker's own voice; XiaoBot waits for the estimated duration `seconds × 1.15 + 1s`.
3. For AI answers the program **never sends `PlayerPause` / mute-loop**; it relies solely on the one-shot "停止播放" command (see below for the reasons).

```
User: "小爱同学，兔子喜欢吃什么"
  → Xiaomi Cloud ASR
  → XiaoBot polls the record
  → Not music control → hand to the LLM
  → MIoT 5-4 "停止播放" (interrupts XiaoAi's native reply, no voice response)
  → DeepSeek generates the answer (system prompt = toddler persona)
  → MIoT 5-3 TTS speaks it
  → Polling ignores the "停止播放" record (no answers) so it is not treated as a new question
```

**Startup / background flow** (`cmd/xiaobot.go` + `platform/` + `tray/`):

```
Task Scheduler / desktop shortcut / double-click exe
  → If started with the default config.json and it is not in the current directory, chdir to the exe directory
  → Redirect stdout → run.log and stderr → run.err.log (append; use -console to keep console output)
  → Named mutex Local\XiaoBot_SingleInstance: if an instance already exists, show a prompt and exit
  → Start Web server (127.0.0.1:9997) → load .mi.token (always next to the exe) → reuse serviceToken, skip account login
  → Init devices → create a hidden window on a dedicated thread and add the tray icon via Shell_NotifyIcon (embedded xiaobot.ico)
  → Message loop: right-click menu / double-click / re-add icon after Explorer restarts;
    "退出 XiaoBot" → stop Web server, save botdata, remove tray icon, exit process
```

---

## 3. Changes vs. stock 1.34 and special settings (important)

### 3.1 MIoT UA patch (`miservice/io.go`)

Stock 1.34 sends an old iOS client UA to `api.io.mi.com`; the cloud rejects it with **`code -127 client withdraw`**, so TTS commands are never delivered. The patch uses an Android client UA that is still accepted, with the device `deviceId` embedded dynamically:

```
Android-7.1.1-1.0.0-ONEPLUS A3010-136-<deviceId> APP/xiaomi.smarthome APPV/62830
```

`prepareData` also sets `cookies["PassportDeviceId"] = token.DeviceId`.

### 3.2 Conversation routing: native only for music control, everything else to the LLM (`xiaotalk.go`)

- New `isNativeMusicControl(query)` with three layers:
  1. **Questions win for the LLM first**: if the query contains 请问 / 为什么 / 怎么 / 如何 / 什么 / 啥 / 哪个 / 哪里 / 谁 / 多少 / 吗 / 呢 / 能不能 / 是不是 / 要不要 / 介绍 / 解释 / 区别 / 原因 / 原理 / 翻译 / 帮我写 (why, how, what, which, where, who, how many, "is it…", "can you…", explain, translate, write for me, …), it goes to the LLM even if music words appear (so "为什么播放不了音乐" is not swallowed by XiaoAi).
  2. **Very short commands & English**: 停 / 停吧 / 暂停 / 继续 / 播放 / 放 / 唱 / 换 / 切 / 重播 / 大声 / 小声 / 闭嘴 / 安静 / 静音; `stop / pause / resume / next / previous / prev / skip / shut up / mute / volume / play / music`.
  3. **Grouped control phrases**: play/pause/resume/replay; stop-song and emotional variants (不要放了、别吵了、闭嘴、住嘴、住口、别说了、吵死了、安静点、关了、关了吧、不听了、退出音乐…); next track & play modes (下一首、单曲循环、随机播放、歌单…); favorite / lyrics / download; volume (大声点、调大、调小、静音…); song-request patterns (点歌、听歌、唱歌、打开音乐…); sources & genres (喜马拉雅、QQ 音乐、酷狗、网易云、咪咕、酷我、电台、听书、相声、儿歌、白噪音、轻音乐、摇滚、民谣、爵士、古典、流行…).
  - "想听 / 我要听 / 给我唱" only count as song requests if they contain 歌/曲, or are ≤ 9 characters without 建议/意见/看法/想法/你的 — so "我想听听你的建议" goes to the LLM.
- Removed the stock rule that required `keyword` (请问 / 问一下) as a gate for AI: everything except music control is answered by the LLM. `keyword` remains in the config for compatibility but is no longer used as a gate.
- A music-control query returns immediately at the entry of `handleConversation`: no "停止播放" is sent, XiaoAi behaves 100% natively.

### 3.3 AI answers never send `PlayerPause` (`xiaotalk.go` / `xiaobot.go`)

This is where most of the debugging time went, and it is the most important lesson in this repo:

- Stock 1.34 starts a "mute loop" during playback that sends `player_play_operation pause` every 250 ms. Measurements showed two fatal side effects:
  1. **A late `pause` (slow network) suspends the just-issued MIoT TTS** → the user hears XiaoAi say half a sentence and then nothing, or no answer at all;
  2. **Interrupting TTS lets XiaoAi's native skill continue with its next step** → "tell me a story" pulls the queued Himalaya audio, causing overlapping speech / inserted audio;
  3. In addition, MIoT TTS and native media **share the same player**; `pause` only pauses native content rather than cancelling it, so native audio resumes when the mute is released.
- Measurements confirmed: **TTS finishing naturally never resumes a paused Himalaya queue**, so the final design is:
  - When an LLM is configured, no answer ever **starts the mute loop or sends `PlayerPause`** (only the legacy mode without an LLM keeps the old behaviour);
  - New `cancelNativeMedia()`: sends only the MIoT native command "停止播放" (`siid=5, aiid=4`, no voice response) and waits about 1.2 s; every AI question calls it before answering;
  - If the native answer contains `type: AUDIO` (e.g. the Himalaya list triggered by "tell a story"), `hasMediaAnswer()` is true: the XiaoAi intro is not treated as the answer (otherwise the LLM repeats "好呀，小白兔的故事｜睡前故事…来咯"), the LLM answers on its own, and after TTS finishes "停止播放" is sent **one more time** to clear native audio that started once the TTS released the audio channel;
  - `miTTS(message, waitForFinish, keepPlayer...)` gains a variadic parameter: media/AI paths pass `keepPlayer=true` to skip both the leading `activeSpeakerVoice` / 300 ms / `stopSpeaker` and the trailing three `stopSpeaker` calls;
  - Wait duration fixed: `calculateTtsElapse` returns a `time.Duration` whose numeric value is actually in **seconds**; the wait is now `float64(calculateTtsElapse(value)) * 1.15 + 1.0` seconds, with "estimated / actual wait" logged, avoiding truncated tails or excessively long waits.
- `pollLatestAsk` ignores records with `query == "停止播放"` and no `answers`, so the stop command's own record is not treated as a new question (earlier logs showed the AI answering "好的，已经停止播放").
- With an LLM configured, the LLM answer is **always** spoken: native playback has already been stopped, so suppressing the AI answer because "native answer looks valid" would leave both sides silent.
- The `thinking` filler words are no longer used (filler and body are two MIoT TTS messages ~0.18 s apart that cut each other off, truncating the body), hence `thinking = []`.

### 3.4 Key `config.json` fields (full sanitized template in `config/config.example.json`)

| Field | Value | Why |
|---|---|---|
| `hardware` | `"L05B"` | Device model |
| `mi_did` | your speaker DID | Speaker DID from the Mi Home device list |
| `account` / `password` | your Xiaomi account | Stored **in plain text**; protect the directory ACL, never commit |
| `bot` | `"deepseek-flash"` | DeepSeek V4.1-Flash model name |
| `openai_backend` | `"https://api.deepseek.com/v1"` | OpenAI-compatible endpoint |
| `openai_key` | your DeepSeek API key | Plain text; prefer a dedicated, rate-limited key, never commit |
| `gpt_options` | `{"thinking":{"type":"disabled"},"max_tokens":512,"temperature":0.7}` | Disable thinking mode, cap output, conversational randomness |
| `thinking` | `[]` | Empty array: no filler TTS that would fight with the real answer |
| `keyword` | `["请问","问一下"]` | Legacy trigger words, no longer a gate, kept for compatibility |
| `change_prompt_keyword` | `["更改AI人设"]` | Say "更改AI人设：…" to change the persona at runtime |
| `start_conversation` / `end_conversation` | `["开始AI对话"]` / `["结束AI对话"]` | Multi-turn conversation control phrases |
| `prompt` | toddler-companion persona | See `config/prompt-baby.txt` |
| `mute_xiaoai` | `false` | Keep XiaoAi's native replies (music control relies on them; also avoids swallowing the wake word) |
| `use_command` | `true` | Speak via the MIoT TTS command (Mina `text_to_speech` returns success on L05B but stays silent) |
| `stream` | `false` | No streaming; L05B cannot report playback state and streamed chunks cut each other off |
| `verbose` | `false` | No debug logging |

> When loading `prompt`, the program appends: "以下请只回答文字不要带链接，回答内容尽量精明简短，不要超过100字" (answer in text only, no links, concise, ≤ 100 characters), which matches the short-answer persona.

### 3.5 Xiaomi account login: special handling (very important)

- Logging in to a Mainland China account from an overseas IP triggers a security check: the login endpoint returns `code=0` but an empty `location` and `securityStatus=16`; stock `secureUrl()` then builds `&clientSign=...` without a scheme, producing `unsupported protocol scheme ""` and a panic. SMS verification also fails because 1.34 generates a random `deviceId` on every run.
- The workable approach:
  1. Complete Xiaomi login (including SMS / security check) in a browser;
  2. Put the browser's `passToken` into `C:\Tools\XiaoBot\.mi.token` (JSON with `device_id`, `user_id`, `pass_token`, and `sids.micoapi` / `sids.xiaomiio` entries containing `ssecurity` and `service_token`; the program exchanges/refreshes `service_token` automatically);
  3. Write a fixed 16-character `.device_id` so random device IDs do not invalidate the login check.
- Protect `.mi.token`, `.device_id` and `config.json` with `icacls` (current user / Administrators / SYSTEM only) and **never commit them**.
- **Token reuse (patch in `miservice/account.go`)**: stock 1.34 calls `account.Login(MicoApi)` on every start, which runs `serviceLogin` again. Starting the program repeatedly from an overseas IP triggers risk control (`securityStatus=16`, empty `location`), which showed up as intermittent startup panics. The patch loads `.mi.token` first and, if the requested `sid` already has a non-empty `service_token` / `ssecurity`, returns immediately without contacting the login endpoint. When a token really expires, `Request()` still clears the token and goes through the normal re-login flow.
- **Fixed token path (`config.go`)**: `TokenPath` now defaults to `filepath.Join(GetExecutableDir(), ".mi.token")` instead of `$HOME/.mi.token`. The stock default depended on the `HOME` environment variable, so different launch contexts (Task Scheduler / Explorer / terminal) could resolve to different files and fail to find the login state. Now the `.mi.token` next to the exe is always used.

### 3.6 Prompt (voice companion for a 3.5-year-old)

Full text in [`config/prompt-baby.txt`](config/prompt-baby.txt). Key points:

- Gentle, warm, face-to-face spoken tone; always Chinese, short simple sentences; no jargon, no written style, no adult lecturing;
- Ordinary questions: one or two sentences, **≤ 40 characters**; no bullet lists, no long explanations, no big principles;
- No Markdown, brackets, URLs, emoji or complex numbers — it must sound natural when read aloud;
- Stories: warm, simple, with a good ending, ~100 characters, short sentences, animal protagonists welcome;
- If it did not hear clearly or does not know: gently ask back or say it does not know; never make things up;
- Default setting is Singapore; for dangerous or scary topics, first tell the child to find mom or dad;
- Never claim to have actually turned on lights or switched off the air conditioner.

### 3.7 Background running, tray icon and single instance (`cmd/xiaobot.go`, `tray/`, `platform/`)

- **No black cmd window**: built with `-ldflags "-s -w -H=windowsgui"` (PE subsystem = 2, GUI). Task Scheduler executes `xiaobot.exe` directly instead of wrapping it in `cmd.exe /c ... >> run.log`, so nothing flashes at logon.
- **Log redirection**: a GUI-subsystem process has no console. `platform.RedirectOutputToFiles()` points `os.Stdout` / `os.Stderr` at `run.log` / `run.err.log` in the program directory (append mode) and calls `SetStdHandle` so Go runtime panic stacks also land in `run.err.log`. Pass `-console` to print to the console instead (debugging).
- **Working directory fallback**: when started with the default `config.json` and the current directory does not contain it while the exe directory does, the program `Chdir`s to the exe directory. Task Scheduler, shortcuts and double-clicks all find the config, token and logs.
- **Tray icon (pure Win32 syscalls, no third-party dependency)**:
  - On a dedicated goroutine (`LockOSThread`), create a hidden top-level window and add the icon with `Shell_NotifyIconW(NIM_ADD)`. The icon is `go:embed`-ed from `tray/xiaobot.ico`, a multi-size PNG-compressed ICO (16/20/24/32/40/48/64/128/256, blue rounded square with a friendly smile), loaded via `CreateIconFromResourceEx` with a fallback to the stock application icon;
  - Left **double-click** opens the config page; **right-click** pops up: `打开配置页面` (open config page), `打开 Web 对话` (open Web chat), separator, `退出 XiaoBot` (exit). Pages open with `ShellExecuteW` directly in the default browser (no `cmd /c start` console flash);
  - "退出 XiaoBot" → `DestroyWindow` ends the message loop → tray icon removed → `gracefulExit(0)`: shut down the Web server, save `botdata.storage`, close logs, `os.Exit(0)`;
  - Handles the `TaskbarCreated` broadcast so the icon is re-added after explorer.exe restarts; if Explorer is not ready yet at early logon, adding is retried every 2 s.
- **Single instance**: `CreateMutexW("Local\\XiaoBot_SingleInstance")` at startup. If the mutex already exists, the second process logs, shows a `MessageBox` ("XiaoBot 已在后台运行，请在任务栏右下角的托盘区查看图标（右键可退出）。") and exits — so double-clicking the desktop shortcut while auto-start is already running cannot create a duplicate poller or port conflict.
- **Desktop shortcut**: target `C:\Tools\XiaoBot\xiaobot.exe`, arguments `-w 127.0.0.1:9997`, working directory `C:\Tools\XiaoBot`, icon `C:\Tools\XiaoBot\xiaobot.ico` (copy `src/xiaobot-1.34/tray/xiaobot.ico` next to the exe during install).

### 3.8 Non-Windows compatibility

`tray/tray_other.go` and `platform/platform_other.go` are `!windows` stubs (no tray, no redirection, no single-instance mutex), so Linux/macOS cross-compilation still works. `-H=windowsgui` only affects Windows builds.

---

## 4. Build and deployment

```powershell
# 1) Clone this repo, enter the source directory (go.mod replaces ninego with ../ninego)
cd src\xiaobot-1.34
# Background build (no console window) + tray + single instance; -H=windowsgui is required on Windows
go build -ldflags "-s -w -H=windowsgui" -o xiaobot.exe .\cmd\xiaobot.go
```

1. Create `C:\Tools\XiaoBot`, copy the built `xiaobot.exe` there and copy `src\xiaobot-1.34\tray\xiaobot.ico` to `C:\Tools\XiaoBot\xiaobot.ico` (used by the desktop shortcut; the tray icon is already embedded in the exe). Copy `config/config.example.json` to `C:\Tools\XiaoBot\config.json` and fill in `account`, `password`, `mi_did`, `openai_key` (or fill them later on the config page).
2. Start: run `C:\Tools\XiaoBot\xiaobot.exe -w 127.0.0.1:9997`. No console appears; the program goes to the background and a blue smiley icon shows up in the notification area (hidden behind `^` in Windows 11 by default). Open `http://127.0.0.1:9997/config` to check settings; logs are `run.log` / `run.err.log`.
3. If the first login hits `securityStatus=16` / `unsupported protocol scheme ""`, seed `.mi.token` and `.device_id` as described in "Xiaomi account login: special handling". Later starts reuse the `serviceToken` in `.mi.token` and no longer call the login endpoint.
4. Auto-start + desktop shortcut (Task Scheduler example; or simply run [`scripts/install_startup.ps1`](scripts/install_startup.ps1)):

```powershell
$action = New-ScheduledTaskAction -Execute 'C:\Tools\XiaoBot\xiaobot.exe' `
  -Argument '-w 127.0.0.1:9997' `
  -WorkingDirectory 'C:\Tools\XiaoBot'
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew `
  -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit ([TimeSpan]::Zero)
Register-ScheduledTask -TaskName XiaoBot -Action $action -Trigger $trigger -Settings $settings -Force

# Desktop shortcut (XiaoBot.lnk)
$ws = New-Object -ComObject WScript.Shell
$lnk = $ws.CreateShortcut((Join-Path ([Environment]::GetFolderPath('Desktop')) 'XiaoBot.lnk'))
$lnk.TargetPath = 'C:\Tools\XiaoBot\xiaobot.exe'
$lnk.Arguments = '-w 127.0.0.1:9997'
$lnk.WorkingDirectory = 'C:\Tools\XiaoBot'
$lnk.IconLocation = 'C:\Tools\XiaoBot\xiaobot.ico,0'
$lnk.Description = 'XiaoBot - Xiaomi L05B speaker AI assistant (background, tray icon, right-click to exit)'
$lnk.Save()
```

> When upgrading from the old `cmd.exe /c ... >> run.log` wrapper task, run `Set-ScheduledTask -TaskName XiaoBot -Action $action` once so the task launches the exe directly; the program writes logs itself.

5. Diagnostic scripts under `scripts/` read `.mi.token` and `config.json` from `XIAOBOT_HOME` (default `C:/Tools/XiaoBot`); the device ID is fetched from `device_list` or can be set with `XIAOBOT_DEVICE_ID` — nothing is hard-coded:

```powershell
$env:XIAOBOT_HOME = 'C:\Tools\XiaoBot'
python scripts\player_probe.py status      # speaker player status (read-only)
python scripts\check_online.py             # cloud online status (read-only)
python scripts\mi_action_probe.py list     # recent conversation records (read-only)
python scripts\mi_action_probe.py action "停止播放"   # send MIoT native command (touches the speaker)
```

---

## 5. Acceptance results (A–K plus background/tray/shortcut)

| Item | What | Result | Evidence |
|---|---|---|---|
| A | Web Chat / `/chat` text Q&A | Pass | DeepSeek replies in ~0.7 s (background build retest: 0.6 s) |
| B | L05B TTS clear and complete | Pass | Short answers and long stories verified many times |
| C | Voice trigger + AI TTS | Pass | "天空为什么是蓝色": single MIoT TTS `code 0`, played to the end |
| D | Voice Q&A (dinosaurs) | Pass | Confirmed by the user |
| E | Storytelling (long answer + media skill) | Pass | 87-character story played naturally to the end, no overlap, no Himalaya audio (final design) |
| F | Stock light commands | Skipped at user's request | User: "F 我用不到，不测了" (not needed, skip) |
| G | Song request (music playback) | Pass | User confirmed song requests work |
| H | Stock features / Mi Home app | Pass | User confirmed Mi Home works |
| I | Bluetooth gateway child devices | Pass | Devices online / normal in Mi Home |
| J | Gateway stays online while XiaoBot is stopped | Pass | `presence='online'` in the cloud while `xiaobot.exe` was stopped twice (0 processes) |
| K | Auto-start at logon | Pass | Started automatically after a system reboot; repeated task restarts all came up |
| L | Background running (no cmd window) | Pass | New exe PE subsystem = 2 (GUI); task launches the exe directly; `MainWindowHandle=0`; no `cmd.exe` wrapper; logs appended to `run.log` |
| M | Tray icon + tray-menu exit | Pass | Log: "托盘: 已加载内嵌图标 / 托盘图标已添加"; `Shell_NotifyIconGetRect` returns a valid rect for the tray window; triggering the exit command ends the process gracefully (log: `托盘菜单: 用户选择退出 XiaoBot` → `正在退出 XiaoBot ...` → `shutdown web server.`), tray window destroyed, port released |
| N | Desktop shortcut start | Pass | `Desktop\XiaoBot.lnk` points to `xiaobot.exe -w 127.0.0.1:9997` with correct working directory and icon; launching through it starts the process, adds the tray icon, `/config` 200, `/chat` answers normally |
| O | Single instance | Pass | Launching a second copy while running pops up the "XiaoBot 已在后台运行…" message box (`#32770`, title XiaoBot); after dismissing, the second process exits with code 0 and the first is unaffected |
| P | Token reuse and startup speed | Pass | With `micoapi` / `xiaomiio` service tokens in `.mi.token`, `serviceLogin` is skipped; startup completes in ~0.5–0.8 s (previously 1.4 s per login and occasionally failed due to risk control) |

> Note: item M's exit path was triggered by posting the same command the menu item sends to the hidden tray window (it enters the same `handleCommand` as clicking "退出 XiaoBot"); no real mouse click was injected. The menu itself is a standard Win32 `TrackPopupMenuEx` and can be verified by right-clicking the icon on the desktop.

---

## 6. Usage notes

1. **Wake word and speaking**: say "小爱同学", wait for its reply, then say the whole sentence in one breath without pausing; long sentences may be cut by ASR into a half sentence (e.g. "请问给我讲个"), which leads to an off-topic answer.
2. **Music control stays native**: song requests, play, pause, resume, next, volume, 闭嘴/安静/别吵了 etc. are never taken over by the LLM. If a colloquial phrase is misrouted, extend the word lists in `isNativeMusicControl()`.
3. **Fixed rhythm of AI answers**: for media/normal questions XiaoAi may say half a sentence ("好啊，小兔子…"), which is then interrupted by "停止播放"; after 1–3 quiet seconds the DeepSeek answer plays. This is normal for polling mode, not a fault.
4. **Do not use `-t` or `mac_monitor.sh`**: this deployment uses default polling only; no ARP spoofing, traffic interception, Xiaomi Cloud blocking or router changes.
5. **Player pause semantics**: never send `pause` to a speaking speaker in any automated flow; it cuts TTS and lets native skills resume Himalaya. After a native "story" a paused old playlist may remain in the player (Xiaomi player behaviour); it does not affect later use and never plays by itself.
6. **Network jitter**: TLS handshakes to Xiaomi Cloud occasionally time out (2–13 s), delaying one poll/command; retries recover. If nothing responds for a long time, check `run.err.log` and `run.log`.
7. **Privacy**: voice is recognised by Xiaomi Cloud and stored in the account's conversation history; question text (and in some cases XiaoAi's own answer text) is sent to DeepSeek. `config.json` stores the Xiaomi password and API key in plain text and `.mi.token` holds the login state — protect them and back them up safely. Prefer a dedicated, rate-limited DeepSeek key and rotate the Xiaomi password / API key regularly (immediately if leaked).
8. **Never expose the service**: the config page listens on `127.0.0.1:9997` only; do not port-forward or reverse-proxy it. Never commit the real `config.json`, `.mi.token`, `.device_id`, logs or cookies.
9. **L05B only**: `siid=5` `aiid=3` (TTS), `aiid=4` ("停止播放" action) and the "story triggers Himalaya" behaviour were measured on L05B; other models may use different MIoT IDs and need re-verification.
10. **Scope of changes**: after changing Go sources, rebuild and replace `xiaobot.exe`. To roll back, stop the process, overwrite the exe with the old one and restart the scheduled task.
11. **Tray and exit**: after start, a blue smiley icon appears in the notification area (in Windows 11 it sits in the `^` hidden-icons overflow by default; drag it to the taskbar to pin it). Right-click → `退出 XiaoBot` exits gracefully (stops Web server, saves state, removes icon). Left double-click or right-click → open config/chat page opens the default browser. The icon depends on explorer.exe; the program re-adds it if Explorer restarts.
12. **Logs and debugging**: the background build has no console; banner, logs and panic stacks are appended to `C:\Tools\XiaoBot\run.log` and `run.err.log`. Check those first when troubleshooting. Add `-console` to print to the console instead (whether the terminal is visible depends on the launcher; GUI apps do not attach a new console).
13. **Launching twice**: double-clicking the desktop shortcut while auto-start is already running only shows the "already running in the background" prompt and exits; no second process is created (mutex `Local\XiaoBot_SingleInstance`, per logon session).
14. **Service-token reuse**: restarts reuse the `serviceToken` in `.mi.token` instead of hitting the login endpoint, which is faster and avoids the overseas-IP risk control (`securityStatus=16`). If a token really expires, the next request tries to log in again; if risk control blocks that, seed `.mi.token` again as described in "Xiaomi account login: special handling" and restart.

---

## 7. Known limitations

- Polling (~1 s) plus interrupting native playback leaves a 1–3 s gap before the AI speaks, and XiaoAi often says half a sentence first.
- ASR is sensitive to long sentences / pauses; sometimes only half a sentence is recognised.
- After a media answer finishes, one more "停止播放" is sent; on a slow network it may arrive late (it is silent, no voice response).
- Verified only on Windows 11 + L05B; Linux/systemd instructions come from the original docs and were not tested here.
- The diagnostic scripts read `.mi.token`; use them only on your own machine, not in untrusted environments.
- In Windows 11 the tray icon lands in the hidden-icons overflow by default (system behaviour for newly registered icons). It still works; enable it in Taskbar settings or drag it onto the taskbar to keep it visible.
- The tray icon is a self-drawn generic blue smiley, not an official logo. No Windows resource icon is embedded into the exe (Explorer shows the default program icon); the desktop shortcut shows the custom icon via `xiaobot.ico`.
- The tray menu only has open config / open chat / exit — no restart, view logs, etc. `-console` is for debugging only.
- The single-instance mutex uses the `Local\` namespace: it works within one logon session; different Windows users/sessions can each run an instance.

---

## 8. Repository layout

```
.
├── README.md                          # Chinese main documentation
├── README.en.md                       # This English README (backup option)
├── .gitignore
├── config/
│   ├── config.example.json            # Sanitized config template (empty credentials)
│   └── prompt-baby.txt                # Toddler-companion system prompt
├── docs/
│   └── DEPLOYMENT_NOTES.md            # Full sanitized deployment notes (pitfalls, timeline, acceptance)
├── patches/
│   ├── 00-xiaobot-1.34-L05B-DeepSeek-full.diff   # Full patch vs upstream 1.34 (incl. tray/background/token reuse, --binary)
│   ├── patch_ua_miot.diff                        # Patch 1: MIoT Android UA (archive)
│   └── patch_ua_miot_tts_guard.diff              # Early TTS/mute guard patch (archive)
├── scripts/                           # Read-only probes + installer (sanitized, no hard-coded IDs)
│   ├── install_startup.ps1            # Register logon task + create desktop shortcut
│   ├── check_online.py                # Cloud online status
│   ├── conv_probe.py                  # Recent conversation record structure
│   ├── mi_action_probe.py             # Send MIoT native command (5-4) / read records
│   ├── miot_probe.py                  # MIoT TTS / action / prop probe
│   ├── mina_probe.py                  # Mina device list / text_to_speech
│   ├── player_probe.py                # Player status / operation (ubus)
│   ├── probe_xiaomi_login.py          # Read-only Xiaomi login diagnostics
│   └── tts_resume_probe.py            # TTS vs. paused-queue interaction probe
└── src/
    ├── ninego/                        # Upstream ninego dependency (go.mod replace)
    └── xiaobot-1.34/                  # XiaoBot 1.34 + patches in this repo
        ├── cmd/xiaobot.go             # Entry: workdir, log redirect, single instance, tray start, graceful exit
        ├── platform/                  # Background-run platform helpers (Windows impl + stubs)
        ├── tray/                      # Tray icon & right-click menu (pure Win32 syscalls) + embedded xiaobot.ico
        └── ...                        # Remaining upstream sources (with routing/UA/token patches)
```

---

## 9. Redaction statement

The original deployment data has been redacted:

- **Not included**: the real `config.json` (Xiaomi account password, `mi_did`, DeepSeek API key), `.mi.token` (passToken / serviceToken / userId / device_id), `.device_id`, browser cookies, verification links, runtime logs, built exe files, backup binaries, probe outputs under `output/`;
- **Placeholders**: `mi_did`, device `deviceID`, Xiaomi account ID, public IP, Windows user name and host name that appeared in deployment records are replaced with `<...已脱敏>` (redacted);
- **De-hard-coded scripts**: Python scripts no longer contain hard-coded device UUIDs or absolute token paths; they use `XIAOBOT_HOME` plus the device ID from `device_list` (or `XIAOBOT_DEVICE_ID`). `install_startup.ps1` only uses `$env`, `[Environment]::GetFolderPath('Desktop')` and parameterized install directory / listen address — no personal user name or host name. `tray/xiaobot.ico` is a newly drawn generic icon with no personal or brand assets;
- `config/config.example.json` has empty strings for `account`, `password`, `mi_did`, `openai_key`; `src/xiaobot-1.34/config.json` is the empty upstream template;
- A full-repo scan confirms no real account / password / key / device ID / token / personal IP remains. `docs/DEPLOYMENT_NOTES.md` is a working record; statuses such as "pending / blocked" in early chapters are superseded by the final acceptance results.

---

## 10. Upstream, license and disclaimer

- Upstream: [`axcom/xiaobot`](https://github.com/axcom/xiaobot) (Apache License 2.0, see `src/xiaobot-1.34/LICENSE`), a Go implementation inspired by `longbai/xiaobot` and `yihong0618/xiaogpt`; dependency [`axcom/ninego`](https://github.com/axcom/ninego) (see `src/ninego/LICENSE`).
- Patches and scripts in this repo come from personal deployment debugging, shared for personal use and reference only, with no warranty. Using Xiaomi / DeepSeek services is subject to their respective terms; account risk and costs are your own.
- This project is not affiliated with Xiaomi or DeepSeek.
