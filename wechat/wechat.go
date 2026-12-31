// Package wechat 官方文档：https://mp.weixin.qq.com/debug/cgi-bin/sandboxinfo?action=showinfo&t=sandbox/index
package wechat

import (
	"github.com/silenceper/wechat/v2"
	wcache "github.com/silenceper/wechat/v2/cache"
	"github.com/silenceper/wechat/v2/officialaccount"
	"github.com/silenceper/wechat/v2/officialaccount/config"
	"github.com/silenceper/wechat/v2/officialaccount/server"
	"net/http"
)

type Env struct {
	WechatAppID     string `json:"wechat_app_id" env:"WechatAppID"`
	WechatAppSecret string `json:"wechat_app_secret" env:"WechatAppSecret"`
	WechatToken     string `json:"wechat_token" env:"WechatToken"`
}

type TWechat struct {
	wc   *wechat.Wechat
	_cfg *config.Config
}

func NewTWechat(env *Env) *TWechat {
	wc := wechat.NewWechat()
	memory := wcache.NewMemory()
	_cfg := &config.Config{
		AppID:     env.WechatAppID,
		AppSecret: env.WechatAppSecret,
		Token:     env.WechatToken,
		Cache:     memory,
	}

	return &TWechat{
		wc,
		_cfg,
	}
}

func (t *TWechat) GetOfficialAccount() *officialaccount.OfficialAccount {
	return t.wc.GetOfficialAccount(t._cfg)
}

func (t *TWechat) GetServer(req *http.Request, rw http.ResponseWriter) *server.Server {
	return t.GetOfficialAccount().GetServer(req, rw)
}
