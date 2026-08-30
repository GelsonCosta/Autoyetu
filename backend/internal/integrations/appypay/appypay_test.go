package appypay

import (
	"context"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

func TestAppyPayDescriptors(t *testing.T) {
	r := node_definition.NewNodeRegistry()
	RegisterWithIcon(r, "https://appypay.co.ao/icon.svg")

	expectedTypes := []string{
		"APPYPAY_SEND_MCX_PUSH",
		"APPYPAY_CREATE_REFERENCE",
		"APPYPAY_GENERATE_QR_CODE",
		"APPYPAY_SEND_UNITEL_MONEY",
		"APPYPAY_GET_CHARGE",
		"APPYPAY_LIST_CHARGES",
		"APPYPAY_REFUND_PAYMENT",
		"APPYPAY_CANCEL_PAYMENT",
		"APPYPAY_ON_PAYMENT_SUCCEEDED",
		"APPYPAY_ON_PAYMENT_FAILED",
		"APPYPAY_ON_PAYMENT_EXPIRED",
		"APPYPAY_ON_PAYMENT_CANCELLED",
		"APPYPAY_ON_REFUND_PROCESSED",
	}

	for _, nodeType := range expectedTypes {
		desc, ok := r.GetDescriptor(nodeType)
		if !ok {
			t.Errorf("descriptor %s not registered in registry", nodeType)
		}
		if desc.Type != nodeType {
			t.Errorf("expected type %s, got %s", nodeType, desc.Type)
		}
		if desc.Icon != "https://appypay.co.ao/icon.svg" {
			t.Errorf("expected icon https://appypay.co.ao/icon.svg, got %s", desc.Icon)
		}
		exec, ok := r.GetExecutor(nodeType)
		if !ok || exec == nil {
			t.Errorf("executor for %s not found or nil", nodeType)
		}
	}
}

func TestAppyPayConfigAndEndpoints(t *testing.T) {
	paramsSandbox := orchestrator.ExecutorParams{
		Data: map[string]any{
			"environment":  "sandbox",
			"clientId":     "test_client_id",
			"clientSecret": "test_client_secret",
			"refKey":       "loja123",
			"gpoKey":       "loja123",
		},
		Context: make(map[string]any),
	}

	cfg, err := resolveAppyPayConfig(paramsSandbox)
	if err != nil {
		t.Fatalf("resolveAppyPayConfig failed: %v", err)
	}

	if cfg.AuthURL != sandboxAuthURL {
		t.Errorf("expected sandboxAuthURL %s, got %s", sandboxAuthURL, cfg.AuthURL)
	}
	if cfg.GatewayURL != sandboxGatewayURL {
		t.Errorf("expected sandboxGatewayURL %s, got %s", sandboxGatewayURL, cfg.GatewayURL)
	}
	if cfg.Resource != sandboxResource {
		t.Errorf("expected sandboxResource %s, got %s", sandboxResource, cfg.Resource)
	}
	if cfg.getRefMethod() != "REF_loja123" {
		t.Errorf("expected REF_loja123, got %s", cfg.getRefMethod())
	}
	if cfg.getGpoMethod() != "GPO_loja123" {
		t.Errorf("expected GPO_loja123, got %s", cfg.getGpoMethod())
	}

	// Test Production resolution
	paramsProd := orchestrator.ExecutorParams{
		Data: map[string]any{
			"environment":  "production",
			"clientId":     "prod_client",
			"clientSecret": "prod_secret",
		},
		Context: make(map[string]any),
	}

	cfgProd, err := resolveAppyPayConfig(paramsProd)
	if err != nil {
		t.Fatalf("resolveAppyPayConfig prod failed: %v", err)
	}

	if cfgProd.AuthURL != prodAuthURL {
		t.Errorf("expected prodAuthURL %s, got %s", prodAuthURL, cfgProd.AuthURL)
	}
	if cfgProd.GatewayURL != prodGatewayURL {
		t.Errorf("expected prodGatewayURL %s, got %s", prodGatewayURL, cfgProd.GatewayURL)
	}
	if cfgProd.Resource != prodResource {
		t.Errorf("expected prodResource %s, got %s", prodResource, cfgProd.Resource)
	}
	if cfgProd.getRefMethod() != "REF_prod_client" {
		t.Errorf("expected fallback REF_prod_client, got %s", cfgProd.getRefMethod())
	}
}

func TestAppyPayWebhookTriggerParsing(t *testing.T) {
	ctx := context.Background()

	webhookPayload := map[string]any{
		"id":                    "ch_998877",
		"merchantTransactionId": "PED-1001",
		"amount":                15000.0,
		"responseStatus": map[string]any{
			"status":     "SUCCESSFUL",
			"successful": true,
			"reference": map[string]any{
				"entity":          "10116",
				"referenceNumber": "123456789",
			},
		},
		"paidAt": "2026-08-30T18:00:00Z",
	}

	params := orchestrator.ExecutorParams{
		Data: map[string]any{
			"variableName": "event",
		},
		Context: map[string]any{
			"event": webhookPayload,
		},
	}

	result, err := ExecuteAppyPayTrigger(ctx, params)
	if err != nil {
		t.Fatalf("ExecuteAppyPayTrigger failed: %v", err)
	}

	eventData, ok := result["event"].(map[string]any)
	if !ok {
		t.Fatalf("expected result under key 'event'")
	}

	if isSucc, ok := eventData["isSuccess"].(bool); !ok || !isSucc {
		t.Errorf("expected isSuccess true, got %v", eventData["isSuccess"])
	}
	if status, ok := eventData["status"].(string); !ok || status != "SUCCESS" {
		t.Errorf("expected normalized status SUCCESS, got %v", eventData["status"])
	}
	if refNum, ok := eventData["referenceNumber"].(string); !ok || refNum != "123456789" {
		t.Errorf("expected referenceNumber 123456789, got %v", eventData["referenceNumber"])
	}
}
