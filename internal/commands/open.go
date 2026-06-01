package commands

import runtimecommands "github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/runtime/commands"

func IsOpenCommandLine(line string) bool {
	return runtimecommands.IsOpenCommandLine(line)
}
