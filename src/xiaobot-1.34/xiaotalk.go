package xiaobot

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ninego/log"
	"xiaobot/jarvis"
	"xiaobot/jsengine"

	"github.com/texttheater/golang-levenshtein/levenshtein"
)

// 常量定义集中管理
const (
	maxttsWord = 256 //每段播放最大字数
)

type MiTalk struct {
	config *Config
	Box    *XiaoMi
	Bot    *MiBot

	InConversation   bool
	LastDelaySeconds int64 //末次TTS输出文字时长(用于monitor触发时判断是否立即静音)

	ChatDontTTS  int                 //0=非chat模式 1=chat不播放 -1=chat要播放
	StreamWriter http.ResponseWriter //chat模式下的流式输出

	stopchannel *Channel //用于优雅退出
}

func NewMiTalk(config *Config) *MiTalk {
	return &MiTalk{
		config:           config,
		InConversation:   false,
		LastDelaySeconds: 0, // 末次TTS输出文字时长(s秒)
		ChatDontTTS:      0,
		stopchannel:      NewChannel(),
	}
}

func (mt *MiTalk) terminated() bool {
	return mt.stopchannel.IsClosed()
}

func (mt *MiTalk) Terminate() {
	mt.stopchannel.Close() // 其内已有判断是否closed
}

func queryIn(q string, keywords []string) bool {
	if len(keywords) == 0 {
		return false
	}
	for _, k := range keywords {
		if strings.HasPrefix(q, k) {
			return true
		}
	}
	return false
}

func (mt *MiTalk) needAskJarvis(query string) bool {
	return (mt.InConversation && !strings.HasPrefix(query, WakeupKeyword)) || queryIn(query, mt.config.Keywords)
}

func (mt *MiTalk) needChangePrompt(query string) bool {
	return queryIn(query, mt.config.ChangePromptKeywords)
}

func (mt *MiTalk) changePrompt(newPrompt string) {
	for _, kw := range mt.config.ChangePromptKeywords {
		newPrompt = strings.TrimPrefix(newPrompt, kw)
	}
	newPrompt = strings.TrimSpace(newPrompt)
	if newPrompt == "" {
		return
	}

	log.Printf("Prompt changed from %q to %q\n", mt.config.Prompt, newPrompt)
	mt.config.Prompt = newPrompt
	mt.Bot.assistant.SetPrompt(newPrompt)
}

func (mt *MiTalk) askJarvis(query, answer string, chatStream bool) (string, string, error) {
	cancel := false
	go func() {
		select {
		case <-mt.stopchannel.C:
			cancel = true
		}
	}()

	if !chatStream {
		rets, err := mt.Bot.assistant.Ask(query, answer)
		if cancel {
			return "", "", nil //errors.New("cancel")
		}
		return rets, "", err
	}

	//流式返回
	strtts := "" //全部已经播放的串
	stream, err := mt.Bot.assistant.AskStream(query, answer)
	if err != nil {
		return "", strtts, err
	}
	defer stream.Close()

	if cancel {
		return "", strtts, nil //errors.New("cancel")
	}

	message := "" //尚未TTS播放的串
	mutex := &sync.Mutex{}
	ch := make(chan bool)

	runing := true
	if mt.ChatDontTTS != 1 { //chat模式1为不发音
		go func() {
			defer func() { ch <- true }()
			for {
				if mt.terminated() {
					break
				}
				if !runing && utf8.RuneCountInString(message) <= maxttsWord {
					break
				}
				if message == "" {
					continue
				}
				if i := possentence(message); i > -1 {
					str := substr(message, 0, i+1)
					n := utf8.RuneCountInString(str)
					if mt.Bot.speaker.Status() != 0 { //mt.loopStopSpeaker() {
						if n > 13 || []rune(str)[n-1] <= 13 { //长度>13或是回车
							mt.Bot.activeSpeakerVoice(0)
						} else {
							continue
						}
					}
					mutex.Lock()
					delstr(&message, 0, i+1)
					mutex.Unlock()
					strtts += str
					if strings.TrimSpace(str) != "" {
						mt.miTTS(str, true)
					}
				}
			}
		}()
	}

	log.Printf("-Ai-的回答: ")
	for {
		if cancel {
			break
		}
		receivedResponse, streamErr := stream.Recv()
		if streamErr != nil {
			err = streamErr
			break
		}
		if len(receivedResponse.Choices) > 0 {
			str := receivedResponse.Choices[0].Delta.Content
			mutex.Lock()
			message += str
			mutex.Unlock()
			fmt.Print(str) //连续输出
			if mt.ChatDontTTS != 0 && mt.StreamWriter != nil {
				// 按SSE格式发送数据
				fmt.Fprint(mt.StreamWriter, str) //fmt.Fprintf(w, "data: %s\n\n", chunk)
				// 刷新缓冲区，确保数据被立即发送
				if flusher, ok := mt.StreamWriter.(http.Flusher); ok {
					flusher.Flush()
				} else {
					http.Error(mt.StreamWriter, "Streaming not supported", http.StatusInternalServerError)
					return message, strtts, fmt.Errorf("Streaming not supported %v", http.StatusInternalServerError)
				}
			}
		}
	}
	if mt.ChatDontTTS != 0 {
		// 发送结束标记
		fmt.Fprintf(mt.StreamWriter, "data: [DONE]\n\n")
		if flusher, ok := mt.StreamWriter.(http.Flusher); ok {
			flusher.Flush()
		}
	}
	if mt.ChatDontTTS != 1 { //chat模式1为不发音
		runing = false
		<-ch //等待播放完毕
	}
	return message, strtts, err

}

