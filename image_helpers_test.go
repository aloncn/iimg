package iimg

import (
	"image/png"
	"os"
	"testing"

	"github.com/disintegration/imaging"
)

func TestResize(t *testing.T) {
	file, err := os.Open("data/test.png")
	if err != nil {
		t.Fatalf("Failed to open test.png: %v", err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatalf("Failed to decode test.png: %v", err)
	}
	// 缩放图片为 200x200
	resizedImg := Resize(img, 200, 200)
	// 检查缩放后的图片是否为 200x200
	if resizedImg.Bounds().Dx() != 200 || resizedImg.Bounds().Dy() != 200 {
		t.Fatalf("Resized image is not 200x200, got %v", resizedImg.Bounds())
	}
}

func TestCombine(t *testing.T) {
	// 创建合并基础设置
	base := &CombineBase{
		Width:  800,
		Height: 600,
	}
	img1, err := imaging.Open("data/1.png")
	if err != nil {
		t.Fatalf("Failed to open 1.png: %v", err)
	}
	img2, err := imaging.Open("data/2.png")
	if err != nil {
		t.Fatalf("Failed to open 2.png: %v", err)
	}

	// 创建合并项
	items := []CombineItem{
		{
			Img:    img1,
			Width:  200,
			Height: 200,
			X:      100,
			Y:      100,
		},
		{
			Img:    img2,
			Width:  200,
			Height: 220,
			X:      400,
			Y:      200,
		},
	}

	// 调用Combine函数
	combinedImg := Combine(base, items...)

	// 验证合并后的图片尺寸是否正确
	if combinedImg.Bounds().Dx() != base.Width || combinedImg.Bounds().Dy() != base.Height {
		t.Fatalf("Combined image size incorrect. Expected %dx%d, got %dx%d",
			base.Width, base.Height,
			combinedImg.Bounds().Dx(), combinedImg.Bounds().Dy())
	}

	// 检查合并后的图片是否被保存（文件是否存在）
	if _, err := os.Stat("./data/combined.png"); os.IsNotExist(err) {
		t.Fatalf("Combined image file './data/combined.png' was not created")
	}

	// 可选：清理测试生成的文件
	// defer os.Remove("combined.png")
}
