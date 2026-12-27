package store

import (
	"math"
	"time"
)

// monthBounds 返回 now 所在自然月的 [start, end)。
func monthBounds(now time.Time) (start, end time.Time) {
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	end = start.AddDate(0, 1, 0)
	return start, end
}

func dateString(t time.Time) string {
	return t.Format("2006-01-02")
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

// ratioCents 返回「分 / 单位」的整数比值，分母为 0 时返回 0。
func ratioCents(numeratorCents int, denominator float64) int {
	if denominator <= 0 {
		return 0
	}
	return int(math.Round(float64(numeratorCents) / denominator))
}

// percentChange 返回相对上期的百分比变化（保留一位小数），上期为 0 时返回 0。
func percentChange(current, previous int) float64 {
	if previous == 0 {
		return 0
	}
	return round1(float64(current-previous) / float64(previous) * 100)
}