// sleep 带取消功能的睡眠
func (mt *MiTalk) sleep(seconds float64) bool {
	if seconds <= 0 {
		return true
	}

	duration := time.Duration(seconds * float64(time.Second))
	select {
	case <-mt.stopchannel.C:
		return false
	case <-time.After(duration):
		return true
	}
}

// miTTS 文本转语音，优化分片处理
// 播放期间是否操作播放器暂停（默认 true）。
// 媒体技能路径传 false：不发送任何 PlayerPause。实测 pause 有两个副作用：
// 1) 网络慢时会晚到，把刚发出的 TTS 立刻暂停（表现为完全无声）；
// 2) 打断 TTS 后原生技能继续下一步，把队列里的喜马拉雅音频放出来。
// 而 TTS 自然播完不会让被暂停的原生队列恢复，所以最稳的做法是全程不碰 pause。
func (mt *MiTalk) miTTS(message string, waitForFinish bool, keepPlayer ...bool) error {
	touchPlayer := len(keepPlayer) == 0 || !keepPlayer[0]
	if mt.ChatDontTTS == 1 { // chat模式为不发音
		return nil
	}
	//return nil
	if mt.terminated() {
		return nil
	}
	message = strings.TrimSpace(message)
	if message == "" {
		return nil
	}
	mt.LastDelaySeconds = int64(calculateTtsElapse(message))
	mt.Bot.updateLatestAskTime()
	// 说明：MIoT TTS 与原生内容共用媒体播放器，静音循环（PlayerPause）会连带暂停我们的播报；
	// 因此发 TTS 前先解除循环，等一拍让循环里可能已在途的 pause 落地，再补一次 pause 后立刻发 TTS。
	// 原生已暂停的内容（待播 TTS/喜马拉雅音频）不会自行恢复。
	if touchPlayer {
		mt.Bot.activeSpeakerVoice(0)
		time.Sleep(300 * time.Millisecond)
		mt.Box.stopSpeaker()
	}
	var value string
	for message != "" {
		if utf8.RuneCountInString(message) > maxttsWord {
			if i := possentence(message); i > -1 {
				value = substr(message, 0, i+1)
				delstr(&message, 0, i+1)
			} else {
				value = substr(message, 0, maxttsWord)
				delstr(&message, 0, maxttsWord)
			}
		} else {
			value = message
			message = ""
		}

		if err := mt.Box.miTTS(value); err != nil {
			mt.Bot.activeSpeakerVoice(0)
			return fmt.Errorf("TTS命令执行失败: %w", err)
		}

		if waitForFinish || message != "" {
			statusPlaying, _ := mt.Box.speakerIsPlaying()
			//不支持查询状态的音箱走sleep延时(按文字长度计算延时的时间)
			if statusPlaying != 0 && statusPlaying != 1 {
				// 注意：calculateTtsElapse 返回的 Duration 数值是按“秒”使用的（原逻辑 mt.sleep(float64(elapse))）。
				// 估算偏紧会提前 stopSpeaker 截断尾音并让原生媒体接手，这里留 15% + 1s 余量。
				elapseSec := float64(calculateTtsElapse(value))
				waitSec := elapseSec*1.15 + 1.0
				log.Printf("AI播报等待: %d字 估算%.1fs 实际等待%.1fs", utf8.RuneCountInString(value), elapseSec, waitSec)
				mt.sleep(waitSec)
			}
			mt.Box.waitForTTSFinish()
		}
	}
	if touchPlayer {
		// 播报结束收尾：补几拍 stopSpeaker，防止原生媒体/播报在收尾时恢复（"讲故事"类喜马拉雅音频）。
		for i := 0; i < 3; i++ {
			mt.Box.stopSpeaker()
			time.Sleep(300 * time.Millisecond)
		}
	}
	return nil
}

