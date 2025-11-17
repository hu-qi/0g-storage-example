package cmd

import "github.com/spf13/cobra"

var uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload files to 0g storage",
	Run: func(cmd *cobra.Command, args []string) {
		// Implementation for uploading files goes here
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}
