package ai_agent_test

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator/core/ai/ai_agent"
)

func TestGetAIAgentDescriptor(t *testing.T) {
	desc := ai_agent.GetAIAgentDescriptor("bot")

	if desc.Type != "AI_AGENT" {
		t.Errorf("expected type AI_AGENT, got %s", desc.Type)
	}
	if desc.Category != "action" {
		t.Errorf("expected category action, got %s", desc.Category)
	}
	if desc.RootCategoryID != "ai" {
		t.Errorf("expected rootCategoryID ai, got %s", desc.RootCategoryID)
	}

	foundTimeout := false
	foundBudget := false
	for _, prop := range desc.Properties {
		if prop.Name == "timeout" {
			foundTimeout = true
			if prop.Default != 300 {
				t.Errorf("expected default timeout 300s, got %v", prop.Default)
			}
		}
		if prop.Name == "maxBudgetTokens" {
			foundBudget = true
			if prop.Default != 50000 {
				t.Errorf("expected default maxBudgetTokens 50000, got %v", prop.Default)
			}
		}
	}

	if !foundTimeout {
		t.Errorf("expected timeout property in AIAgent descriptor")
	}
	if !foundBudget {
		t.Errorf("expected maxBudgetTokens property in AIAgent descriptor")
	}
}
