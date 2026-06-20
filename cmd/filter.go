package cmd

import (
	"clipman/internal/storage"
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var dedupOnly bool

var filterCmd = &cobra.Command{
	Use:   "filter [关键词]",
	Short: "按关键词检索剪贴内容，过滤重复剪贴记录",
	Long: `按关键词搜索剪贴记录，并支持去重。
使用 "clipman filter 关键词" 按关键词搜索。
使用 "clipman filter --dedup" 或 "clipman filter -d" 过滤重复记录。
可以组合使用：clipman filter -d 关键词`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			ui.Get().Error("初始化存储失败: %v", err)
			return err
		}

		var records []storage.ClipRecord
		var removed int

		if dedupOnly {
			records, removed, err = store.Deduplicate()
			if err != nil {
				ui.Get().Error("去重失败: %v", err)
				return err
			}
			if removed > 0 {
				ui.Get().Success("已移除 %d 条重复记录", removed)
			} else {
				ui.Get().Info("未发现重复记录")
			}
		} else {
			keyword := ""
			if len(args) > 0 {
				keyword = args[0]
			}
			records, err = store.Search(keyword)
			if err != nil {
				ui.Get().Error("搜索失败: %v", err)
				return err
			}
			if len(records) == 0 {
				if keyword != "" {
					ui.Get().Warn("未找到包含 \"%s\" 的记录", keyword)
				} else {
					ui.Get().Warn("暂无剪贴记录")
				}
				return nil
			}
			ui.Get().Info("找到 %d 条匹配记录", len(records))
		}

		keyword := ""
		if len(args) > 0 {
			keyword = args[0]
		}
		printRecords(records, keyword)
		return nil
	},
}

func init() {
	filterCmd.Flags().BoolVarP(&dedupOnly, "dedup", "d", false, "过滤并删除重复剪贴记录")
	rootCmd.AddCommand(filterCmd)
}