func (mt *MiTalk) miPlay(url string, waitForFinish bool) error {
	if mt.terminated() {
		return nil
	}
	mt.Bot.activeSpeakerVoice(0)
	if err := mt.Box.miPlay(url); err != nil {
		log.Error(fmt.Sprintf("play url %v, Error: %v\n", url, err))
		return err
	}
	if waitForFinish {
		//mt.sleep(?)
		mt.Box.waitForTTSFinish()
	}
	return nil
}

// 播放小爱的回答
func (mt *MiTalk) playMiAnswer(record *Record, waitForFinish bool) {
	if mt.ChatDontTTS == 1 { // chat模式静音
		return
	}
	if mt.terminated() {
		return
	}
	mt.Bot.activeSpeakerVoice(0)
	for _, a := range record.Answers {
		switch a.Type {
		case "TTS", "LLM":
			if err := mt.miTTS(a.Tts.Text, waitForFinish); err != nil {
				log.Error("播放小爱TTS失败:", err)
			}
			/*case "AUDIO":
			for _, b := range a.Audio.AudioInfoList {
				if err := mt.miPlay(b.Title); err != nil {
					log.Error("播放小爱音频失败:", err)
				}
			}*/
		}
	}
}

// 处理对话控制命令（开始/结束对话）
func (mt *MiTalk) handleConversationControl(query string) bool {
	if mt.InConversation {
		if queryIn(query, mt.config.EndConversation) {
			log.Println("结束对话")
			mt.Box.stopSpeaker()
			log.Println("恢复bot人设")
			mt.changePrompt(mt.Bot.Prompt)
			mt.InConversation = false
			*mt.Bot.assistant.GetHistory() = nil
			return true
		}
		if query == WakeupKeyword {
			log.Println("唤醒词，跳过处理")
			return true
		}
	} else if queryIn(query, mt.config.StartConversation) {
		log.Println("开始对话")
		mt.Bot.startSpeakerMuteLoop()
		mt.InConversation = true
		*mt.Bot.assistant.GetHistory() = make([]jarvis.RoleContent, 0)
		return false
	}
	return false
}

// 处理提示词变更
func (mt *MiTalk) handlePromptChange(query string) {
	log.Debug("需要改变bot人设提示语：", query)
	mt.Box.stopSpeaker()
	if !mt.InConversation {
		mt.Bot.Prompt = query
	}
	mt.changePrompt(query)
	mt.miTTS("好的", true)
}

