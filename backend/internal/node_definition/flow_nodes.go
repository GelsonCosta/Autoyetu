package node_definition

// ─── FLOW NODES ───────────────────────────────────────────────────────────────
//
// Nós de controlo de fluxo que não transformam dados: convergir ramos, parar a
// execução com um erro explícito e achatar estrutura.
//
// Os três existem por casos concretos que antes só se resolviam com um nó Code:
//
//   - NO_OP: um ponto de encontro onde vários ramos do grafo se voltam a juntar
//     sem que se queira somar, filtrar ou reescrever nada.
//   - STOP_AND_ERROR: falhar de propósito (um pedido fora do prazo, um saldo
//     insuficiente) com uma mensagem que quem lê o log entende.
//   - SPLIT_OUT: uma linha de fatura com N artigos precisa de virar N linhas, uma
//     por artigo — o inverso de agregar.
//
// Nota de desenho: no SPLIT_OUT o nó achata a estrutura do array e escreve-o de
// volta no contexto. Isto é diferente do LOOP_OVER_ITEMS, que fatia o array em
// lotes para iterar sobre eles: o LOOP repete a execução dos nós seguintes, o
// SPLIT_OUT só muda a forma dos dados.

const (
	flowRootCategoryID = "data_transformation"
	flowIntegrationID  = "flow_ops"
	flowGroupID        = "flow_actions"
)

// ─── NO_OP ────────────────────────────────────────────────────────────────────

var NoOpDescriptor = NodeDescriptor{
	Type:           "NO_OP",
	DisplayName:    "Sem Operação",
	Description:    "Não faz nada com os dados: devolve o contexto exatamente como o recebeu. Serve para convergir ramos — várias ligações a entrar num ponto comum, sem somar, filtrar ou reescrever nada pelo caminho. Repara que este nó não espera por ramos e não junta payloads: quem precisa de juntar dados de dois ramos usa o MERGE.",
	Icon:           "check-square",
	Category:       "transform",
	RootCategoryID: flowRootCategoryID,
	IntegrationID:  flowIntegrationID,
	GroupID:        flowGroupID,
	Tags:           []string{"flow", "no-op", "sem operação", "convergir", "ramo", "passthrough"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	// Sem campos: o nó não tem nada para configurar e não publica nenhuma variável.
	Properties: []NodeProperty{},
}

// ─── STOP_AND_ERROR ───────────────────────────────────────────────────────────

var StopAndErrorDescriptor = NodeDescriptor{
	Type:           "STOP_AND_ERROR",
	DisplayName:    "Parar com Erro",
	Description:    "Interrompe o workflow com uma mensagem de erro explícita. O motor não tem um conceito de paragem próprio: devolver erro a partir do nó é o mecanismo que o motor já trata — a execução fica marcada como falhada, o ramo não continua e a mensagem aparece no log da execução. Usa-o para falhar de propósito quando os dados estão fora das regras do negócio, em vez de deixar o workflow seguir com dados errados.",
	Icon:           "pause-circle",
	Category:       "transform",
	RootCategoryID: flowRootCategoryID,
	IntegrationID:  flowIntegrationID,
	GroupID:        flowGroupID,
	Tags:           []string{"flow", "parar", "erro", "abortar", "validação", "falhar"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Error Message",
			Name:        "message",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 3},
			Required:    true,
			Placeholder: "e.g. O pagamento {{ $json.id }} foi recusado pelo banco",
			Description: "Mensagem que fica registada no log da execução. Aceita expressões e templates, para que o motivo inclua o dado concreto que falhou.",
		},
		{
			DisplayName: "Error Code (optional)",
			Name:        "errorCode",
			Type:        "string",
			Placeholder: "e.g. PAGAMENTO_RECUSADO",
			Description: "Código curto acrescentado à mensagem, para quem lê o log ou a API de execuções distinguir os motivos de paragem sem depender do texto. Não é um campo estruturado do motor: é apenas parte da mensagem.",
		},
	},
}

// ─── SPLIT_OUT ────────────────────────────────────────────────────────────────

var SplitOutDescriptor = NodeDescriptor{
	Type:           "SPLIT_OUT",
	DisplayName:    "Separar por Campo",
	Description:    "Achata um array: cada objeto que tenha um array no campo indicado é expandido em tantos objetos quantos os elementos desse array, cada um com o campo substituído por um único elemento. Os objetos em que esse campo não seja um array passam inalterados. O resultado é escrito no mesmo caminho (ou no caminho indicado) e o número de itens fica em <caminho>_count. É o inverso de agregar: uma fatura com três linhas passa a três objetos, cada um com a sua linha. Não itera nem repete a execução — para isso usa o LOOP_OVER_ITEMS.",
	Icon:           "split",
	Category:       "transform",
	RootCategoryID: flowRootCategoryID,
	IntegrationID:  flowIntegrationID,
	GroupID:        flowGroupID,
	Tags:           []string{"flow", "split", "separar", "achatar", "expandir", "linhas", "fatura", "array"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Array Path",
			Name:        "arrayPath",
			Type:        "string",
			Required:    true,
			Default:     "items",
			Placeholder: "e.g. items ou api.httpResponse.data",
			Description: "Caminho do array de objetos a achatar, dentro do contexto do workflow (sem chavetas).",
		},
		{
			DisplayName: "Field to Split",
			Name:        "field",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. linhas",
			Description: "Nome do campo, dentro de cada objeto, que contém o array a separar. Os objetos em que este campo não seja um array ficam como estão.",
		},
		{
			DisplayName: "Output Path (optional)",
			Name:        "outputPath",
			Type:        "string",
			Placeholder: "e.g. linhasSeparadas",
			Description: "Caminho onde escrever o array achatado. Se ficar vazio, o resultado substitui o próprio array de entrada. A contagem é sempre escrita no mesmo caminho com o sufixo _count.",
		},
	},
}
