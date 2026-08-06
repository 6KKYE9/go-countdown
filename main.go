// go-countdown 是倒计时与提醒小工具。
// 支持两种模式：
//  1. 到指定时刻：go-countdown to "2026-08-06 21:30"
//  2. 倒计时 N 分钟/秒：go-countdown 25m  或  go-countdown 90s
//
// 到点后打印提醒。按 Ctrl+C 可提前退出。
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

// parseTarget 解析倒计时目标，返回触发时间与说明。
// 支持：
//   - "25m" / "90s" / "2h" 这种时长（time.Duration 语法）
//   - "2026-08-06 21:30" / "21:30" 这种绝对时刻
func parseTarget(s string) (time.Time, string, error) {
	s = trimSpace(s)
	if s == "" {
		return time.Time{}, "", fmt.Errorf("需要一个目标：时长(如 25m) 或 时刻(如 21:30)")
	}
	// 先试时长
	if d, err := time.ParseDuration(s); err == nil {
		if d <= 0 {
			return time.Time{}, "", fmt.Errorf("时长必须为正数: %s", s)
		}
		return time.Now().Add(d), fmt.Sprintf("%s 后", d), nil
	}
	// 再试绝对时刻：完整日期时间
	formats := []string{
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		"15:04",
		"15:04:05",
	}
	now := time.Now()
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, now.Location()); err == nil {
			target := t
			if f == "15:04" || f == "15:04:05" {
				// 短格式只含时分，需把日期部分补成今天（否则是公元元年，永远在过去）
				target = time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, now.Location())
				// 今天的该时刻若已过去（留 1 分钟容错避免边界误判），则算到明天
				if target.Before(now.Add(time.Minute)) {
					target = target.Add(24 * time.Hour)
				}
			}
			if target.Before(now.Add(time.Minute)) {
				return time.Time{}, "", fmt.Errorf("目标时刻已过去: %s", s)
			}
			return target, fmt.Sprintf("到 %s", target.Format("2006-01-02 15:04:05")), nil
		}
	}
	return time.Time{}, "", fmt.Errorf("无法识别目标: %s（支持 25m / 21:30 / 2026-08-06 21:30）", s)
}

// trimSpace 去掉首尾空白与引号，避免从 shell 传入时带引号。
func trimSpace(s string) string {
	s = removeSurroundingQuotes(s)
	return strings.TrimSpace(s)
}

func removeSurroundingQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// run 启动倒计时，直到目标时刻或用户中断。
func run(target time.Time, label, msg string, quiet bool) {
	fmt.Printf("倒计时开始：%s\n", label)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		remaining := time.Until(target)
		if remaining <= 0 {
			fmt.Printf("\r%s\n", "⏰ "+msg)
			if !quiet {
				beep()
			}
			return
		}
		// 显示用向上取整到秒，避免最后 1 秒一直停在 00:00。
		fmt.Printf("\r还剩 %s ", displayRemaining(remaining))
		select {
		case <-ticker.C:
		case <-waitForInterrupt():
			fmt.Println("\n已取消倒计时")
			return
		}
	}
}

// displayRemaining 把剩余时间向上取整到秒后格式化，保证最后 1 秒显示 00:01 而非 00:00。
// 整秒直接显示，只有带零头的才向上进 1 秒（如 1.5s → 00:02，0.5s → 00:01）。
func displayRemaining(d time.Duration) string {
	if d <= 0 {
		return "00:00"
	}
	sec := int64(d / time.Second)
	if d%time.Second > 0 {
		sec++
	}
	return formatDuration(time.Duration(sec) * time.Second)
}

// formatDuration 把剩余时间格式化成易读字符串。
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d / time.Hour)
	d -= time.Duration(h) * time.Hour
	m := int(d / time.Minute)
	d -= time.Duration(m) * time.Minute
	s := int(d / time.Second)
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// beep 用响铃字符做一次简单提示（终端支持时有效）。
func beep() {
	fmt.Print("\a")
}

// waitForInterrupt 返回一个在收到 SIGINT 时关闭的 channel。
func waitForInterrupt() <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		close(ch)
	}()
	return ch
}

func usage() {
	fmt.Print(`go-countdown 倒计时 / 提醒

用法:
  go-countdown <时长>           倒计时 25m / 90s / 2h
  go-countdown to <时刻>        到指定时刻提醒：to 21:30 / to "2026-08-06 21:30"

示例:
  go-countdown 25m
  go-countdown to 21:30
`)
}

func main() {
	msg := flag.String("msg", "时间到！", "到点时显示的提示语")
	quiet := flag.Bool("quiet", false, "安静模式：到点不响铃")
	flag.Usage = usage
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		usage()
		os.Exit(2)
	}
	var target string
	if args[0] == "to" {
		if len(args) < 2 {
			fmt.Println("用法: go-countdown to <时刻>")
			os.Exit(2)
		}
		target = args[1]
	} else {
		target = args[0]
	}
	t, label, err := parseTarget(target)
	if err != nil {
		fmt.Println("错误:", err)
		os.Exit(1)
	}
	run(t, label, *msg, *quiet)
}
