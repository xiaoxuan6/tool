package screenshot

import (
	"bytes"
	"errors"
	"github.com/kbinani/screenshot"
	"image"
	"image/png"
	"os"
	"strings"
	"time"
)

func captureRect() (error, *image.RGBA) {
	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return err, nil
	}

	return nil, img
}

func SaveToImage() error {
	err, img := captureRect()
	if err != nil {
		return errors.New("未捕获到主界面！")
	}

	filename := strings.ReplaceAll(strings.ReplaceAll(time.RFC3339, "-", ""), ":", "") + ".png"
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}

func SaveToByte() (err error, imgByte bytes.Buffer) {
	err, img := captureRect()
	if err != nil {
		return errors.New("未捕获到主界面！"), imgByte
	}

	return png.Encode(&imgByte, img), imgByte
}
