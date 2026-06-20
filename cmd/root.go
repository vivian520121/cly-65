package cmd

import (
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var silent bool

var rootCmd = &cobra.Command{
	Use:   "clipman",
	Short: "Clipman - 跨平台系统剪贴板管理工具",
	Long: `Clipman 是一个跨平台的系统剪贴板管理命令行工具。
支持剪贴板监听、历史记录查询、关键词搜索、重复过滤、
一键恢复、数据导出和敏感内容清空等功能。`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		ui.Get().SetSilent(silent)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&silent, "silent", "s", false, "静默模式，无多余打印，适配自动化脚本")
}
