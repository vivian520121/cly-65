package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"clipman/internal/storage"
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var forceClear bool

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "一键清空全部剪贴缓存",
	Long:  `清空所有剪贴板历史记录。默认会二次确认，使用 -f 强制清空。`,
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
			ui.Get().Info("剪贴记录已为空")
			return nil
		}

		if !forceClear && !ui.Get().IsSilent() {
			fmt.Printf(ui.Yellow("⚠️  此操作将永久删除 %d 条剪贴记录，不可恢复！\n"), len(records))
			fmt.Print("请输入 yes 确认清空: ")
			reader := bufio.NewReader(os.Stdin)
			confirm, _ := reader.ReadString('\n')
			confirm = strings.TrimSpace(strings.ToLower(confirm))
			if confirm != "yes" {
				ui.Get().Warn("已取消清空操作")
				return nil
			}
		}

		if err := store.Clear(); err != nil {
			ui.Get().Error("清空失败: %v", err)
			return err
		}

		ui.Get().Success("已清空全部 %d 条剪贴记录", len(records))
		return nil
	},
}

func init() {
	clearCmd.Flags().BoolVarP(&forceClear, "force", "f", false, "强制清空，跳过确认提示")
	rootCmd.AddCommand(clearCmd)
}
