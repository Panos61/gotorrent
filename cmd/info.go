package cmd

import (
	"fmt"
	"gotorrent/internal/engine/metainfo"
	"log"

	"github.com/spf13/cobra"
)

// infoCmd represents the info command
var infoCmd = &cobra.Command{
	Use:   "info <file.torrent>",
	Short: "Display metadata about a .torrent file",
	Long: `Parse a .torrent file and print its metadata, including the tracker
announce URL, the name and total length of the content, the piece
length, and the number of piece hashes.

Example:
  gotorrent info ubuntu-26.04-desktop-arm64.iso.torrent`,
	Run: func(cmd *cobra.Command, args []string) {
		// /Users/panos/Downloads/ubuntu-26.04-desktop-arm64.iso.torrent
		meta, err := metainfo.Parse(args[0])
		if err != nil {
			log.Println(err)
			return
		}

		fmt.Println("announce:    ", meta.AnnounceURL)
		fmt.Println("name:        ", meta.Info.Name)
		fmt.Println("length:      ", meta.Info.Length)
		fmt.Println("piece length:", meta.Info.PieceLength)
		fmt.Println("pieces:      ", len(meta.Info.Pieces)/20)
		fmt.Println("info hash:   ", meta.Hash)
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}
