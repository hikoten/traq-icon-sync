package main

import (
	"math"

	"github.com/fogleman/gg"
)

const (
	iconSize    = 200 // 画像の一辺
	center      = 100 // 中心の座標
	coreRadius  = 24  // 中央の丸の半径
	innerRadius = 38  // 中心から線の始点までの距離
	unitLength  = 7   // 1回あたりの線の長さ
	strokeWidth = 10  // 線の太さ
)

// drawIcon は 0〜f の出現回数を16本の線にして描く。
// 線は真上から時計回りに並べ、2・5・6 だけ subColor にする。
func drawIcon(freq []int, mainColor, subColor string) *gg.Context {
	dc := gg.NewContext(iconSize, iconSize)
	dc.SetHexColor("#000000")
	dc.Clear()

	dc.SetLineWidth(strokeWidth)
	dc.SetLineCapRound()
	for i, count := range freq {
		if count == 0 {
			continue
		}
		if i == 2 || i == 5 || i == 6 {
			dc.SetHexColor(subColor)
		} else {
			dc.SetHexColor(mainColor)
		}

		angle := gg.Radians(float64(i) * 22.5)
		sin, cos := math.Sin(angle), math.Cos(angle)
		outer := float64(innerRadius + count*unitLength)
		dc.DrawLine(
			center+innerRadius*sin, center-innerRadius*cos,
			center+outer*sin, center-outer*cos,
		)
		dc.Stroke()
	}

	dc.SetHexColor(mainColor)
	dc.DrawCircle(center, center, coreRadius)
	dc.Fill()
	return dc
}
