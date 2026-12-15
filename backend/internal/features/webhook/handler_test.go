package webhook

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// doisNos é o cenário que expõe o bug: dois nós de webhook no mesmo workflow, um com caminho
// escrito à mão e outro com o caminho derivado do ID.
func doisNos() (map[string]WebhookNodeSettings, map[string]string) {
	settings := map[string]WebhookNodeSettings{
		"node-a": {NodeID: "node-a", WebhookPath: "node-a", HTTPMethod: "POST"},
		"node-b": {NodeID: "node-b", WebhookPath: "vendas", HTTPMethod: "GET"},
	}
	paths := map[string]string{
		"node-a": "node-a",
		"vendas": "node-b",
	}
	return settings, paths
}

func TestResolveWebhookNodeByPath(t *testing.T) {
	settings, paths := doisNos()

	cases := []struct {
		name       string
		requested  string
		wantNodeID string
		wantMethod string
	}{
		{"caminho escrito à mão", "vendas", "node-b", "GET"},
		{"caminho derivado do ID do nó", "node-a", "node-a", "POST"},
		// O URL que fica registado no bot do Telegram é "tg-{nodeId}"; o ID do nó está lá dentro
		// e é por isso que este atalho não depende de o mapa de caminhos estar fresco.
		{"atalho do telegram", "tg-node-b", "node-b", "GET"},
		{"atalho do whatsapp", "wa-node-a", "node-a", "POST"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, err := resolveWebhookNode(settings, paths, tc.requested)
			if err != nil {
				t.Fatalf("não devia falhar: %v", err)
			}
			if st.NodeID != tc.wantNodeID {
				t.Errorf("nó: esperava %q, veio %q", tc.wantNodeID, st.NodeID)
			}
			if st.HTTPMethod != tc.wantMethod {
				t.Errorf("método: esperava %q, veio %q", tc.wantMethod, st.HTTPMethod)
			}
		})
	}
}

// O bug que isto corrige: sem caminho, o handler ficava com a primeira entrada de `settings` — um
// map Go, cuja ordem de iteração é aleatorizada. O mesmo POST podia validar o método contra um nó,
// autenticar contra outro e arrancar um terceiro.
//
// O teste repete a chamada muitas vezes de propósito. Uma versão que voltasse a escolher passaria
// numa execução isolada sempre que o sorteio calhasse o nó "certo", e é exactamente esse o
// sintoma que se quer apanhar: intermitente, não determinístico.
func TestResolveWebhookNodeRefusesToGuessBetweenTwoNodes(t *testing.T) {
	settings, paths := doisNos()

	for i := 0; i < 200; i++ {
		st, err := resolveWebhookNode(settings, paths, "")
		if err == nil {
			t.Fatalf("iteração %d: escolheu o nó %q em vez de recusar — é isto que torna o pedido não determinístico", i, st.NodeID)
		}

		var routing *webhookRoutingError
		if !errors.As(err, &routing) {
			t.Fatalf("iteração %d: tipo de erro inesperado: %v", i, err)
		}
		if routing.status != http.StatusBadRequest {
			t.Errorf("esperava 400 para pedido ambíguo, veio %d", routing.status)
		}
	}
}

// Sem caminho e com um só nó, o URL nu do workflow é inequívoco. Isto tem de continuar a
// funcionar: é o endereço que já está configurado em integrações de quem usa a plataforma, e
// passá-lo a recusar partia instalações que hoje funcionam.
func TestResolveWebhookNodeKeepsSingleNodeBackwardsCompatible(t *testing.T) {
	settings := map[string]WebhookNodeSettings{
		"so-um": {NodeID: "so-um", WebhookPath: "so-um"},
	}
	paths := map[string]string{"so-um": "so-um"}

	st, err := resolveWebhookNode(settings, paths, "")
	if err != nil {
		t.Fatalf("um só nó devia responder ao URL nu: %v", err)
	}
	if st.NodeID != "so-um" {
		t.Errorf("esperava o nó único, veio %q", st.NodeID)
	}
}

func TestResolveWebhookNodeRejectsBadRequests(t *testing.T) {
	settings, paths := doisNos()

	t.Run("caminho inexistente", func(t *testing.T) {
		_, err := resolveWebhookNode(settings, paths, "nao-existe")
		var routing *webhookRoutingError
		if !errors.As(err, &routing) {
			t.Fatalf("esperava erro de routing, veio: %v", err)
		}
		if routing.status != http.StatusNotFound {
			t.Errorf("esperava 404, veio %d", routing.status)
		}
	})

	t.Run("workflow sem nenhum no de webhook", func(t *testing.T) {
		_, err := resolveWebhookNode(map[string]WebhookNodeSettings{}, map[string]string{}, "")
		var routing *webhookRoutingError
		if !errors.As(err, &routing) {
			t.Fatalf("esperava erro de routing, veio: %v", err)
		}
		if routing.status != http.StatusNotFound {
			t.Errorf("esperava 404, veio %d", routing.status)
		}
	})
}

// A mensagem de erro existe para dizer ao utilizador o que escrever. Se os caminhos saíssem por
// ordem de map, a mesma situação dava uma mensagem diferente em cada pedido.
func TestAmbiguousErrorListsPathsDeterministically(t *testing.T) {
	settings, paths := doisNos()

	_, err := resolveWebhookNode(settings, paths, "")
	if err == nil {
		t.Fatal("esperava recusa")
	}

	var routing *webhookRoutingError
	if !errors.As(err, &routing) {
		t.Fatalf("tipo de erro inesperado: %v", err)
	}

	want := []string{"node-a", "vendas"}
	if len(routing.paths) != len(want) {
		t.Fatalf("esperava %d caminhos, veio %d: %v", len(want), len(routing.paths), routing.paths)
	}
	for i := range want {
		if routing.paths[i] != want[i] {
			t.Errorf("caminho %d: esperava %q, veio %q", i, want[i], routing.paths[i])
		}
	}

	if !strings.Contains(err.Error(), "vendas") {
		t.Errorf("a mensagem devia nomear os caminhos disponíveis, veio: %v", err)
	}
}
