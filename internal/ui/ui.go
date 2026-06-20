package ui

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/fatih/color"
)

var (
	instance *UI
	once     sync.Once
)

type UI struct {
	silent bool
}

func Get() *UI {
	once.Do(func() {
		instance = &UI{silent: false}
	})
	return instance
}

func (u *UI) SetSilent(s bool) {
	u.silent = s
}

func (u *UI) IsSilent() bool {
	return u.silent
}

var (
	colorCyan    = color.New(color.FgCyan).SprintFunc()
	colorYellow  = color.New(color.FgYellow).SprintFunc()
	colorGreen   = color.New(color.FgGreen).SprintFunc()
	colorRed     = color.New(color.FgRed).SprintFunc()
	colorMagenta = color.New(color.FgMagenta).SprintFunc()
	colorBold    = color.New(color.Bold).SprintFunc()
	colorHiYellow = color.New(color.FgHiYellow, color.Bold).SprintFunc()
)

func (u *UI) Info(msg string, args ...interface{}) {
	if u.silent {
		return
	}
	fmt.Printf("%s%s\n", colorCyan("[INFO] "), fmt.Sprintf(msg, args...))
}

func (u *UI) Success(msg string, args ...interface{}) {
	if u.silent {
		return
	}
	fmt.Printf("%s%s\n", colorGreen("[OK] "), fmt.Sprintf(msg, args...))
}

func (u *UI) Warn(msg string, args ...interface{}) {
	if u.silent {
		return
	}
	fmt.Printf("%s%s\n", colorYellow("[WARN] "), fmt.Sprintf(msg, args...))
}

func (u *UI) Error(msg string, args ...interface{}) {
	if u.silent {
		return
	}
	fmt.Fprintf(os.Stderr, "%s%s\n", colorRed("[ERROR] "), fmt.Sprintf(msg, args...))
}

func (u *UI) Output(msg string, args ...interface{}) {
	fmt.Printf(msg, args...)
	fmt.Println()
}

func (u *UI) Raw(msg string) {
	fmt.Println(msg)
}

func HighlightKeyword(text, keyword string) string {
	if keyword == "" {
		return text
	}
	lowerText := strings.ToLower(text)
	lowerKw := strings.ToLower(keyword)
	idx := strings.Index(lowerText, lowerKw)
	if idx == -1 {
		return text
	}
	var result strings.Builder
	for idx != -1 {
		result.WriteString(text[:idx])
		matched := text[idx : idx+len(keyword)]
		result.WriteString(colorHiYellow(matched))
		text = text[idx+len(keyword):]
		lowerText = lowerText[idx+len(keyword):]
		idx = strings.Index(lowerText, lowerKw)
	}
	result.WriteString(text)
	return result.String()
}

func Bold(s string) string {
	return colorBold(s)
}

func Cyan(s string) string {
	return colorCyan(s)
}

func Yellow(s string) string {
	return colorYellow(s)
}

func Green(s string) string {
	return colorGreen(s)
}

func Red(s string) string {
	return colorRed(s)
}

func Magenta(s string) string {
	return colorMagenta(s)
}
