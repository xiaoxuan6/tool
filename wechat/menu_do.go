package wechat

import "github.com/silenceper/wechat/v2/officialaccount/menu"

func CreateMenu(t *TWechat) error {
	button := []*menu.Button{
		{
			Type: "click",
			Name: "桌面截图",
			Key:  dsEventKey,
		},
	}

	_menu := NewMenu(t)
	return _menu.CreateMenu(button)
}
