package orchestrator

import "testing"

func TestIsTriggerNodeExcluiAccoesWebhook(t *testing.T) {
	for _, tipo := range []string{"RESPOND_TO_WEBHOOK", "RESPOND_WEBHOOK", "TELEGRAM_SET_WEBHOOK", "TELEGRAM_DELETE_WEBHOOK"} {
		if isTriggerNode(tipo) {
			t.Errorf("%s não é um gatilho", tipo)
		}
	}
	for _, tipo := range []string{"WEBHOOK_TRIGGER", "TRIGGER_WEBHOOK", "TELEGRAM_ON_MESSAGE_WEBHOOK", "MANUAL_TRIGGER", "CRON_TRIGGER"} {
		if !isTriggerNode(tipo) {
			t.Errorf("%s é um gatilho", tipo)
		}
	}
}
