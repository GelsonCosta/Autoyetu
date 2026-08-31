package appypay

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	json "github.com/goccy/go-json"
)

// setupMockAppyPayServer creates a mock HTTP server simulating official AppyPay Azure AD auth and v2.0 Gateway /charges endpoints
func setupMockAppyPayServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// 1. OAuth2 Token endpoint (Microsoft Azure AD)
		if strings.Contains(r.URL.Path, "/oauth2/token") || r.URL.Path == "/oauth2/token" {
			_ = r.ParseForm()
			grantType := r.FormValue("grant_type")
			if grantType != "client_credentials" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"unsupported_grant_type"}`))
				return
			}
			tokenResp := map[string]any{
				"token_type":   "Bearer",
				"expires_in":   3600,
				"access_token": "mock_appypay_jwt_token_xyz_12345",
				"resource":     "2aed7612-de64-46b5-9e59-1f48f8902d14",
			}
			data, _ := json.Marshal(tokenResp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// Verify Authorization Header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
			return
		}

		// 2. POST /charges/cancel or POST /charges/{id}/cancel
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/cancel") {
			resp := map[string]any{
				"id":     "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"status": "CANCELLED",
				"responseStatus": map[string]any{
					"successful": true,
					"status":     "Success",
					"message":    "Transação cancelada com sucesso",
				},
			}
			data, _ := json.Marshal(resp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// 3. POST /charges/refund or POST /charges/{id}/refund
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/refund") {
			resp := map[string]any{
				"id":           "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"status":       "REFUNDED",
				"refundAmount": 15000.0,
				"responseStatus": map[string]any{
					"successful": true,
					"status":     "Success",
					"message":    "Reembolso processado com sucesso",
				},
			}
			data, _ := json.Marshal(resp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// 4. POST /charges (Create Reference, MCX Push, Unitel Money, QR Code)
		if r.Method == http.MethodPost && r.URL.Path == "/charges" {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)

			amount := body["amount"]
			merchantTxID := body["merchantTransactionId"]
			paymentMethod, _ := body["paymentMethod"].(string)

			resp := map[string]any{
				"id":                    "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"merchantTransactionId": merchantTxID,
				"amount":                amount,
				"currency":              "AOA",
				"paymentMethod":         paymentMethod,
				"status":                "PENDING",
				"qrCode":                "00020101021226480010ao.gov.bna520400005303986540510.005802AO5908APPYPAY6006LUANDA62170513REF9876543216304ABCD",
				"qrCodeBase64":          "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
				"responseStatus": map[string]any{
					"successful": true,
					"status":     "Success",
					"code":       101,
					"message":    "The request has been accepted for processing.",
					"source":     "REF",
					"reference": map[string]any{
						"referenceNumber": "987654321",
						"dueDate":         "2026-12-31T23:59:59",
						"entity":          "00123",
					},
				},
			}

			// If GPO (MCX Express)
			if strings.HasPrefix(paymentMethod, "GPO_") {
				resp["status"] = "PENDING"
				resp["responseStatus"] = map[string]any{
					"successful": true,
					"status":     "Success",
					"code":       100,
					"message":    "Notificação push enviada para o terminal Multicaixa Express",
				}
			}

			data, _ := json.Marshal(resp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// 5. GET /charges/{id} (Get Charge / Status)
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/charges/") {
			id := strings.TrimPrefix(r.URL.Path, "/charges/")
			resp := map[string]any{
				"id":                    id,
				"merchantTransactionId": "PED-9901",
				"amount":                15000.0,
				"currency":              "AOA",
				"status":                "SUCCESS",
				"responseStatus": map[string]any{
					"successful": true,
					"status":     "Success",
					"message":    "Pagamento liquidado com sucesso",
					"reference": map[string]any{
						"entity":          "00123",
						"referenceNumber": "987654321",
					},
				},
			}
			data, _ := json.Marshal(resp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		// 6. GET /charges (List Charges)
		if r.Method == http.MethodGet && r.URL.Path == "/charges" {
			resp := map[string]any{
				"data": []any{
					map[string]any{
						"id":     "50625c7f-894b-410b-9ee8-6ef958a534d9",
						"amount": 25000.0,
						"status": "SUCCESS",
					},
				},
				"total": 1,
			}
			data, _ := json.Marshal(resp)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}

		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"Not Found"}`))
	}))
}

