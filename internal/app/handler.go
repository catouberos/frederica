package app

import (
	"log/slog"
	"maps"

	"github.com/bwmarrin/discordgo"
	"github.com/catouberos/frederica/internal/commands"
	"github.com/catouberos/frederica/internal/tasks"
)

func (a *app) Schedule() error {
	if err := tasks.NewBirthdayTask(a.queries, a.lain, a.session).Schedule(a.scheduler); err != nil {
		return err
	}

	return nil
}

func (a *app) HandleCommands() error {
	commands := []commands.Command{
		commands.NewSubscribeCommand(a.queries, a.lain, a.session),
	}

	commandHandlers := make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate))
	componentHandlers := make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate))
	modalHandlers := make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate))

	a.Session().AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		slog.Info("Logged in!", "username", s.State.User.Username, "discriminator", s.State.User.Discriminator)

		for _, command := range commands {
			_, err := a.Session().ApplicationCommandCreate(a.Session().State.User.ID, "", command.Declaration())
			if err != nil {
				slog.Error("Cannot create command", "name", command.Declaration().Name, "error", err)
				continue
			}
			slog.Info("Successfully create command", "name", command.Declaration().Name)

			// only populate commands on success creation
			if handler := command.CommandHandler(); handler != nil {
				commandHandlers[command.Declaration().Name] = command.CommandHandler()
			}

			if handlers := command.ComponentHandler(); handlers != nil {
				maps.Copy(componentHandlers, handlers)
			}

			if handlers := command.ModalHandler(); handlers != nil {
				maps.Copy(modalHandlers, handlers)
			}
		}
	})

	a.Session().AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		itype := i.Type
		slog.Debug("Received interaction", "type", itype)

		switch itype {
		case discordgo.InteractionApplicationCommand:
			name := i.ApplicationCommandData().Name
			h, ok := commandHandlers[name]
			if ok {
				h(s, i)
				return
			}
			slog.Info("Unimplemented command", "name", name)
		case discordgo.InteractionMessageComponent:
			customID := i.MessageComponentData().CustomID
			if h, ok := componentHandlers[customID]; ok {
				h(s, i)
			}
			slog.Info("Unimplemented component", "id", customID)
		case discordgo.InteractionModalSubmit:
			customID := i.ModalSubmitData().CustomID
			if h, ok := modalHandlers[customID]; ok {
				h(s, i)
			}
		default:
			slog.Info("Unimplemented interaction type", "type", itype)
		}

	})

	return nil
}
