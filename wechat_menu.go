package main

import "github.com/xiaoxuan6/tool/wechat"

func ()  {
	menu := wechat.NewMenu(tWechat)
	b, _ := menu.GetCurrentSelfMenuInfo()
	println("=>", string(b))

	err := menu.DeleteMenu()
	if err != nil {
		println(err)
	}

	if err := wechat.CreateMenu(tWechat); err != nil {
		println(err.Error())
	}

	b, _ = menu.GetCurrentSelfMenuInfo()
	println("=>", string(b))
}
