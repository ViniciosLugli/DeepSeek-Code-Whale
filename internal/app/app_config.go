package app

import (
	"time"

	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/defaults"
	llmretry "github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/llm/retry"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/policy"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/store"
)

func DefaultConfig() Config {
	return Config{
		DataDir:                 store.DefaultDataDir(),
		PermissionDefault:       policy.PermissionAllow,
		PermissionRules:         policy.DefaultRules(),
		AutoCompact:             true,
		AutoCompactThreshold:    defaults.DefaultAutoCompactThreshold,
		MemoryEnabled:           true,
		MemoryMaxChars:          defaults.DefaultMemoryMaxChars,
		MemoryFileOrder:         defaults.DefaultMemoryFileOrderCSV,
		Model:                   defaults.DefaultModel,
		ReasoningEffort:         defaults.DefaultReasoningEffort,
		ThinkingEnabled:         defaults.DefaultThinkingEnabled,
		CheckForUpdateOnStartup: true,
		ViewMode:                ViewModeDefault,
		ShowReasoning:           false,
		RetryMaxAttempts:        llmretry.DefaultPolicy().MaxAttempts,
		RetryStreamMaxAttempts:  6,
		RetryStreamIdleTimeout:  90 * time.Second,
		RetryMaxDelay:           llmretry.DefaultPolicy().MaxDelay,
	}
}
