package cmd

import (
	"fmt"
	"strconv"

	"clipman/internal/clipboard"
	"clipman/internal/storage"
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history [序号]",
	Short: "查看全部剪贴历史，按序号一键恢复任意记录",
	Long: `列出所有剪贴板历史记录。
使用 "clipman history" 查看全部记录。
使用 "clipman history 3" 将第 3 条记录恢复到剪贴板。`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			ui.Get().Error("初始化存储失败: %v", err)
			return err
		}

		if len(args) == 1 {
			index, err := strconv.Atoi(args[0])
			if err != nil {
				ui.Get().Error("无效的序号: %s", args[0])
				return err
			}
			record, err := store.GetByIndex(index)
			if err != nil {
				ui.Get().Error("%v", err)
				return err
			}

			mgr := clipboard.NewManager()
			if err := mgr.Write(record.Content); err != nil {
				ui.Get().Error("写入剪贴板失败: %v", err)
				return err
			}

			preview := clipboard.Truncate(record.Content, 80)
			ui.Get().Success("已恢复记录 #%d: %s", index, preview)
			if ui.Get().IsSilent() {
				ui.Get().Raw(record.Content)
			}
			return nil
		}

		records, err := store.All()
		if err != nil {
			ui.Get().Error("读取历史失败: %v", err)
			return err
		}

		if len(records) == 0 {
			ui.Get().Warn("暂无剪贴记录")
			return nil
		}

		printRecords(records, "")
		ui.Get().Info("共 %d 条记录，使用 clipman history <序号> 恢复", len(records))
		return nil
	},
}

func printRecords(records []storage.ClipRecord, keyword string) {
	for i, r := range records {
		idx := i + 1
		typeLabel := clipboard.TypeLabel(string(r.Type))
		preview := clipboard.Truncate(r.Content, 100)
		content := ui.HighlightKeyword(preview, keyword)
		timeStr := r.CreatedAt.Format("2006-01-02 15:04:05")
		fmt.Printf("%s  %s  %s\n    %s\n\n",
			ui.Bold(fmt.Sprintf("#%-4d", idx)),
			ui.Magenta(typeLabel),
			ui.Cyan(timeStr),
			content,
		)
	}
}

func init() {
	rootCmd.AddCommand(historyCmd)
}
