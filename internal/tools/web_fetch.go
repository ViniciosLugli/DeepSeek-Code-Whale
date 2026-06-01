package tools

import (
	"context"

	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/core"
)

func (b *Toolset) webFetch(ctx context.Context, call core.ToolCall) (core.ToolResult, error) {
	return b.runWebFetch(ctx, call)
}
