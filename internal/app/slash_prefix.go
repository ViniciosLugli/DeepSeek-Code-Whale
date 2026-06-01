package app

import appcommands "github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/commands"

func expandUniqueSlashPrefix(line string) string {
	return appcommands.ExpandUniqueSlashPrefix(line, CommandsHelp, "/mcp")
}

func parseSlashCommands(help string) []string {
	return appcommands.SlashCommandNames("/mcp")
}
