package executors

import (
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// exprCache evita a recompilação de scripts expr-lang a cada execução de nó.
// A compilação faz parsing e type-checking completos, o que é muito custoso em loops (ex: IF/FILTER sobre arrays).
var (
	exprCacheMu sync.Mutex
	exprCache   = make(map[string]*vm.Program)
)

// exprCacheMaxEntries é um teto de segurança. O environment de um nó IF é montado a partir do
// contexto, e o contexto cresce ao longo do workflow, então o número de formatos distintos é
// ilimitado em teoria. Sem teto, um worker de vida longa acumularia programas para sempre.
const exprCacheMaxEntries = 1024

// CompileCached compila a expressão uma única vez e reutiliza o *vm.Program compilado.
//
// A chave é o script MAIS o formato do environment — nunca só o script. Indexar apenas pelo texto
// fazia um nó envenenar o outro: a mesma condição escrita num IF (env com as variáveis do contexto)
// e num FILTER (env com "item") reutilizava o primeiro programa compilado, e o segundo rebentava em
// runtime com "cannot fetch X from <nil>", porque o programa referenciava uma variável que o env do
// segundo nó não tinha.
func CompileCached(script string, env any, opts ...expr.Option) (*vm.Program, error) {
	key := script + "\x00" + envShape(env)

	exprCacheMu.Lock()
	cached, ok := exprCache[key]
	exprCacheMu.Unlock()
	if ok {
		return cached, nil
	}

	// A compilação fica fora do lock: dois nós que compilem o mesmo script em paralelo compilam
	// os dois, e o último a gravar vence — o mesmo comportamento de antes, e sem serializar tudo.
	allOpts := append([]expr.Option{expr.Env(env)}, opts...)
	program, err := expr.Compile(script, allOpts...)
	if err != nil {
		return nil, err
	}

	exprCacheMu.Lock()
	if len(exprCache) >= exprCacheMaxEntries {
		exprCache = make(map[string]*vm.Program)
	}
	exprCache[key] = program
	exprCacheMu.Unlock()

	return program, nil
}

// envShape devolve uma assinatura estável das variáveis expostas ao script: nomes e tipos.
// Dois nós que exponham variáveis diferentes — ou o mesmo nome com tipos diferentes — nunca
// partilham um programa compilado.
func envShape(env any) string {
	if env == nil {
		return ""
	}

	v := reflect.ValueOf(env)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Map || v.Type().Key().Kind() != reflect.String {
		// Structs e afins não são o caso dos nós de fluxo; o tipo basta para os separar.
		return "!" + v.Type().String()
	}

	keys := v.MapKeys()
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		typ := "?"
		if elem := v.MapIndex(k); elem.IsValid() && elem.CanInterface() {
			if t := reflect.TypeOf(elem.Interface()); t != nil {
				typ = t.String()
			}
		}
		parts = append(parts, k.String()+"="+typ)
	}
	sort.Strings(parts)

	return strings.Join(parts, ";")
}
