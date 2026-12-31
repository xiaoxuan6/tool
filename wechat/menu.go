package wechat

import (
	"encoding/json"
	"github.com/silenceper/wechat/v2/officialaccount"
	"github.com/silenceper/wechat/v2/officialaccount/menu"
)

type Menu struct {
	officialaccount *officialaccount.OfficialAccount
}

func NewMenu(t *TWechat) *Menu {
	return &Menu{
		officialaccount: t.GetOfficialAccount(),
	}
}

func (m *Menu) getMenu() *menu.Menu {
	return m.officialaccount.GetMenu()
}

func (m Menu) CreateMenu(buttons []*menu.Button) error {
	return m.getMenu().SetMenu(buttons)
}

func (m *Menu) GetCurrentSelfMenuInfo() ([]byte, error) {
	resSelfMenuInfo, _ := m.getMenu().GetCurrentSelfMenuInfo()

	return json.Marshal(resSelfMenuInfo)
}

func (m *Menu) DeleteMenu() error {
	return m.getMenu().DeleteMenu()
}
