package main

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/AnimeKaizoku/cacher"
	"github.com/avast/retry-go"
	"github.com/caarlos0/env/v11"
	"github.com/cavaliergopher/grab/v3"
	"github.com/creasty/defaults"
	"github.com/d-tsuji/clipboard"
	"github.com/gen2brain/beeep"
	"github.com/getlantern/systray"
	"github.com/getlantern/systray/example/icon"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/ncruces/zenity"
	"github.com/skratchdot/open-golang/open"
	"github.com/tidwall/gjson"
	cacher2 "github.com/xiaoxuan6/tool/cacher"
	screenshot2 "github.com/xiaoxuan6/tool/screenshot"
	"github.com/xiaoxuan6/tool/wechat"
	"golang.design/x/hotkey"
	"golang.org/x/sys/windows/registry"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	isAutoStart bool
	version     string

	cfg     Env
	tWechat *wechat.TWechat

	autoStartFlag   = "false"
	registryKeyName = "ToolSystray"
	githubUrl       = "https://github.com/xiaoxuan6/tool"

	translateK = hotkey.KeyT

	translateKD = "84+2"

	cache = cacher.NewCacher[string, string](nil)

	hotkeys       = []hotkey.Key{translateK}
	activeHotkeys = make(map[hotkey.Key]hotkeyListener)
)

type hotkeyListener struct {
	hk   *hotkey.Hotkey
	stop chan struct{}
}

type Env struct {
	BeeepAppName string `default:"tool 工具"`
	XiZhiToken   string `default:"XZ8855618276a1eedca1e96c8566243646"`
}

func init() {
	isAutoStart = autoStartFlag == "true"

	if isAutoStart == false {
		return
	}

	resp, err := http.Get("https://ungh.cc/repos/xiaoxuan6/tool/releases")
	if err != nil {
		log.Println(err.Error())
		return
	}
	defer resp.Body.Close()

	bodyBbyte, err := io.ReadAll(resp.Body)
	tag := gjson.GetBytes(bodyBbyte, "releases.0.tag").String()
	if strings.Compare(tag, version) != 0 {
		err = zenity.Info("当前版本为："+version+"\n最新版本为："+tag, zenity.Title("Tool 版本更新提醒"))
		if err == nil {
			_ = open.Run(githubUrl + "/releases")
		}
	}
}

func main() {
	_ = godotenv.Load()

	var wEnv wechat.Env
	_ = env.Parse(&wEnv)
	_ = defaults.Set(&cfg)

	cache.Set(cacher2.XiZhiToken, cfg.XiZhiToken)

	if err := setAutoStart(); err != nil {
		log.Println(err.Error())
	}

	if wEnv.WechatAppID == "" && wEnv.WechatAppSecret == "" && wEnv.WechatToken == "" {
		WechatAppID := cacheGet(cacher2.WechatAppID)
		WechatAppSecret := cacheGet(cacher2.WechatAppSecret)
		WechatToken := cacheGet(cacher2.WechatToken)
		if WechatAppID != "" && WechatAppSecret != "" && WechatToken != "" {
			wEnv.WechatAppID = WechatAppID
			wEnv.WechatAppSecret = WechatAppSecret
			wEnv.WechatToken = WechatToken

			tWechat = wechat.NewTWechat(&wEnv)
			go startServer()
		} else {
			log.Println("wechat env variable not configuration！")
		}
	} else {
		tWechat = wechat.NewTWechat(&wEnv)
		go startServer()
	}

	systray.Run(onReady, func() {
		unRegisterMultiHotkey()
		systray.Quit()
		os.Exit(0)
	})
}

func startServer() {
	r := mux.NewRouter()
	r.NotFoundHandler = http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-type", "application/json")
		_, _ = writer.Write([]byte("Not found!"))
	})
	r.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-type", "application/json")

		if echostr := request.URL.Query().Get("echostr"); echostr != "" {
			_, _ = writer.Write([]byte(echostr))
		} else {
			_, _ = writer.Write([]byte("Welcome to tool！"))
		}
	}).Methods("GET")
	r.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		tWechat.Do(request, writer)
	}).Methods("POST")

	if err := http.ListenAndServe(":18291", r); err != nil {
		log.Fatalf("程序启动失败：%s", err.Error())
	}
}

func registerMultiHotkey() {
	for _, key := range hotkeys {
		if _, exists := activeHotkeys[key]; exists {
			continue
		}

		hk := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl}, key)
		if err := hk.Register(); err != nil {
			log.Printf("register %v: %w\n", key, err)
		}

		listener := hotkeyListener{
			hk:   hk,
			stop: make(chan struct{}),
		}
		activeHotkeys[key] = listener

		go func(key hotkey.Key, listener hotkeyListener) {
			for {
				select {
				case <-listener.hk.Keydown():
					switch hk.String() {
					case translateKD:
						if text, err := clipboard.Get(); err == nil {
							if text == "" {
								sendNotify("文本翻译", "翻译内容为空!")
							} else {
								if err, text = translate(text); err != nil {
									text = "翻译失败：" + err.Error()
								}

								sendNotify("翻译结果", text)
							}
						}
					}
				case <-listener.stop:
					return
				}
			}
		}(key, listener)
	}
}

func unRegisterMultiHotkey() {
	for key, listener := range activeHotkeys {
		close(listener.stop)
		_ = listener.hk.Unregister()
		delete(activeHotkeys, key)
	}
}

