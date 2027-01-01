package channelProvider

import (
	"context"
	"fmt"
	"jellytv-bridge/internal/apis"
	"jellytv-bridge/internal/database"
	"jellytv-bridge/internal/types"
	"net/http"
	"time"
)

type TwitchProvider struct {
	ApplicationUrl string
	TwitchClient   *apis.TwitchClient
	Store          *database.Store
}

func NewTwitchProvider(client *http.Client, config types.MainConfig, store *database.Store) TwitchProvider {
	TwitchClient := apis.NewTwitchClient(client, apis.TwitchConfig{
		TwitchClientId: config.TwitchClientId,
		UserAgent:      config.TwitchUserAgent,
		Codecs:         []string{"h264", "h265", "av1"},
	})

	return TwitchProvider{TwitchClient: TwitchClient, Store: store, ApplicationUrl: config.ApplicationUrl}
}

func (t TwitchProvider) GetPlaylistUrl(channel string) (string, error) {
	playlist, err := t.TwitchClient.GetTwitchStreamPlaylist(context.Background(), channel)
	if err != nil {
		return "", err
	}

	return playlist, nil
}

func (t TwitchProvider) GetEvents(channel string) ([]types.ProgramEntry, error) {
	var programEntries []types.ProgramEntry

	twitchChannel, err := t.TwitchClient.GetTwitchChannel(context.Background(), channel)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if twitchChannel.LiveSteam == nil {
		offlineProgram := types.ProgramEntry{
			Channel:     channel,
			Start:       start,
			Stop:        start.AddDate(0, 0, 1),
			Title:       fmt.Sprintf("%s is Currently Offline", twitchChannel.DisplayName),
			SubTitle:    "",
			Description: fmt.Sprintf("%s is currently offline feel free to check in later", twitchChannel.DisplayName),
			Category:    "",
			IconURL:     twitchChannel.OfflineImageURL,
			Images: []types.ProgramImage{
				{
					Type:   "backdrop",
					Size:   3,
					Orient: "L",
					URL:    twitchChannel.OfflineImageURL,
				}, {
					Type:   "still",
					Size:   3,
					Orient: "L",
					URL:    twitchChannel.OfflineImageURL,
				},
			},
		}

		programEntries = append(programEntries, offlineProgram)
	} else {
		onlineProgram := types.ProgramEntry{
			Channel:     channel,
			Start:       twitchChannel.LiveSteam.CreatedAt,
			Stop:        start.AddDate(0, 0, 1),
			Title:       twitchChannel.LiveSteam.Title,
			SubTitle:    "",
			Description: twitchChannel.Description,
			Category:    twitchChannel.LiveSteam.StreamType,
			IconURL:     twitchChannel.LiveSteam.PreviewImageURL,
			Images: []types.ProgramImage{
				{
					Type:   "backdrop",
					Size:   3,
					Orient: "L",
					URL:    twitchChannel.OfflineImageURL,
				}, {
					Type:   "still",
					Size:   3,
					Orient: "L",
					URL:    twitchChannel.OfflineImageURL,
				},
			},
		}

		programEntries = append(programEntries, onlineProgram)
	}

	return programEntries, nil
}
