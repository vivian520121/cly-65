package cmd

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"clipman/internal/clipboard"
	"clipman/internal/storage"
	"clipman/internal/ui"

	"github.com/spf13/cobra"
)

var interval int
var allowDuplicate bool

var recordCmd = &cobra.Command{
	Use:   "record",
	Short: "后台监听系统剪贴板，保存文本和文件路径复制记录",
	Long:  `启动剪贴板监听服务，持续记录所有复制操作。支持 Ctrl+C 优雅退出。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			ui.Get().Error("初始化存储失败: %v", err)
			return err
		}
		mgr := clipboard.NewManager()

		ui.Get().Info("剪贴板监听已启动，轮询间隔: %dms", interval)
		ui.Get().Info("数据存储路径: %s", store.DBPath())
		ui.Get().Info("按 Ctrl+C 停止监听")

		stopCh := make(chan struct{})
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sigCh
			ui.Get().Info("正在停止监听...")
			close(stopCh)
		}()

		onChange := func(event clipboard.ChangeEvent) {
			if !allowDuplicate {
				exists, err := store.Exists(event.Content)
				if err != nil {
					ui.Get().Warn("检查重复失败: %v", err)
				} else if exists {
					return
				}
			}

			clipType := storage.TypeText
			if event.Type == "file" {
				clipType = storage.TypeFile
			}

			record, err := store.Add(clipType, event.Content)
			if err != nil {
				ui.Get().Error("保存记录失败: %v", err)
				return
			}

			preview := clipboard.Truncate(event.Content, 80)
			ui.Get().Success("[%s] 已记录 #%s: %s", record.CreatedAt.Format("15:04:05"), record.ID, preview)
		}

		return mgr.Watch(time.Duration(interval)*time.Millisecond, onChange, stopCh)
	},
}

func init() {
	recordCmd.Flags().IntVarP(&interval, "interval", "i", 500, "剪贴板轮询间隔（毫秒）")
	recordCmd.Flags().BoolVarP(&allowDuplicate, "allow-duplicate", "d", false, "允许记录重复内容")
	rootCmd.AddCommand(recordCmd)
}
