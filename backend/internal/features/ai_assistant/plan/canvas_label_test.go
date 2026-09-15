package plan

import "testing"

// TestCanvasLabelFitsTheNodeBox pins the case that reached the canvas: a model asked to change an
// existing step wrote the whole justification into the step's "purpose", and the node drew it.
func TestCanvasLabelFitsTheNodeBox(t *testing.T) {
	purpose := "Criar a cobrança por GPO na AppyPay (Sandbox), distinguida da referência pela descrição " +
		"e pelo identificador de comerciante 'GPO-<carimbo>'. O catálogo não expõe nó dedicado a GPO, pelo " +
		"que se usa a operação de criação de cobrança da AppyPay com os campos que o nó declara; o endpoint " +
		"dedicado, se existir terá de ser confirmado no contrato da conta"

	short, full := canvasLabel(purpose)

	if len([]rune(short)) > maxCanvasLabelRunes+1 {
		t.Errorf("a etiqueta tem de caber no nó, obtive %d caracteres: %q", len([]rune(short)), short)
	}
	if full != purpose {
		t.Error("o texto original tem de ser devolvido para não se perder")
	}
	if short == "" {
		t.Error("uma etiqueta vazia não serve")
	}
	t.Logf("etiqueta: %q", short)
}

func TestCanvasLabelLeavesShortNamesAlone(t *testing.T) {
	for _, label := range []string{
		"Criar cobrança GPO",
		"Enviar email ao cliente",
		"Validar resposta da API",
	} {
		short, full := canvasLabel(label)
		if short != label || full != "" {
			t.Errorf("%q: não devia ser tocado, obtive %q / %q", label, short, full)
		}
	}
}

func TestCanvasLabelKeepsTheFirstSentence(t *testing.T) {
	short, full := canvasLabel("Enviar recibo ao cliente. O cliente preferiu email em vez de SMS.")
	if short != "Enviar recibo ao cliente" {
		t.Errorf("esperava a primeira frase como etiqueta, obtive %q", short)
	}
	if full == "" {
		t.Error("o texto completo tem de ser preservado")
	}
}