// 等待完整的回答
func (mt *MiTalk) waitForCompleteAnswer(query string, answer *string) error {
	if *answer != "" {
		return nil
	}

	step := 4              //defaultSleepStep
	maxRetries := 5 * step //maxWaitSeconds
	for i := 0; i < maxRetries; i++ {
		rec, err := mt.Box.getLatestAsk()
		if err != nil {
			return fmt.Errorf("获取最新回答失败: %w", err)
		}

		if len(rec.Records) > 0 && rec.Records[0].Query == query {
			if len(rec.Records[0].Answers) > 0 {
				*answer = mt.extractAnswers(&rec.Records[0])
				/**answer = ""
				for _, a := range rec.Records[0].Answers {
					*answer += a.Tts.Text
				}*/
				return nil
			}
		} else {
			return nil // 问题已变更，无需继续等待
		}

		if !mt.sleep(1.0 / float64(step)) {
			return nil
		}
	}

	*answer = "-"
	return nil
}

// hasMediaAnswer 判断小爱原生回答中是否包含音频/媒体类答案（如"讲故事"触发的喜马拉雅音频）
func hasMediaAnswer(record *Record) bool {
	for _, a := range record.Answers {
		if strings.EqualFold(a.Type, "AUDIO") {
			return true
		}
	}
	return false
}

// cancelNativeMedia 向音箱发送"停止播放"原生指令，取消小爱正在执行/待播的媒体技能
// （如"讲故事"触发的喜马拉雅音频与待播 TTS）。该指令无 TTS 应答；
// 其产生的 query="停止播放" 记录（无 answers）会在 pollLatestAsk 中被忽略。
func (mt *MiTalk) cancelNativeMedia() {
	log.Println("发送原生指令: 停止播放")
	if err := mt.Box.miAction("停止播放"); err != nil {
		log.Error("取消原生媒体失败:", err)
		return
	}
	// 给设备执行/清理媒体会话留出时间
	time.Sleep(1200 * time.Millisecond)
}

// 判断是否需要停止播放
func needStop(answer string) bool {
	if answer == "" || answer == "-" {
		return true
	}

	stopPhrases := []string{
		"被你问住了", "把我难住了", "被难住了", "我好像还不太知道",
		"我暂时还回答不上", "我暂时还不支持", "暂不支持",
		"我还在研究中", "我还在学习中", "要再学习", "要更努力学习",
		"换个方式再说一遍", "换个话题", "这个话题我不太擅长",
		"最新小爱音箱APP", "本设备暂不支持该功能", "绑定音乐账号",
	}

	for _, phrase := range stopPhrases {
		if strings.Contains(answer, phrase) {
			return true
		}
	}

	return false
}

// 提取回答内容
func (mt *MiTalk) extractAnswers(record *Record) string {
	var Answer string
	if len(record.Answers) != 0 {
		for _, a := range record.Answers {
			Answer += a.Tts.Text
		}
	}
	return Answer
}

func (mt *MiTalk) playThinking() {
	// 播放思考提示（此后loopStopSpeaker状态=False？）
	if mt.ChatDontTTS != 0 {
		return
	}

	// []string{"让我先想想", "让我想一下", "让我想一想"}
	n := len(mt.config.Thinkingwords)
	if n == 0 {
		return
	}
	rand.Seed(time.Now().UnixNano())
	i := rand.Intn(n + 2)
	if i >= n {
		i = 0
	}
	mithinking := mt.config.Thinkingwords[i]

	if mithinking != "" && mt.Bot.loopStopSpeaker() {
		//mt.wg.Add(1)
		go func() {
			//time.Sleep(time.Duration(0.6 * float64(time.Second)))
			if !mt.sleep(0.6) {
				return
			}
			if mt.Bot.loopStopSpeaker() && !mt.terminated() {
				// 后台播放（解除静音）
				mt.miTTS(mithinking, false)
				// 计算播计等待时长
				elapse := -1 - int(calculateTtsElapse(mithinking)) // mt.loopStopSpeaker(-1) 已播放think
				mt.Bot.loopStopSpeaker(elapse)
				//延时等待think播放完毕
				//time.Sleep((elapse + 1) * time.Second)
				for i := elapse; i < -1; i++ {
					if !mt.sleep(1) {
						return
					}
					if mt.Bot.speaker.Status() == i {
						mt.Bot.loopStopSpeaker(i - 1)
					} else {
						return
					}
				}
			}
		}()
	}
}

