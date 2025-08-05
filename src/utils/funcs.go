package utils

import (
	"fmt"
)

type _FileDestination_t struct {
	Dir  string
	Name string
	Ext  string
}

// --------------------------------------------------------------------------------------|

func PaintString(str string, rgbHex int) string {
	r, g, b := (rgbHex>>16)&0xFF, (rgbHex>>8)&0xFF, rgbHex&0xFF
	return fmt.Sprintf("\033[1;38;2;%d;%d;%dm%s\033[m", r, g, b, str)
}

// --------------------------------------------------------------------------------------|

func GetColor(colorID uint) int {
	color := []int{255, 0, 0}
	steps := colorID % 0xffffff / 255

	weekDay := int(steps % 6)
	color[0] = Bool2int(weekDay == 0 || weekDay == 5)*255 +
		Bool2int(weekDay == 1)*int(255-colorID%255) +
		Bool2int(weekDay == 4)*int(colorID%255)

	color[1] = Bool2int(weekDay == 1 || weekDay == 2)*255 +
		Bool2int(weekDay == 3)*int(255-colorID%255) +
		Bool2int(weekDay == 0)*int(colorID%255)

	color[2] = Bool2int(weekDay == 3 || weekDay == 4)*255 +
		Bool2int(weekDay == 5)*int(255-colorID%255) +
		Bool2int(weekDay == 2)*int(colorID%255)

	return (color[0]&0xFF)<<16 | (color[1]&0xFF)<<8 | color[2]&0xFF
}

// --------------------------------------------------------------------------------------|

func Bool2int(expression bool) int {
	if expression {
		return 1
	}
	return 0
}
