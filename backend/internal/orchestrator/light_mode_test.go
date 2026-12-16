package orchestrator

import "testing"

func TestApplyPersistenceModeLeve(t *testing.T) {
	casos := []struct {
		nome          string
		leve, duravel bool
		opts          ExecutionOptions
		modo          string
		logsLeves     bool
	}{
		{"por omissão", false, false, ExecutionOptions{}, PersistencePostgres, false},
		{"leve numa execução normal", true, false, ExecutionOptions{}, PersistenceInMemory, true},
		{"leve não se aplica a testes do editor", true, false, ExecutionOptions{IsTest: true}, PersistencePostgres, false},
		{"leve não se aplica a execuções parciais", true, false, ExecutionOptions{Mode: "single"}, PersistencePostgres, false},
		{"durável prevalece sobre leve", true, true, ExecutionOptions{}, PersistencePostgres, false},
		{"modo pedido explicitamente mantém-se", true, false, ExecutionOptions{PersistenceMode: PersistenceRedis}, PersistenceRedis, false},
	}
	for _, c := range casos {
		e := NewEngine(nil, 10, 10)
		e.SetLightExecutions(c.leve)
		e.SetDurableSteps(c.duravel)
		o := c.opts
		e.applyPersistenceMode(&o)
		if o.PersistenceMode != c.modo || o.LightLogs != c.logsLeves {
			t.Errorf("%s: modo=%q logsLeves=%v, esperado %q %v", c.nome, o.PersistenceMode, o.LightLogs, c.modo, c.logsLeves)
		}
	}
}
