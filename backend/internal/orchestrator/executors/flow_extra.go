package executors

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
)

// ─── NO_OP ────────────────────────────────────────────────────────────────────

// NoOpExecutor não toca nos dados. O motor entrega a cada nó uma cópia profunda
// do contexto do workflow, por isso devolver o mesmo mapa não partilha estado com
// os nós anteriores: é literalmente o mesmo contrato de qualquer outro executor,
// sem nenhuma chave escrita.
func NoOpExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	if params.Context == nil {
		return orchestrator.WorkflowContext{}, nil
	}
	return params.Context, nil
}

// ─── STOP_AND_ERROR ───────────────────────────────────────────────────────────

// StopAndErrorExecutor interrompe o workflow devolvendo um erro. Não há aqui
// nenhum mecanismo novo: o motor já trata o erro de um nó como a falha da
// execução — este nó só dá ao utilizador uma forma de a provocar de propósito.
func StopAndErrorExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	message := strings.TrimSpace(renderNodeString(params.Data, "message", params.Context))
	if message == "" {
		return nil, fmt.Errorf("a mensagem de erro é obrigatória")
	}

	if code := strings.TrimSpace(maputil.GetString(params.Data, "errorCode", "")); code != "" {
		return nil, fmt.Errorf("%s (código: %s)", message, code)
	}
	return nil, errors.New(message)
}

// ─── SPLIT_OUT ────────────────────────────────────────────────────────────────

// SplitOutExecutor achata um array de objetos: cada objeto que tenha um array no
// campo indicado é expandido em tantos objetos quantos os elementos desse array,
// cada um com o campo substituído por um único elemento. Os restantes objetos
// passam inalterados — este nó não filtra nem descarta nada.
//
// O resultado vai para outputPath (por omissão o próprio arrayPath) e a contagem
// para uma chave irmã com o sufixo "_count", seguindo a convenção do FILTER, que
// publica os itens reprovados em "arrayPath_discarded".
func SplitOutExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	arrayPath := strings.TrimSpace(maputil.GetString(params.Data, "arrayPath", ""))
	if arrayPath == "" {
		return nil, fmt.Errorf("o caminho do array a separar é obrigatório")
	}

	field := strings.TrimSpace(maputil.GetString(params.Data, "field", ""))
	if field == "" {
		return nil, fmt.Errorf("o campo a separar é obrigatório")
	}

	arr, err := getArrayFromContext(params.Context, arrayPath)
	if err != nil {
		return nil, err
	}
	if arr == nil {
		return nil, fmt.Errorf("não encontrei um array em %q no contexto do workflow", arrayPath)
	}

	outputPath := strings.TrimSpace(maputil.GetString(params.Data, "outputPath", ""))
	if outputPath == "" {
		outputPath = arrayPath
	}

	expanded := make([]any, 0, len(arr))
	for _, item := range arr {
		asMap, isObject := item.(map[string]any)
		if !isObject {
			expanded = append(expanded, item)
			continue
		}

		elements, isArray := asAnySlice(asMap[field])
		if !isArray {
			expanded = append(expanded, item)
			continue
		}

		for _, element := range elements {
			// Cópia rasa do objeto antes de trocar o campo: o objeto de entrada
			// fica intacto e cada objeto expandido é independente dos irmãos.
			clone := make(map[string]any, len(asMap))
			for key, value := range asMap {
				clone[key] = value
			}
			clone[field] = element
			expanded = append(expanded, clone)
		}
	}

	out := setPathInContext(params.Context, outputPath, expanded)
	out = setPathInContext(out, countSiblingPath(outputPath), len(expanded))
	return out, nil
}

// asAnySlice reconhece os dois tipos de array que aparecem no contexto: o []any
// normal e o []map[string]any que alguns nós publicam diretamente.
func asAnySlice(value any) ([]any, bool) {
	switch typed := value.(type) {
	case []any:
		return typed, true
	case []map[string]any:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = item
		}
		return items, true
	default:
		return nil, false
	}
}

// countSiblingPath deriva o caminho da contagem a partir do caminho de saída:
// "items" -> "items_count"; "api.users" -> "api.users_count". É o mesmo desenho
// do "arrayPath_discarded" do FILTER, aplicado ao último segmento do caminho.
func countSiblingPath(outputPath string) string {
	if outputPath == "" {
		return "items_count"
	}
	parts := strings.Split(outputPath, ".")
	parts[len(parts)-1] += "_count"
	return strings.Join(parts, ".")
}
