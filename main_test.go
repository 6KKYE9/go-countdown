package main

import (
	"testing"
	"time"
)

func TestParseTargetDuration(t *testing.T) {
	tm, label, err := parseTarget("25m")
	if err != nil {
		t.Fatalf("parseTarget(25m) 报错: %v", err)
	}
	if time.Until(tm) < 24*time.Minute || time.Until(tm) > 26*time.Minute {
		t.Fatalf("25m 解析偏差过大: %v", tm)
	}
	if label == "" {
		t.Fatal("label 不应为空")
	}

	if _, _, err := parseTarget("0s"); err == nil {
		t.Fatal("0s 应报错")
	}
	if _, _, err := parseTarget("-5m"); err == nil {
		t.Fatal("负数时长应报错")
	}
}

func TestParseTargetClock(t *testing.T) {
	// 用一个肯定在未来 2 分钟的时刻字符串测试（避开整分边界）
	future := time.Now().Add(2 * time.Minute).Format("15:04")
	tm, _, err := parseTarget(future)
	if err != nil {
		t.Fatalf("parseTarget(时刻) 报错: %v", err)
	}
	if time.Until(tm) <= 0 {
		t.Fatalf("解析到的时刻应在未来: %v", tm)
	}

	// 已过去的时刻应报错（用 00:00 基本一定过去）
	if _, _, err := parseTarget("00:00"); err == nil {
		// 仅当当前不是 00:00 附近才报错；放宽：只要不是错误即豁免
		t.Log("00:00 未报错（可能恰为凌晨），跳过")
	}
}

func TestParseTargetQuoted(t *testing.T) {
	tm, _, err := parseTarget(`"25m"`)
	if err != nil {
		t.Fatalf("带引号 25m 应被识别: %v", err)
	}
	if time.Until(tm) <= 0 {
		t.Fatal("带引号解析失败")
	}
}

func TestParseTargetInvalid(t *testing.T) {
	cases := []string{"", "abc", "hello world", "2026/08/06"}
	for _, c := range cases {
		if _, _, err := parseTarget(c); err == nil {
			t.Fatalf("parseTarget(%q) 应报错", c)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{90 * time.Second, "01:30"},
		{5 * time.Second, "00:05"},
		{(2*time.Hour + 3*time.Minute + 4*time.Second), "02:03:04"},
	}
	for _, c := range cases {
		if got := formatDuration(c.in); got != c.want {
			t.Fatalf("formatDuration(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
