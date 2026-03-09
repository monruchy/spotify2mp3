package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/zmb3/spotify"
	"golang.org/x/oauth2/clientcredentials"
)

type Config struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func loadConfig() Config {

	file, err := os.Open("config.json")
	if err != nil {
		panic("config.json not found")
	}

	defer file.Close()

	var config Config

	json.NewDecoder(file).Decode(&config)

	return config
}

func downloadMP3(query string) {

	search := "ytsearch1:" + query

	cmd := exec.Command(
		"yt-dlp",
		search,
		"-x",
		"--audio-format", "mp3",
		"--audio-quality", "0",
		"--embed-thumbnail",
		"--add-metadata",
		"--convert-thumbnails", "jpg",
		"-o", "%(artist)s - %(title)s.%(ext)s",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()

	if err != nil {
		fmt.Println("Download error:", query)
	}
}

func getPlaylistID(url string) string {

	parts := strings.Split(url, "/")

	id := parts[len(parts)-1]

	if strings.Contains(id, "?") {

		id = strings.Split(id, "?")[0]
	}

	return id
}

func main() {

	if len(os.Args) < 2 {

		fmt.Println("Usage:")
		fmt.Println("spotify2mp3 <playlist_url>")
		return
	}

	playlistURL := os.Args[1]

	config := loadConfig()

	authConfig := &clientcredentials.Config{

		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		TokenURL:     spotify.TokenURL,
	}

	token, err := authConfig.Token(context.Background())

	if err != nil {
		panic(err)
	}

	client := spotify.Authenticator{}.NewClient(token)

	playlistID := getPlaylistID(playlistURL)

	fmt.Println("Fetching playlist...")

	playlist, err := client.GetPlaylist(spotify.ID(playlistID))

	if err != nil {
		panic(err)
	}

	fmt.Println("Songs found:", len(playlist.Tracks.Tracks))

	for _, item := range playlist.Tracks.Tracks {

		track := item.Track

		name := track.Name
		artist := track.Artists[0].Name

		query := name + " " + artist

		fmt.Println("Downloading:", query)

		downloadMP3(query)
	}

	fmt.Println("Done!")
}