// 原生保留场景：点歌 / 播放 / 暂停 / 切歌 / 音量 / 闭嘴安静等音乐与播放控制指令，直接交给小爱原生处理；
// 其余所有提问（包括不带"请问"等关键词的）一律由大模型作答。
func isNativeMusicControl(query string) bool {
	q := strings.TrimSpace(query)
	if q == "" || q == WakeupKeyword {
		return true
	}
	q = strings.TrimRight(q, "！!。.，,~～ ")
	// 向大模型提问的句式优先（含疑问词/疑问语气），不当作音乐控制
	for _, w := range []string{
		"请问", "问一下", "为什么", "为何", "怎么", "如何", "是什么", "什么是", "什么", "啥", "什么意思",
		"哪个", "哪些", "哪里", "哪儿", "谁", "什么时候", "几点", "多少", "几个", "几种",
		"能不能", "可不可以", "是不是", "有没有", "要不要", "会不会", "该不该", "值不值得",
		"吗", "呢", "介绍", "解释", "区别", "原因", "原理", "帮我写", "写一篇", "翻译",
	} {
		if strings.Contains(q, w) {
			return false
		}
	}
	// 极短指令（如单个"停"）与英文控制词
	switch q {
	case "停", "停吧", "停停", "暂停", "继续", "播放", "放", "唱", "换", "切", "重播", "大声", "小声", "闭嘴", "安静", "静音":
		return true
	}
	lower := strings.ToLower(q)
	for _, w := range []string{"stop", "pause", "resume", "next", "previous", "prev", "skip", "shut up", "mute", "volume", "play", "music"} {
		if strings.Contains(lower, w) {
			return true
		}
	}
	controlWords := []string{
		// 播放/暂停/继续
		"播放", "开始播", "继续播", "接着放", "接着播", "暂停", "继续", "恢复播放", "重新播放", "重播", "从头播", "从头放", "单曲", "循环播放", "循环",
		// 停止/关闭/安静（含口语与情绪化说法：闭嘴、别吵、别说了等）
		"停止", "停下", "停一下", "停掉", "停了吧", "别放", "不要放", "别播", "不要播", "别唱", "不要唱",
		"别说了", "不要说了", "别讲了", "不要讲了", "别念了", "不要念了", "别出声", "别说话", "不要说话",
		"别吵", "不要吵", "吵死了", "闭嘴", "住嘴", "住口", "消停", "安静", "静一静", "别叫了", "不要叫了", "不许说了", "不许唱了",
		"关了", "关掉", "关闭", "关一下", "把音乐关", "把歌关", "关音乐", "关歌", "退出播放", "退出音乐", "取消播放", "不听了", "别听了", "不要听了",
		// 切歌/播放模式/列表
		"下一首", "下一曲", "下一个", "下一首歌", "下首歌", "换一首", "换首歌", "换一个", "上一首", "上一曲", "上一个", "前一曲", "前一首",
		"切歌", "切一下", "跳过", "快进", "快退",
		"单曲循环", "列表循环", "全部循环", "顺序播放", "随机播放", "随机播", "不循环", "取消循环",
		"播放列表", "列表", "歌单", "播放记录", "播放历史", "最近播放", "历史记录", "清空列表", "下一首播放",
		// 收藏/喜欢/下载/歌词
		"收藏", "取消收藏", "喜欢这首歌", "我喜欢这首歌", "我喜欢的音乐", "我喜欢的歌", "不喜欢这首歌", "下载这首歌", "下载",
		"歌词", "显示歌词", "隐藏歌词", "关闭歌词",
		// 音量
		"音量", "声音大", "声音小", "大声", "小声", "大点声", "小点声", "大一点声", "小一点声", "声音调", "调高", "调低", "调大", "调小",
		"音量调", "调大音量", "调小音量", "调高音量", "调低音量", "增大音量", "减小音量", "提高音量", "降低音量",
		"最大音量", "最小音量", "调到最大", "调到最小", "静音", "取消静音", "解除静音", "打开静音",
		// 点歌/听歌/唱歌句式
		"点歌", "点一首", "点首歌", "点播", "来一首", "来首歌", "来首", "来点音乐", "来点歌",
		"放一首", "放首歌", "放首", "放个歌", "放点音乐", "放音乐", "放首歌", "放歌", "放给我听",
		"听歌", "听音乐", "听一首", "听首歌", "我要听", "想听", "给我放", "给我来一首", "给我来首", "给我唱", "给我唱一首",
		"唱一首", "唱首歌", "唱个歌", "唱首歌", "来一首歌",
		// 音源/频道/曲风
		"喜马拉雅", "QQ音乐", "酷狗", "网易云", "咪咕", "酷我", "蓝牙音乐", "本地音乐", "电台", "广播", "有声书", "听书", "相声", "评书",
		"儿歌", "白噪音", "助眠", "轻音乐", "摇滚", "民谣", "爵士", "古典", "流行音乐", "动感",
		"打开音乐", "打开喜马拉雅", "打开QQ音乐", "打开酷狗", "打开网易云",
	}
	for _, w := range controlWords {
		if strings.Contains(q, w) {
			// "想听/我要听/给我唱"等：短句才算点歌，避免"我想听听你的建议"被误判
			if w == "想听" || w == "我要听" || w == "给我唱" {
				askAdvice := strings.Contains(q, "建议") || strings.Contains(q, "意见") || strings.Contains(q, "看法") || strings.Contains(q, "想法") || strings.Contains(q, "你的")
				if strings.ContainsAny(q, "歌曲") || (utf8.RuneCountInString(q) <= 9 && !askAdvice) {
					return true
				}
				continue
			}
			return true
		}
	}
	return false
}

