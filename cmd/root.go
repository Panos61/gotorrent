/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gotorrent",
	Short: "A BitTorrent client for inspecting and downloading torrents",
	Long: `gotorrent is a command-line BitTorrent client.

Use it to inspect .torrent metadata, download their contents, and
verify downloaded data against the file's piece hashes.

Run "gotorrent <command> --help" for details on a specific command.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Persistent flags defined here are global to torrent and all its
	// subcommands. Local flags belong on the individual command instead.
}
