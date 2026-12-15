package workflow

import (
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/model"
)

// O caso que motivou estes testes: renomear um workflow pelo breadcrumb fazia o
// cliente enviar só {"name": "..."}, sem nós. O servidor reconstruía o snapshot a
// partir desse vazio e substituía o rascunho por nada — renomear apagava o
// trabalho todo. Estes testes fixam a regra que o impede.
func TestResolveUpdateContentKeepsDraftOnRenameOnly(t *testing.T) {
	guardados := []model.Node{{ID: "n1", Name: "Webhook"}, {ID: "n2", Name: "HTTP"}}
	ligacoes := []model.Connection{{ID: "c1", FromNodeID: "n1", ToNodeID: "n2"}}

	nodes, connections, touched := resolveUpdateContent(guardados, ligacoes, nil, nil)

	if touched {
		t.Error("um pedido sem grafo não devia marcar o snapshot como alterado")
	}
	if len(nodes) != 2 || nodes[0].ID != "n1" {
		t.Errorf("os nós guardados deviam sobreviver ao rename, veio %v", nodes)
	}
	if len(connections) != 1 || connections[0].ID != "c1" {
		t.Errorf("as ligações guardadas deviam sobreviver ao rename, veio %v", connections)
	}
}

func TestResolveUpdateContentReplacesWhenGraphIsSent(t *testing.T) {
	guardados := []model.Node{{ID: "antigo"}}
	novos := []model.Node{{ID: "novo"}}
	novasLigacoes := []model.Connection{{ID: "c9"}}

	nodes, connections, touched := resolveUpdateContent(guardados, nil, &novos, &novasLigacoes)

	if !touched {
		t.Error("um pedido com grafo tem de marcar o snapshot como alterado")
	}
	if len(nodes) != 1 || nodes[0].ID != "novo" {
		t.Errorf("os nós enviados deviam substituir os guardados, veio %v", nodes)
	}
	if len(connections) != 1 || connections[0].ID != "c9" {
		t.Errorf("as ligações enviadas deviam substituir as guardadas, veio %v", connections)
	}
}

// Uma lista vazia é uma instrução, não uma ausência: é o que o editor envia quando
// o utilizador apaga todos os nós. Confundir as duas coisas tornaria impossível
// esvaziar um workflow.
func TestResolveUpdateContentEmptyListClears(t *testing.T) {
	guardados := []model.Node{{ID: "n1"}}
	vazio := []model.Node{}

	nodes, _, touched := resolveUpdateContent(guardados, nil, &vazio, nil)

	if !touched {
		t.Error("uma lista vazia explícita devia marcar o snapshot como alterado")
	}
	if len(nodes) != 0 {
		t.Errorf("uma lista vazia explícita devia limpar os nós, veio %v", nodes)
	}
}

// Um update parcial não pode apagar a metade que não veio.
func TestResolveUpdateContentPartialKeepsOtherHalf(t *testing.T) {
	ligacoes := []model.Connection{{ID: "c1"}}
	novos := []model.Node{{ID: "novo"}}

	nodes, connections, touched := resolveUpdateContent(nil, ligacoes, &novos, nil)

	if !touched {
		t.Error("o pedido trouxe nós, portanto o snapshot foi alterado")
	}
	if len(nodes) != 1 || nodes[0].ID != "novo" {
		t.Errorf("os nós deviam ter sido substituídos, veio %v", nodes)
	}
	if len(connections) != 1 || connections[0].ID != "c1" {
		t.Errorf("as ligações não vieram no pedido e deviam ser preservadas, veio %v", connections)
	}
}