// 统一处理对话逻辑，消除代码冗余
func (mt *MiTalk) handleConversation(record Record, isMuteMode bool) error {
	// 问题
	query := strings.TrimSpace(record.Query)
	if query == "" {
		return nil
	}
	// 原生音乐控制（点歌/播放/暂停/切歌/音量等）直接放行给小爱，不打断也不转大模型
	if isNativeMusicControl(query) {
		log.Println("原生音乐控制，交给小爱处理:", query)
		return nil
	}
	// 问题脚本处理
	if mt.config.QueryJS != "" {
		log.Println("Call query.bot")
		// 检查代码中是否包含handled变量的直接引用
		if !strings.Contains(mt.config.QueryJS, "handled") {
			go func() { jsengine.Exec_queryJS(query, mt.config.QueryJS) }()
		} else {
			if handled, err := jsengine.Exec_queryJS(query, mt.config.QueryJS); handled {
				return err
			}
		}
	}

	// 提取初始小爱的回答
	answer = mt.extractAnswers(&record)

	// 没有配置AI帐号
	hasGPT := mt.Bot.HasGPT

	log.Println(strings.Repeat("-", 20))
	log.Printf("问题：%s？\n", query)

	// 小爱原生回答若含 AUDIO（如"讲故事"触发喜马拉雅音频）：
	// 启动静音循环压住原生播报/音频，并让AI自己作答，不复述小爱的推荐语。
	mediaSkill := hasMediaAnswer(&record)
	if mediaSkill {
		log.Println("检测到小爱原生媒体回答(AUDIO)，保持静音并由AI作答")
	}
	// 根据模式决定是否立即静音
	firstlyStopped := needStop(answer) || mediaSkill
	// 所有需要 AI 作答的轮次都不启动静音循环、也不发任何 PlayerPause：
	// 网络慢时 pause 请求会晚到，把刚发出的 TTS 立刻暂停（表现为小爱说完后没有 AI 回答）；
	// 打断 TTS 还会让原生技能继续下一步（放出喜马拉雅音频）。统一改用原生"停止播放"指令打断小爱。
	// 仅无 AI 配置的旧模式保留静音循环。
	if !hasGPT && (mt.InConversation || isMuteMode || firstlyStopped || mt.Bot.monitor.Status() != 0xFFFF /*监控模式*/) {
		if mt.ChatDontTTS != -1 {
			mt.Bot.startSpeakerMuteLoop()
		}
	}

	//mt.wg.Add(1)
	go func() {
		defer func() {
			defer mt.Terminate()
			if r := recover(); r != nil {
				log.Error("Recovered from panic:", r)
			}

			//isclosed := mt.terminated()
			//mt.wg.Done()

			// 更新对话历史
			if mt.InConversation {
				log.Printf("继续对话, 或用`%s`结束对话\n", mt.config.EndConversation)
				history := mt.Bot.assistant.GetHistory()
				*history = append(*history,
					jarvis.RoleContent{Role: "user", Content: query},
					jarvis.RoleContent{Role: "assistant", Content: answer},
				)
				if !mt.terminated() /*!isclosed*/ && query != WakeupKeyword && mt.ChatDontTTS == 0 {
					mt.Box.wakeUp()
				}
			}
		}()

		// 处理对话控制命令
		if mt.handleConversationControl(query) {
			return
		}

		// 处理提示词变更
		if mt.needChangePrompt(query) {
			mt.handlePromptChange(query)
			return
		}

		// 除原生音乐控制（已在入口放行）外，所有提问都交给大模型，不再要求以"请问"等关键词开头

		// 作答前先发送原生"停止播放"：打断小爱当前播报，并取消待播媒体技能（如喜马拉雅音频）
		mt.cancelNativeMedia()

		// 后台播放思考提示（此后loopStopSpeaker状态=False？）
		if hasGPT {
			mt.playThinking()
		}

		// 非对话且非静音小爱模式下等待小爱完整回答
		if (!mt.InConversation && !isMuteMode && answer == "") || !hasGPT {
			if err := mt.waitForCompleteAnswer(query, &answer); err != nil {
				log.Error("等待完整回答失败:", err)
			}
			if !hasGPT {
				return
			}
		}

		log.Printf("小爱的回答: %s\n", answer)

		// 调用AI获取回答
		unknown := ""
		if !mt.InConversation && !needStop(answer) && !mediaSkill /*&& !mt.needAskJarvis(query)*/ { //非连续对话+小爱回复有效,且提问可不用AI回复
			unknown = answer
		}
		message, aiSpokenText, err := mt.askJarvis(query, unknown, mt.config.Stream)
		if err != nil {
			if errors.Is(err, io.EOF /*流式响应*/) {
				log.Println(message)
			} else {
				log.Error("AskGPT error:", err)
				return
			}
		} else {
			log.Printf("-AI-的回答: %s\n", message)
		}

		// 检查回答相似度，避免重复播放
		fullAiResponse := aiSpokenText + message
		needAI := (answer != fullAiResponse && levenshtein.RatioForStrings([]rune(answer), []rune(fullAiResponse), levenshtein.DefaultOptions) < 0.5)
		// 有 AI 配置时一律播报大模型的回答：此前已用"停止播放"打断了小爱原生播报，
		// 若不播报自己的回答就会出现"小爱被掐断后彻底无声"。
		if hasGPT || mt.InConversation || isMuteMode || firstlyStopped || mt.Bot.monitor.Status() != 0xFFFF /*监控模式*/ ||
			needAI {
			// 播放AI的回答（不操作播放器暂停，自然播完即可）
			mt.miTTS(message, true, true)
			if mediaSkill {
				// 播报结束后再次取消原生媒体：技能音频可能要到我们播报结束、音频通道释放后才真正开始播
				mt.cancelNativeMedia()
			}
			//log.Println("ai-tts播放:", message)
		} else if mt.Bot.speaker.Status() != 0 { //mt.loopStopSpeaker() {
			// 播放小爱的回答
			mt.playMiAnswer(&record, mt.InConversation)
			//log.Println("xiaoai播放:", answer)
		} else {
			//log.Println("no speaker", mt.InConversation, isMuteMode, firstlyStopped, needAI, mt.Bot.speaker.Status())
		}
		answer = fullAiResponse
		return
	}()

	return nil
}

var answer string //设为全局可供chat使用