func onReady() {
	systray.SetIcon(icon.Data)
	systray.SetTitle("Tool")
	systray.SetTooltip("Tool 工具")

	mScreenShot := systray.AddMenuItem("截屏桌面", "截屏桌面")
	mDownloadUrl := systray.AddMenuItem("下载远程图片", "下载远程图片")
	mSendWechat := systray.AddMenuItem("发送通知", "发送通知")

	mHotKey := systray.AddMenuItem("快捷键", "快捷键")
	mHotKey.AddSubMenuItem("Ctrl+T 翻译剪切板内容", "Ctrl+T 翻译剪切板内容")
	mHotKeyEnable := mHotKey.AddSubMenuItemCheckbox("是否启用", "是否启用", true)

	systray.AddSeparator()
	mAbout := systray.AddMenuItem("关于 Tool", "关于 Tool")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "退出应用")

	enabled := true
	toggle := func(isShow bool) {
		enabled = !enabled
		if enabled {
			mHotKeyEnable.Uncheck()
			unRegisterMultiHotkey()
			sendNotify("快捷键", "已关闭！")
		} else {
			mHotKeyEnable.Check()
			registerMultiHotkey()
			if isShow {
				sendNotify("快捷键", "已开启！")
			}
		}
	}

	toggle(false)

	go func() {
		for {
			select {
			case <-mScreenShot.ClickedCh:
				msg := "保存成功！"
				if err := screenshot2.SaveToImage(); err != nil {
					msg = "保存失败！"
				}

				sendNotify("截图保存", msg)
			case <-mDownloadUrl.ClickedCh:
				if val := textInput("输入远程图片地址", zenity.Title("tool 远程图片下载")); val != "" {
					msg := downloadImg(val)
					sendNotify("下载远程图片", msg)
				}
			case <-mSendWechat.ClickedCh:
				text := textInput("message", zenity.Title("Send Wechat"))
				if text != "" {
					msg := "推送成功"
					token := checkWechatToken()
					if err := sendWechat(text, token); err != nil {
						msg = err.Error()
					}

					sendNotify("通知", msg)
				}
			case <-mHotKeyEnable.ClickedCh:
				toggle(true)
			case <-mAbout.ClickedCh:
				_ = open.Run(githubUrl)
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func setAutoStart() error {
	if !isAutoStart {
		return errors.New("未设置开机自启")
	}

	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue(registryKeyName, executable)
}

func checkWechatToken() string {
CACHE:
	token, ok := cache.Get(cacher2.XiZhiToken)
	if !ok {
		token = textInput("token", zenity.Title("Wechat Token"))
		if token != "" {
			cache.Set(cacher2.XiZhiToken, token)
		}
		goto CACHE
	}

	return token
}

func cacheGet(key string) string {
	val, ok := cache.Get(key)
	if !ok {
		return ""
	}

	return val
}

func sendWechat(msg, token string) error {
	var data = strings.NewReader(`{"title":"通知","content":"` + msg + `","date":null,"time":null,"type":null}`)
	resp, err := http.Post(fmt.Sprintf("https://xizhi.qqoq.net/%s.send", token), "application/json;charset=UTF-8", data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bodyText, _ := io.ReadAll(resp.Body)
	if code := gjson.GetBytes(bodyText, "code").Int(); code == 200 {
		return nil
	}

	return errors.New(gjson.GetBytes(bodyText, "msg").String())
}

func translate(description string) (error, string) {
	// t in milliseconds since epoch
	t := time.Now().UnixMilli() // or: time.Now().UnixNano() / int64(time.Millisecond)

	// compute MD5 of "<t>FOXIT_YEE_TRANSLATE"
	raw := fmt.Sprintf("%dFOXIT_YEE_TRANSLATE", t)
	sum := md5.Sum([]byte(raw))
	sign := hex.EncodeToString(sum[:])

	data := url.Values{
		"plateform": {"web"},
		"orginL":    {"auto"},
		"targetL":   {"zh-CN"},
		"text":      {description},
		"timestamp": {strconv.FormatInt(t, 10)},
		"sign":      {sign},
		"userId":    {""},
	}

	var body []byte
	err := retry.Do(
		func() error {
			re, err := http.NewRequest("POST", "https://fanyi.pdf365.cn/api/wordTranslateResult", strings.NewReader(data.Encode()))
			if err != nil {
				body = []byte(`{"code":500, "message": "` + err.Error() + `"}`)
				return err
			}

			re.Header.Set("Origin", "https://fanyi.pdf365.cn")
			re.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
			re.Header.Set("Referer", "https://fanyi.pdf365.cn")
			re.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			client := http.DefaultClient
			response, err := client.Do(re)
			if err != nil {
				body = []byte(`{"code":500, "message": "` + err.Error() + `"}`)
				return err
			}

			defer func() {
				_ = response.Body.Close()
			}()

			body, err = io.ReadAll(response.Body)
			return err
		},
		retry.Attempts(3),
		retry.LastErrorOnly(true),
	)

	if err != nil || gjson.GetBytes(body, "result").String() == "" {
		return err, ""
	}

	return nil, gjson.Get(string(body), "result").String()
}

func downloadImg(uri string) string {
	msg := "下载成功！"
	_, err := grab.Get(".", uri)
	if err != nil {
		msg = "下载失败：" + err.Error()
	}

	return msg
}

func textInput(text string, title zenity.Option) string {
	val, err := zenity.Entry(text, title,
		zenity.OKLabel("Ok"), zenity.CancelLabel("Cancel"),
	)

	if err == nil && val != "" {
		return val
	}

	return ""
}

func sendNotify(title, message string) {
	beeep.AppName = cfg.BeeepAppName
	if err := beeep.Notify(title, message, ""); err != nil {
		panic(err)
	}
}
