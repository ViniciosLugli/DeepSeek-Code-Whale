package app

import (
	"context"
	"sync"
	"time"

	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/agent"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/checkpoint"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/core"
	whalemcp "github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/mcp"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/plugins"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/policy"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/session"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/store"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/tools"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/workflow"
)

const (
	ViewModeDefault = "default"
	ViewModeFocus   = "focus"
)

type Config struct {
	DataDir                  string
	ConfigLoaded             bool
	PermissionDefault        policy.PermissionAction
	PermissionRules          []policy.PermissionRule
	AutoAcceptPermissions    bool
	AutoCompact              bool
	AutoCompactThreshold     float64
	MemoryEnabled            bool
	MemoryMaxChars           int
	MemoryFileOrder          string
	BudgetWarningUSD         float64
	Model                    string
	ModelExplicit            bool
	ReasoningEffort          string
	ThinkingEnabled          bool
	CheckForUpdateOnStartup  bool
	ViewMode                 string
	ShowReasoning            bool
	RetryMaxAttempts         int
	RetryMaxAttemptsExplicit bool
	RetryStreamMaxAttempts   int
	RetryStreamIdleTimeout   time.Duration
	RetryMaxDelay            time.Duration
	MaxParallelSubagents     int
	MCPConfigPath            string
	APIBaseURL               string
	SkillsDisabled           []string
	Plugins                  plugins.ConfigMap
	TrustedWorkflows         []string
}

type StartOptions struct {
	SessionID     string
	ModeOverride  string
	ResumeMenu    bool
	NewSession    bool
	Worktree      WorktreeSession
	ApprovalFunc  policy.ApprovalFunc
	UserInputFunc agent.UserInputFunc
}

type WorktreeSession struct {
	Name               string
	Workspace          string
	Path               string
	Branch             string
	OriginalWorkspace  string
	OriginalBranch     string
	OriginalHeadCommit string
}

type WorktreeExitSummary struct {
	Session      WorktreeSession
	ChangedFiles int
	IgnoredFiles int
	Commits      int
}

type WorktreeExitResult struct {
	Action        string
	Message       string
	BranchWarning string
}

type ResumeChoice struct {
	Index int
	ID    string
}

type App struct {
	ctx                   context.Context
	sessionsDir           string
	workspaceRoot         string
	branch                string
	msgStore              *store.JSONLStore
	toolRegistry          *core.ToolRegistry
	baseToolRegistry      *core.ToolRegistry
	toolset               *tools.Toolset
	baseTools             []core.Tool
	taskTools             []core.Tool
	workflowTools         []core.Tool
	hooks                 []agent.ResolvedHook
	hookStates            agent.HookStates
	hookRunner            *agent.HookRunner
	hookSources           []string
	currentMode           session.Mode
	sessionID             string
	permissionPolicy      policy.RulePolicy
	autoAcceptPermissions bool
	budgetWarningUSD      float64
	cfg                   Config
	model                 string
	reasoningEffort       string
	thinkingEnabled       bool
	contextWindow         int
	mcpManager            *whalemcp.Manager
	pluginManager         *plugins.Manager
	pluginTools           []core.Tool
	pluginAgents          []plugins.AgentDefinition
	checkpoints           *checkpoint.Manager
	workflowManager       *workflow.RunManager
	workflowRunner        *workflow.ScriptRunner
	worktree              WorktreeSession
	mcpInitMu             sync.Mutex
	mcpInitStarted        bool
	// toolMu guards mutable tool/plugin state (pluginManager, pluginTools,
	// toolset, hookRunner) that SetPluginEnabled rewrites while the MCP
	// startup goroutine concurrently reads via refreshMCPTools. Held across
	// the entire refreshMCPTools body so concurrent refreshes serialize and
	// the last one always observes the latest pluginTools.
	toolMu sync.Mutex

	a          *agent.Agent
	apiKey     string
	approvalMu sync.Mutex
	approvalFn policy.ApprovalFunc
	userInput  agent.UserInputFunc
}
