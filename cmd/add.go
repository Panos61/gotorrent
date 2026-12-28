package cmd

import (
	"fmt"
	"gotorrent/internal/engine/metainfo"
	"gotorrent/internal/engine/p2p"
	"gotorrent/internal/engine/tracker"
	"io"
	"log"
	"net/http"

	"github.com/spf13/cobra"
)

// infoCmd represents the info command
var downloadCmd = &cobra.Command{
	Use:   "add <file.torrent>",
	Short: "Download the content described by a .torrent file",
	Long: `Parse a .torrent file, connect to its tracker and peers, and download
the content to disk.

Example:
  gotorrent add ubuntu-26.04-desktop-arm64.iso.torrent`,
	Run: func(cmd *cobra.Command, args []string) {
		meta, err := metainfo.Parse(args[0])
		if err != nil {
			log.Println(err)
			return
		}

		td := tracker.NewClient(meta.AnnounceURL, meta.InfoHash, p2p.GenerateID())
		client := &http.Client{}

		url, err := td.BuildAnnounceURL(tracker.Progress{
			Left:  int(meta.Info.Length),
			Event: tracker.EventStarted,
		})
		if err != nil {
			log.Println("failed to build announce URL")
			return
		}
		fmt.Println("URL", url)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Println("failed to create request")
			return
		}

		req.Header.Add("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			log.Println("failed to make request")
			return
		}
		body, _ := io.ReadAll(resp.Body)

		fmt.Println("resp", string(body))

		defer resp.Body.Close()
	},
}

func init() {
	rootCmd.AddCommand(downloadCmd)
}
