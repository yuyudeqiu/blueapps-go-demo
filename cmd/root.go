package cmd

import (
	"context"

	"github.com/spf13/cobra"

	log "bk.tencent.com/golang-demo/pkg/logging"
)

var rootCmd = &cobra.Command{
	Use:   "golang-demo",
	Short: "Golang Gin Template V2",
	Run: func(cmd *cobra.Command, args []string) {
		log.Info(context.Background(), "welcome to use golang-demo, use `golang-demo -h` for help")
	},
}

// Execute ...
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err.Error())
	}
}
