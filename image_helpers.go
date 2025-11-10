package iimg

import (
	"image"
	"image/color"
	"log"

	"github.com/disintegration/imaging"
)

type CombineBase struct {
	Width   int
	Height  int
	BgImage image.Image
	Output  string
}
type CombineItem struct {
	Img    image.Image
	Width  int
	Height int
	X      int
	Y      int
}

// Resize 按指定宽度和高度缩放图片（使用Lanczos插值算法）
func Resize(img image.Image, width, height int) image.Image {

	return imaging.Resize(img, width, height, imaging.Lanczos)
}

// Combine 合并图片
func Combine(base *CombineBase, items ...CombineItem) image.Image {
	// 创建一个新的图片，大小为指定的宽度和高度
	combinedImg := imaging.New(base.Width, base.Height, color.NRGBA{})
	// 遍历所有要合并的图片
	for _, item := range items {
		// 缩放图片到指定宽度和高度
		resizedImg := Resize(item.Img, item.Width, item.Height)
		// 将缩放后的图片合并到新图片中
		combinedImg = imaging.Paste(combinedImg, resizedImg, image.Pt(item.X, item.Y))
	}
	if base.Output != "" {
		// 保存合并后的图片到文件
		if err := imaging.Save(combinedImg, base.Output); err != nil {
			log.Fatalln("save combined image failed:", err)
		}
	}

	return combinedImg
}

func Save(img image.Image, output string) error {
	if err := imaging.Save(img, output); err != nil {
		log.Fatalln("save image failed:", err)
		return err
	} else {
		return nil
	}
}

// Circle 圆角
func Circle(src image.Image) image.Image {
	d := src.Bounds().Dx()
	if src.Bounds().Dy() < d {
		d = src.Bounds().Dy()
	}
	dst := imaging.CropCenter(src, d, d)
	r := d / 2
	for x := 0; x < d; x++ {
		for y := 0; y < d; y++ {
			if (x-r)*(x-r)+(y-r)*(y-r) > r*r {
				dst.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 0})
			}
		}
	}
	return dst
}
