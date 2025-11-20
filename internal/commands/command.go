package commands

import "github.com/bwmarrin/discordgo"

type Command interface {
	Declaration() *discordgo.ApplicationCommand
	CommandHandler() func(*discordgo.Session, *discordgo.InteractionCreate)
	ComponentHandler() map[string]func(*discordgo.Session, *discordgo.InteractionCreate)
	ModalHandler() map[string]func(*discordgo.Session, *discordgo.InteractionCreate)
}
