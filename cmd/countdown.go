/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// countdownCmd represents the context command
var countdownCmd = &cobra.Command{
	Use:     "countdown",
	Aliases: []string{"cd"},
	Short:   "Create Countdowns",
	Run: func(cmd *cobra.Command, args []string) {
	},
}

func init() {
	RootCmd.AddCommand(countdownCmd)
}

func
