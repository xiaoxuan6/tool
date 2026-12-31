package wechat

import (
	"github.com/silenceper/wechat/v2/officialaccount/material"
)

type Media struct {
	m *material.Material
}

func NewMedias(t *TWechat) *Media {
	return &Media{
		m: material.NewMaterial(t.GetOfficialAccount().GetContext()),
	}
}

// UploadImage
// 1、文件大小限制：图片2MB/视频10MB
// 2、媒体文件保存3天
func (m *Media) UploadImage(filename string) (error, string) {
	media, err := m.m.MediaUpload(material.MediaTypeImage, filename)
	if err != nil {
		return err, ""
	}

	return nil, media.MediaID
}
