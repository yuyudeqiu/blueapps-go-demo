package cmd

import (
	"context"

	"github.com/spf13/cobra"

	"bk.tencent.com/golang-demo/pkg/config"
	"bk.tencent.com/golang-demo/pkg/i18n"
	log "bk.tencent.com/golang-demo/pkg/logging"
)

// NewExtractI18nMsgsCmd ...
func NewExtractI18nMsgsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "extract-i18n-msgs",
		Short: "Extract i18n messages from go source code and template",
		Run: func(cmd *cobra.Command, args []string) {
			ctx := context.Background()
			// 加载配置（不需要配置文件）
			_, err := config.Load(ctx, "")
			if err != nil {
				log.Fatalf("failed to load config: %s", err)
			}

			// 初始化 i18n
			i18n.InitMsgMap()
			// 提取 i18n 消息
			if err = i18n.ExtractMessages(); err != nil {
				log.Fatalf("failed to extract i18n messages: %s", err)
			}
			log.Infof(ctx, "extract i18n messages successfully")
			log.Infof(ctx, "placeholder `%s` in %s requires manual replacement", i18n.Placeholder, i18n.MsgFilepath())
		},
	}
}

func init() {
	rootCmd.AddCommand(NewExtractI18nMsgsCmd())
}
