// Package format 提供金额、电量、时间等展示文案的格式化函数。
package format

import (
	"fmt"
	"strconv"
	"time"
)

// Yuan 把「分」格式化为 ¥68.40。
func Yuan(cents int) string {
	return fmt.Sprintf("¥%.2f", float64(cents)/100)
}

// UnitPrice 把「分 / 度」格式化为 ¥1.26/度。
func UnitPrice(centsPerKwh int) string {
	return fmt.Sprintf("¥%.2f/度", float64(centsPerKwh)/100)
}

// Kwh 把电量格式化为一位小数，如 54.2 kWh。
func Kwh(kwh float64) string {
	return strconv.FormatFloat(kwh, 'f', 1, 64) + " kWh"
}

// Clock 返回 HH:MM。
func Clock(t time.Time) string {
	return t.In(time.Local).Format("15:04")
}

// MonthDay 返回「6月27日」。
func MonthDay(t time.Time) string {
	t = t.In(time.Local)
	return fmt.Sprintf("%d月%d日", int(t.Month()), t.Day())
}

// OccurredLabel 把发生时间格式化为「今天 17:30」「昨天 08:42」「6月12日 10:00」。
func OccurredLabel(t, now time.Time) string {
	t = t.In(time.Local)
	now = now.In(time.Local)
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	switch {
	case day.Equal(today):
		return "今天 " + t.Format("15:04")
	case day.Equal(today.AddDate(0, 0, -1)):
		return "昨天 " + t.Format("15:04")
	case t.Year() == now.Year():
		return fmt.Sprintf("%d月%d日 %s", int(t.Month()), t.Day(), t.Format("15:04"))
	default:
		return fmt.Sprintf("%d年%d月%d日 %s", t.Year(), int(t.Month()), t.Day(), t.Format("15:04"))
	}
}
