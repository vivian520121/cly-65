package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"clipman/internal/storage"
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var exportFormat string
var exportPath string

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "剪贴历史导出 JSON/TXT 备份",
	Long: `将剪贴板历史记录导出为 JSON 或 TXT 格式备份文件。
默认导出到当前目录，文件名包含时间戳。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			ui.Get().Error("初始化存储失败: %v", err)
			return err
		}

		records, err := store.All()
		if err != nil {
			ui.Get().Error("读取历史失败: %v", err)
			return err
		}

		if len(records) == 0 {
			ui.Get().Warn("暂无剪贴记录，无需导出")
			return nil
		}

		format := strings.ToLower(exportFormat)
		timestamp := time.Now().Format("20060102_150405")

		var outPath string
		if exportPath != "" {
			outPath = exportPath
		} else {
			ext := format
			if format == "txt" {
				ext = "txt"
			}
			outPath = fmt.Sprintf("clipman_backup_%s.%s", timestamp, ext)
		}

		absPath, err := filepath.Abs(outPath)
		if err != nil {
			absPath = outPath
		}

		switch format {
		case "json":
			if err := exportJSON(records, outPath); err != nil {
				ui.Get().Error("导出 JSON 失败: %v", err)
				return err
			}
		case "txt":
			if err := exportTXT(records, outPath); err != nil {
				ui.Get().Error("导出 TXT 失败: %v", err)
				return err
			}
		default:
			ui.Get().Error("不支持的格式: %s (仅支持 json/txt)", format)
			return fmt.Errorf("unsupported format: %s", format)
		}

		ui.Get().Success("已导出 %d 条记录到: %s", len(records), absPath)
		if ui.Get().IsSilent() {
			ui.Get().Raw(absPath)
		}
		return nil
	},
}

func exportJSON(records []storage.ClipRecord, path string) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func exportTXT(records []storage.ClipRecord, path string) error {
	var sb strings.Builder
	for i, r := range records {
		sb.WriteString(fmt.Sprintf("=== 记录 #%d [%s] %s ===\n", i+1, r.Type, r.CreatedAt.Format("2006-01-02 15:04:05")))
		sb.WriteString(r.Content)
		sb.WriteString("\n\n")
	}
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func init() {
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "json", "导出格式: json 或 txt")
	exportCmd.Flags().StringVarP(&exportPath, "output", "o", "", "输出文件路径（默认当前目录带时间戳）")
	rootCmd.AddCommand(exportCmd)
}
