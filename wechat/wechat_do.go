package wechat

import (
	"fmt"
	"github.com/silenceper/wechat/v2/officialaccount/message"
	"github.com/xiaoxuan6/tool/screenshot"
	"net/http"
	"os"
)

func (t *TWechat) Do(req *http.Request, rw http.ResponseWriter) {
	server := t.GetServer(req, rw)

	// 设置接收消息的处理方法
	server.SetMessageHandler(func(msg message.MixMessage) *message.Reply {
		var content string
		switch msg.Event {
		case message.EventClick:
			switch msg.EventKey {
			case dsEventKey:
				err, imgByte := screenshot.SaveToByte()
				if err != nil {
					content = "1、桌面保存失败！"
				} else {
					filename := "screenshot.png"
					f, err := os.Create(filename)
					if err != nil {
						content = "2、桌面保存失败！"
					}
					defer os.Remove(filename)
					defer f.Close()

					if _, err := imgByte.WriteTo(f); err != nil {
						content = "3、桌面保存失败！"
					} else {
						mm := NewMedias(t)
						err, mediaID := mm.UploadImage(filename)
						if err != nil {
							content = "4、桌面保存失败！"
						} else {
							image := message.NewImage(mediaID)
							return &message.Reply{MsgType: message.MsgTypeImage, MsgData: image}
						}
					}
				}
			default:
				content = "client => " + msg.EventKey
			}
		case message.EventSubscribe:
			content = "关注了"
		}

		// 中文乱码 暂不处理
		switch msg.MsgType {
		case message.MsgTypeText:
			//if content = msg.Content; content == "" {
			//	content = "文本消息"
			//}
			content = "test"
		}

		text := message.NewText(content)
		return &message.Reply{MsgType: message.MsgTypeText, MsgData: text}
	})

	// 处理消息接收以及回复
	err := server.Serve()
	if err != nil {
		fmt.Println(err)
		return
	}

	// 发送回复的消息
	_ = server.Send()
}