func TestExecuteActionNodes(t *testing.T) {
	server := setupMockAppyPayServer(t)
	defer server.Close()

	ctx := context.Background()

	// Base credentials pointing to mock server
	baseCreds := map[string]any{
		"environment":  "sandbox",
		"clientId":     "mock_client_id",
		"clientSecret": "mock_client_secret",
		"refKey":       "loja123",
		"gpoKey":       "loja123",
		"ummKey":       "loja123",
		"authUrl":      server.URL + "/oauth2/token",
		"gatewayUrl":   server.URL,
	}

	initialCtx := orchestrator.WorkflowContext{
		"order": map[string]any{
			"id":     "PED-9901",
			"amount": 25000.0,
			"phone":  "900000000",
		},
	}

	// -------------------------------------------------------------------------
	// 1. Test APPYPAY_CREATE_REFERENCE (Geração de Entidade e Referência Multicaixa)
	// -------------------------------------------------------------------------
	t.Run("ExecuteCreateReference", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":           baseCreds["environment"],
				"clientId":              baseCreds["clientId"],
				"clientSecret":          baseCreds["clientSecret"],
				"refKey":                baseCreds["refKey"],
				"authUrl":               baseCreds["authUrl"],
				"gatewayUrl":            baseCreds["gatewayUrl"],
				"amount":                "{{ order.amount }}",
				"merchantTransactionId": "{{ order.id }}",
				"description":           "Pagamento de Encomenda #9901",
				"expiryMinutes":         1440,
				"variableName":          "refResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteCreateReference(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteCreateReference failed: %v", err)
		}

		refData, ok := out["refResult"].(map[string]any)
		if !ok {
			t.Fatalf("refResult not found in output context: %+v", out)
		}

		if refData["entity"] != "00123" {
			t.Errorf("expected entity 00123, got %v", refData["entity"])
		}
		if refData["referenceNumber"] != "987654321" {
			t.Errorf("expected referenceNumber 987654321, got %v", refData["referenceNumber"])
		}
		if refData["status"] != "PENDING" {
			t.Errorf("expected status PENDING, got %v", refData["status"])
		}
	})

	// -------------------------------------------------------------------------
	// 2. Test APPYPAY_SEND_MCX_PUSH (Multicaixa Express Push)
	// -------------------------------------------------------------------------
	t.Run("ExecuteSendMCXPush", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":           baseCreds["environment"],
				"clientId":              baseCreds["clientId"],
				"clientSecret":          baseCreds["clientSecret"],
				"gpoKey":                baseCreds["gpoKey"],
				"authUrl":               baseCreds["authUrl"],
				"gatewayUrl":            baseCreds["gatewayUrl"],
				"phone":                 "{{ order.phone }}",
				"amount":                "{{ order.amount }}",
				"merchantTransactionId": "{{ order.id }}-MCX",
				"variableName":          "mcxPushResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteSendMCXPush(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteSendMCXPush failed: %v", err)
		}

		mcxData, ok := out["mcxPushResult"].(map[string]any)
		if !ok {
			t.Fatalf("mcxPushResult not found in output context: %+v", out)
		}

		if mcxData["status"] != "PENDING" {
			t.Errorf("expected status PENDING, got %v", mcxData["status"])
		}
	})

	// -------------------------------------------------------------------------
	// 3. Test APPYPAY_GET_CHARGE (Consultar Detalhes e Estado da Cobrança)
	// -------------------------------------------------------------------------
	t.Run("ExecuteGetCharge", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":  baseCreds["environment"],
				"clientId":     baseCreds["clientId"],
				"clientSecret": baseCreds["clientSecret"],
				"authUrl":      baseCreds["authUrl"],
				"gatewayUrl":   baseCreds["gatewayUrl"],
				"chargeId":     "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"variableName": "chargeResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteGetCharge(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteGetCharge failed: %v", err)
		}

		chargeData, ok := out["chargeResult"].(map[string]any)
		if !ok {
			t.Fatalf("chargeResult not found: %+v", out)
		}

		if chargeData["id"] != "50625c7f-894b-410b-9ee8-6ef958a534d9" {
			t.Errorf("expected charge id matching, got %v", chargeData["id"])
		}
	})

	// -------------------------------------------------------------------------
	// 6. Test APPYPAY_LIST_CHARGES (Listar Cobranças)
	// -------------------------------------------------------------------------
	t.Run("ExecuteListCharges", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":  baseCreds["environment"],
				"clientId":     baseCreds["clientId"],
				"clientSecret": baseCreds["clientSecret"],
				"authUrl":      baseCreds["authUrl"],
				"gatewayUrl":   baseCreds["gatewayUrl"],
				"status":       "all",
				"limit":        10,
				"variableName": "listResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteListCharges(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteListCharges failed: %v", err)
		}

		listData, ok := out["listResult"].(map[string]any)
		if !ok {
			t.Fatalf("listResult not found: %+v", out)
		}

		if listData["total"] != 1.0 && listData["total"] != 1 {
			t.Errorf("expected total 1, got %v", listData["total"])
		}
	})

	// -------------------------------------------------------------------------
	// 7. Test APPYPAY_CANCEL_PAYMENT (Cancelar Cobrança Pendente)
	// -------------------------------------------------------------------------
	t.Run("ExecuteCancelPayment", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":   baseCreds["environment"],
				"clientId":      baseCreds["clientId"],
				"clientSecret":  baseCreds["clientSecret"],
				"authUrl":       baseCreds["authUrl"],
				"gatewayUrl":    baseCreds["gatewayUrl"],
				"transactionId": "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"variableName":  "cancelResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteCancelPayment(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteCancelPayment failed: %v", err)
		}

		cancelData, ok := out["cancelResult"].(map[string]any)
		if !ok {
			t.Fatalf("cancelResult not found: %+v", out)
		}

		if cancelData["status"] != "CANCELLED" {
			t.Errorf("expected status CANCELLED, got %v", cancelData["status"])
		}
	})

	// -------------------------------------------------------------------------
	// 8. Test APPYPAY_REFUND_PAYMENT (Estornar / Reembolsar Cobrança)
	// -------------------------------------------------------------------------
	t.Run("ExecuteRefundPayment", func(t *testing.T) {
		params := orchestrator.ExecutorParams{
			Data: map[string]any{
				"environment":   baseCreds["environment"],
				"clientId":      baseCreds["clientId"],
				"clientSecret":  baseCreds["clientSecret"],
				"authUrl":       baseCreds["authUrl"],
				"gatewayUrl":    baseCreds["gatewayUrl"],
				"transactionId": "50625c7f-894b-410b-9ee8-6ef958a534d9",
				"amount":        15000.0,
				"variableName":  "refundResult",
			},
			Context: initialCtx,
		}

		out, err := ExecuteRefundPayment(ctx, params)
		if err != nil {
			t.Fatalf("ExecuteRefundPayment failed: %v", err)
		}

		refundData, ok := out["refundResult"].(map[string]any)
		if !ok {
			t.Fatalf("refundResult not found: %+v", out)
		}

		if refundData["status"] != "REFUNDED" {
			t.Errorf("expected status REFUNDED, got %v", refundData["status"])
		}
	})
}
