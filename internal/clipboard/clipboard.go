package clipboard

import (
	"fmt"
	"strings"
	"time"

	"github.com/atotto/clipboard"
)

type ClipboardManager struct {
	lastContent string
}

func NewManager() *ClipboardManager {
	return &ClipboardManager{}
}

func (m *ClipboardManager) Read() (string, error) {
	return clipboard.ReadAll()
}

func (m *ClipboardManager) Write(content string) error {
	return clipboard.WriteAll(content)
}

func detectType(content string) string {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "/") ||
		strings.HasPrefix(trimmed, "file://") ||
		(strings.Contains(trimmed, "\\") && !strings.Contains(trimmed, " ")) {
		return "file"
	}
	return "text"
}

type ChangeEvent struct {
	Content string
	Type    string
}

func (m *ClipboardManager) Watch(interval time.Duration, onChange func(ChangeEvent), stopCh <-chan struct{}) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return nil
		case <-ticker.C:
			content, err := m.Read()
			if err != nil {
				continue
			}
			if content == "" || content == m.lastContent {
				continue
			}
			m.lastContent = content
			event := ChangeEvent{
				Content: content,
				Type:    detectType(content),
			}
			onChange(event)
		}
	}
}

func (m *ClipboardManager) LastContent() string {
	return m.lastContent
}

func TypeLabel(t string) string {
	switch t {
	case "file":
		return "📁 文件路径"
	default:
		return "📝 文本"
	}
}

func DetectType(content string) string {
	return detectType(content)
}

func Truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return fmt.Sprintf("%s...", s[:max-3])
}
