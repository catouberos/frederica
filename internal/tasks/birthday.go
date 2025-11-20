package tasks

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/catouberos/frederica/internal/models"
	"github.com/catouberos/frederica/lain"
	"github.com/go-co-op/gocron/v2"
)

const TaskSeiyuuBirthdays = "seiyuu-birthdays"

type birthdayTask struct {
	queries *models.Queries
	lain    lain.Lain
	session *discordgo.Session
}

func NewBirthdayTask(queries *models.Queries, lain lain.Lain, session *discordgo.Session) Task {
	return &birthdayTask{queries, lain, session}
}

func (t *birthdayTask) Name() string {
	return TaskSeiyuuBirthdays
}

func (t *birthdayTask) Schedule(scheduler gocron.Scheduler) error {
	if _, err := scheduler.NewJob(
		gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(22, 00, 00))),
		gocron.NewTask(func(ctx context.Context) error {
			channels, err := t.queries.ListChannelsTasks(ctx, models.ListChannelsTasksParams{
				TaskName: sql.NullString{String: TaskSeiyuuBirthdays, Valid: true},
			})
			if err != nil {
				return err
			}

			data, err := t.build(ctx)
			if err != nil {
				return err
			}

			for _, channel := range channels {
				slog.Debug("Sending seiyuu-birthdays messages...", "channelID", channel.ChannelID)
				if err := t.send(ctx, data, channel.ChannelID); err != nil {
					slog.Error("Failed to send seiyuu-birthdays message", "channelID", channel.ChannelID)
				}
			}

			return nil
		}),
	); err != nil {
		return err
	}

	slog.Info("Created scheduler for seiyuu-messages")

	return nil
}

func (t *birthdayTask) build(ctx context.Context) (*discordgo.MessageSend, error) {
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		return nil, err
	}
	now := time.Now().In(loc)

	month := now.Month()
	day := now.Day()

	birthdays, err := t.lain.GetBirthday(ctx, lain.GetBirthdayParams{
		Month: &month,
		Day:   &day,
	})
	if err != nil {
		return nil, err
	}

	var builder strings.Builder

	fmt.Fprintf(&builder, "## Hôm nay là ngày %d/%d\n", month, day)
	fmt.Fprintf(&builder, "🎂 Xin chúc mừng sinh nhật của...\n\n")

	for _, birthday := range birthdays {
		artist, err := t.lain.GetProfile(ctx, lain.GetProfileParams{
			ID: birthday.ArtistID,
		})
		if err != nil {
			continue
		}

		fmt.Fprintf(&builder, "%s ", artist.Profile.RomajiFullName)
		switch artist.Profile.Sex {
		case 1:
			fmt.Fprint(&builder, "♀️")
		case 2:
			fmt.Fprint(&builder, "♂️")
		}

		fmt.Fprintf(&builder, "\n-# %s", artist.Profile.FullName)

		if len(artist.Twitter) > 0 {
			fmt.Fprint(&builder, " • ")

			for _, twitter := range artist.Twitter {
				fmt.Fprintf(&builder, "[@%s](<https://twitter.com/%s>) ", twitter.ScreenName, twitter.ScreenName)
			}
		}

		fmt.Fprint(&builder, "\n\n")
	}

	components := []discordgo.MessageComponent{
		discordgo.Container{
			Components: []discordgo.MessageComponent{
				discordgo.TextDisplay{
					Content: builder.String(),
				},
			},
		},
	}

	return &discordgo.MessageSend{
		Components: components,
		Flags:      discordgo.MessageFlagsIsComponentsV2,
	}, nil
}

func (t *birthdayTask) send(_ context.Context, data *discordgo.MessageSend, channelID string) error {
	_, err := t.session.ChannelMessageSendComplex(channelID, data)
	if err != nil {
		return err
	}

	return nil

}
