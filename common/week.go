package common

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
	_ "time/tzdata"
)

var Location = func() *time.Location {
	l, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	return l
}()

type Week struct {
	Year   int    `json:"year"`
	Number int    `json:"week"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

func WeekOf(t time.Time) Week {
	t = t.In(Location)
	y, w := t.ISOWeek()
	offset := (int(t.Weekday()) + 6) % 7
	start := time.Date(t.Year(), t.Month(), t.Day()-offset, 0, 0, 0, 0, Location)
	return Week{y, w, start.Format("2006-01-02"), start.AddDate(0, 0, 6).Format("2006-01-02")}
}
func ParseWeek(start string) (Week, error) {
	t, err := time.ParseInLocation("2006-01-02", start, Location)
	if err != nil || t.Weekday() != time.Monday {
		return Week{}, errors.New("请选择有效的周一日期")
	}
	return WeekOf(t), nil
}
func RandomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func Hash(s string) string { b := sha256.Sum256([]byte(s)); return hex.EncodeToString(b[:]) }
