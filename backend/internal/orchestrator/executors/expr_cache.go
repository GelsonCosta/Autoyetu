package executors

import (
	"sync"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// exprCache evita a recompilação de scripts expr-lang a cada execução de nó.
// A compilação faz parsing e type-checking completos, o que é muito custoso em loops (ex: IF/FILTER sobre arrays).
var exprCache sync.Map

// CompileCached compila a expressão uma única vez e reutiliza o *vm.Program compilado.
// Nota: O cache é feito pela string do script. Assume-se que scripts idênticos operam sob o mesmo formato de environment.
func CompileCached(script string, env any, opts ...expr.Option) (*vm.Program, error) {
	if p, ok := exprCache.Load(script); ok {
		return p.(*vm.Program), nil
	}

	allOpts := append([]expr.Option{expr.Env(env)}, opts...)
	program, err := expr.Compile(script, allOpts...)
	if err != nil {
		return nil, err
	}

	exprCache.Store(script, program)
	return program, nil
}
