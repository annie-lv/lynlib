// Package aqutils 基础工具模块
package aqutils

import (
	"time"
)

// Format 格式化结构
type Format string

const (
	// TimeFormat 2006-01-02 15:04:05
	TimeFormat Format = "2006-01-02 15:04:05"
	// TimeFormatS 20060102150405
	TimeFormatS Format = "20060102150405"
	// DateFormat 2006-01-02
	DateFormat Format = "2006-01-02"
	// DateFormatS 20060102
	DateFormatS Format = "20060102"
)

// ParseInLocal 将字符串格式化为本地时间
func ParseInLocal(layout Format, value string) (time.Time, error) {
	return time.ParseInLocation(string(layout), value, time.Local)
}

// IsCurrentWeek 判断是否是本周
func IsCurrentWeek(t time.Time) bool {
	now := time.Now()
	nowYear, nowWeek := now.ISOWeek()
	year, week := t.ISOWeek()
	return nowWeek == week && nowYear == year
}

// WeekMonday 获取传入时间那个周周一零点的时间
func WeekMonday(t time.Time) time.Time {
	day := int(t.Weekday()) - 1 // weekday Sunday=0,Monday=1...
	if day < 0 {
		day = 6
	}
	new := t.AddDate(0, 0, -day)
	return time.Date(new.Year(), new.Month(), new.Day(), 0, 0, 0, 0, t.Location())
}
