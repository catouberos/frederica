package commands

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/catouberos/frederica/internal/models"
	"github.com/catouberos/frederica/internal/tasks"
	"github.com/catouberos/frederica/lain"
)

type subscribeCommand struct {
	queries *models.Queries
	lain    lain.Lain
	session *discordgo.Session
}

func NewSubscribeCommand(queries *models.Queries, lain lain.Lain, session *discordgo.Session) Command {
	return &subscribeCommand{queries, lain, session}
}

func (c *subscribeCommand) Declaration() *discordgo.ApplicationCommand {
	var permissionManageGuild int64 = discordgo.PermissionManageGuild

	return &discordgo.ApplicationCommand{
		Name:                     "subscription",
		Description:              "Manage subscription to a message stream",
		DefaultMemberPermissions: &permissionManageGuild,
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "add",
				Description: "Add a channel to a message stream",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "remove",
				Description: "Remove a channel from a message stream",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        "list",
				Description: "List subscribed message stream for current server",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
		},
	}
}

func (c *subscribeCommand) CommandHandler() func(*discordgo.Session, *discordgo.InteractionCreate) {
	return func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
		options := interaction.ApplicationCommandData().Options
		if len(options) < 1 {
			slog.Error("Unhandled command options", "command", c.Declaration().Name)
			if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseModal,
				Data: &discordgo.InteractionResponseData{
					Content: "Đã có lỗi xảy ra",
				},
			}); err != nil {
				slog.Error("Cannot send error message", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID)
			}
		}

		var handler func(*discordgo.Session, *discordgo.InteractionCreate)

		switch name := options[0].Name; name {
		case "add":
			handler = c.addHandler
		case "remove":
			handler = c.removeHandler
		case "list":
			handler = c.listHandler
		default:
			handler = func(*discordgo.Session, *discordgo.InteractionCreate) {
				slog.Error("Unhandled subcommand name", "name", name)
			}
		}

		handler(session, interaction)
	}
}

func (c *subscribeCommand) addHandler(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			Title:    "Đăng ký nhận tin nhắn",
			Flags:    discordgo.MessageFlagsIsComponentsV2,
			CustomID: "subscription-add",
			Components: []discordgo.MessageComponent{
				discordgo.Label{
					Label: "Chọn loại tin",
					Component: discordgo.SelectMenu{
						CustomID: "subscription-add-subscribe-task",
						Options: []discordgo.SelectMenuOption{
							{
								Label: "Seiyuu Birthdays",
								Value: tasks.TaskSeiyuuBirthdays,
								Emoji: &discordgo.ComponentEmoji{Name: "🎂"},
							},
						},
					},
				},
				discordgo.Label{
					Label: "Chọn kênh nhận tin nhắn",
					Component: discordgo.SelectMenu{
						MenuType: discordgo.ChannelSelectMenu,
						CustomID: "subscription-add-subscribe-channel",
					},
				},
			},
		},
	}); err != nil {
		slog.Error("Cannot response to interaction", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID, "error", err)
	}
}

func (c *subscribeCommand) removeHandler(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	channelstasks, err := c.queries.ListChannelsTasks(ctx, models.ListChannelsTasksParams{
		ServerID: sql.NullString{String: interaction.GuildID, Valid: true},
	})
	if err != nil {
		if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Đã có lỗi xảy ra",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		}); err != nil {
			slog.Error("Cannot response to interaction", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID, "error", err)
		}
	}

	options := make([]discordgo.SelectMenuOption, len(channelstasks))
	for i, channeltask := range channelstasks {
		channelName := channeltask.ChannelID

		channel, err := session.Channel(channeltask.ChannelID, discordgo.WithContext(ctx))
		if err == nil {
			channelName = channel.Name
		}

		option := discordgo.SelectMenuOption{
			Label: fmt.Sprintf("#%s - %s", channelName, channeltask.TaskName),
			Value: fmt.Sprint(channeltask.ID),
		}
		options[i] = option
	}

	if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Hủy đăng ký nhận tin nhắn",
			Flags:   discordgo.MessageFlagsEphemeral,
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: []discordgo.MessageComponent{
						discordgo.SelectMenu{
							CustomID:    "subscription-remove-subscribe-channel",
							Placeholder: "Chọn kênh hủy nhận tin nhắn",
							Options:     options,
						},
					},
				},
			},
		},
	}); err != nil {
		slog.Error("Cannot response to interaction", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID, "error", err)
	}
}

func (c *subscribeCommand) listHandler(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	channelstasks, err := c.queries.ListChannelsTasks(ctx, models.ListChannelsTasksParams{
		ServerID: sql.NullString{String: interaction.GuildID, Valid: true},
	})
	if err != nil {
		if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Đã có lỗi xảy ra",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		}); err != nil {
			slog.Error("Cannot response to interaction", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID, "error", err)
		}
	}

	var builder strings.Builder

	for i, channeltask := range channelstasks {
		fmt.Fprintf(&builder, "%d. <#%s> - %s\n", i+1, channeltask.ChannelID, channeltask.TaskName)
	}

	if err := session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: builder.String(),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	}); err != nil {
		slog.Error("Cannot response to interaction", "id", interaction.ID, "channel", interaction.ChannelID, "server", interaction.GuildID, "error", err)
	}
}

func (c *subscribeCommand) ComponentHandler() map[string]func(*discordgo.Session, *discordgo.InteractionCreate) {
	return map[string]func(*discordgo.Session, *discordgo.InteractionCreate){
		"subscription-remove-subscribe-channel": func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			rawID := interaction.MessageComponentData().Values[0]
			id, err := strconv.ParseInt(rawID, 10, 64)
			if err != nil {
				slog.Error("Cannot parse channel ID", "error", err)
				return
			}

			if err := c.queries.RemoveChannelTask(ctx, id); err != nil {
				slog.Error("Cannot create job", "error", err)
				session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Flags:   discordgo.MessageFlagsEphemeral,
						Content: "Không thể hủy đăng ký, đã có lỗi xảy ra.",
					},
				}, discordgo.WithContext(ctx))
				return
			}

			session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags:   discordgo.MessageFlagsEphemeral,
					Content: "Hủy đăng ký thành công!",
				},
			}, discordgo.WithContext(ctx))
		},
	}
}

func (c *subscribeCommand) ModalHandler() map[string]func(*discordgo.Session, *discordgo.InteractionCreate) {
	return map[string]func(*discordgo.Session, *discordgo.InteractionCreate){
		"subscription-add": func(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			task := interaction.ModalSubmitData().Components[0].(*discordgo.Label).Component.(*discordgo.SelectMenu).Values[0]
			channelID := interaction.ModalSubmitData().Components[1].(*discordgo.Label).Component.(*discordgo.SelectMenu).Values[0]
			guildID := interaction.GuildID

			if _, err := c.queries.CreateChannelTask(ctx, models.CreateChannelTaskParams{
				TaskName:  task,
				ChannelID: channelID,
				ServerID:  guildID,
			}); err != nil {
				slog.Error("Cannot create channel task", "error", err)
				session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Flags:   discordgo.MessageFlagsEphemeral,
						Content: "Không thể đăng ký, đã có lỗi xảy ra.",
					},
				}, discordgo.WithContext(ctx))
				return
			}

			session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Flags:   discordgo.MessageFlagsEphemeral,
					Content: "Đăng ký thành công!",
				},
			}, discordgo.WithContext(ctx))
		},
	}
}
