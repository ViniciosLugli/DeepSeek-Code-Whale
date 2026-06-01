package agent

import (
	"context"

	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/core"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/policy"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/store"
	"github.com/ViniciosLugli/DeepSeek-Code-Whale/internal/telemetry"
)

func (a *Agent) ensureApprovalCacheLoaded(ctx context.Context, sessionID string) {
	if a.approvalCache.IsLoaded(sessionID) {
		return
	}
	as, ok := a.store.(store.ApprovalStore)
	if !ok {
		a.approvalCache.SetLoaded(sessionID)
		return
	}
	keys, err := as.GetApprovals(ctx, sessionID)
	if err == nil {
		a.approvalCache.Merge(sessionID, keys)
	}
	a.approvalCache.SetLoaded(sessionID)
}

func (a *Agent) persistApproval(ctx context.Context, sessionID, key string) {
	a.persistApprovals(ctx, sessionID, []string{key})
}

func (a *Agent) persistApprovals(ctx context.Context, sessionID string, keys []string) {
	as, ok := a.store.(store.ApprovalStore)
	if !ok {
		return
	}
	for _, key := range keys {
		_ = as.GrantApproval(ctx, sessionID, key)
	}
}

func (a *Agent) grantApprovals(ctx context.Context, sessionID string, call core.ToolCall, key string, keys []string, events chan<- AgentEvent) bool {
	a.approvalCache.GrantAll(sessionID, keys)
	a.persistApprovals(ctx, sessionID, keys)
	a.recordApprovalEvent(telemetry.ApprovalEvent{
		Session:    sessionID,
		ToolCallID: call.ID,
		Tool:       call.Name,
		Event:      approvalEventGrantPersisted,
		Key:        key,
		Keys:       keys,
		Scope:      policy.ApprovalScope(call),
	})
	if events != nil {
		return sendAgentEvent(ctx, events, AgentEvent{
			Type: AgentEventTypeToolApprovalGranted,
			ApprovalGrant: &ToolApprovalGranted{
				SessionID:  sessionID,
				ToolCallID: call.ID,
				ToolName:   call.Name,
				Key:        key,
				Keys:       keys,
			},
		})
	}
	return true
}
