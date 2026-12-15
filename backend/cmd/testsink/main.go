// Comando testsink: serviço externo instrumentado para os ensaios.
//
// Existe por uma razão concreta: a hipótese H1 afirma que uma execução
// interrompida é retomada sem repetir o trabalho já concluído. Nenhuma métrica
// do próprio sistema prova isso, porque quem repete é o motor, e o motor não
// sabe que repetiu. Só um observador externo conta as invocações e mostra que
// um node foi executado duas vezes.
//
// Os cenários de carga apontam os seus nodes HTTP para este serviço. Cada
// caminho pedido é contado, com o instante de cada invocação, e os contadores
// podem ser lidos e reiniciados entre ensaios:
//
//	curl http://localhost:9099/counters
//	curl -X POST http://localhost:9099/reset
//
// Uso:
//
//	go run ./cmd/testsink -addr :9099
//	go run ./cmd/testsink -delay 250ms -fail-rate 0.3 -fail-status 503
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type invocacao struct {
	Quando      time.Time `json:"quando"`
	Execucao    string    `json:"execucao,omitempty"`
	Caminho     string    `json:"caminho"`
	Metodo      string    `json:"metodo"`
	Resposta    int       `json:"resposta"`
	DuracaoMs   int64     `json:"duracao_ms"`
	Correlacao  string    `json:"correlacao,omitempty"`
	Idempotente string    `json:"chave_idempotencia,omitempty"`
}

type registo struct {
	mu         sync.Mutex
	porCaminho map[string]int
	// chegadas conta os pedidos no instante em que entram, antes do atraso.
	// porCaminho só conta os que chegaram a ser respondidos: um pedido em curso
	// quando o cliente morre aparece aqui e não ali, e é essa diferença que
	// mostra quantas vezes um node interrompido a meio foi enviado.
	chegadas      map[string]int
	invocacoes    []invocacao
	limiteGuardar int
	inicio        time.Time
}

func novoRegisto(limite int) *registo {
	return &registo{
		porCaminho:    make(map[string]int),
		chegadas:      make(map[string]int),
		limiteGuardar: limite,
		inicio:        time.Now(),
	}
}

func (r *registo) acrescentar(i invocacao) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.porCaminho[i.Caminho]++
	if len(r.invocacoes) < r.limiteGuardar {
		r.invocacoes = append(r.invocacoes, i)
	}
}

func (r *registo) chegou(caminho string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chegadas[caminho]++
}

func (r *registo) reiniciar() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.porCaminho = make(map[string]int)
	r.chegadas = make(map[string]int)
	r.invocacoes = nil
	r.inicio = time.Now()
}

func main() {
	addr := flag.String("addr", ":9099", "endereço de escuta")
	atraso := flag.Duration("delay", 0, "atraso artificial por invocação, por exemplo 250ms")
	taxaFalha := flag.Float64("fail-rate", 0, "fracção de invocações que falham, entre 0 e 1")
	estadoFalha := flag.Int("fail-status", 500, "código devolvido nas invocações que falham")
	limiteGuardar := flag.Int("keep", 20000, "número máximo de invocações guardadas em memória")
	flag.Parse()

	reg := novoRegisto(*limiteGuardar)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/counters", func(w http.ResponseWriter, r *http.Request) {
		reg.mu.Lock()
		porCaminho := make(map[string]int, len(reg.porCaminho))
		total := 0
		for k, v := range reg.porCaminho {
			porCaminho[k] = v
			total += v
		}
		chegadas := make(map[string]int, len(reg.chegadas))
		for k, v := range reg.chegadas {
			chegadas[k] = v
		}
		inv := append([]invocacao(nil), reg.invocacoes...)
		desde := reg.inicio
		reg.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"total":          total,
			"por_caminho":    porCaminho,
			"chegadas":       chegadas,
			"desde":          desde.Format(time.RFC3339),
			"agora":          time.Now().Format(time.RFC3339),
			"invocacoes":     inv,
			"total_guardado": len(inv),
		})
	})

	http.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		reg.reiniciar()
		w.WriteHeader(http.StatusNoContent)
	})

	// Qualquer outro caminho é uma invocação a contar. O caminho é a identidade
	// do node, pelo que os cenários apontam para /call/<nome-do-node>.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		comeco := time.Now()
		reg.chegou(r.URL.Path)

		if *atraso > 0 {
			select {
			case <-time.After(*atraso):
			case <-r.Context().Done():
				return
			}
		}

		estado := http.StatusOK
		if *taxaFalha > 0 && rand.Float64() < *taxaFalha {
			estado = *estadoFalha
		}

		// Cabeçalhos opcionais de correlação. Se o cenário não os enviar, a
		// contagem por caminho continua a ser suficiente para detetar repetições.
		execucao := r.Header.Get("X-Execution-Id")
		if execucao == "" {
			execucao = r.URL.Query().Get("execution_id")
		}
		correlacao := r.Header.Get("X-Correlation-Id")
		chave := r.Header.Get("Idempotency-Key")
		if chave == "" {
			chave = r.Header.Get("X-Idempotency-Key")
		}

		reg.acrescentar(invocacao{
			Quando:      comeco,
			Execucao:    execucao,
			Caminho:     r.URL.Path,
			Metodo:      r.Method,
			Resposta:    estado,
			DuracaoMs:   time.Since(comeco).Milliseconds(),
			Correlacao:  correlacao,
			Idempotente: chave,
		})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(estado)
		if estado == http.StatusOK {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":       true,
				"caminho":  r.URL.Path,
				"instante": comeco.Format(time.RFC3339Nano),
			})
		} else {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":      false,
				"erro":    "falha induzida pelo serviço de ensaio",
				"caminho": r.URL.Path,
			})
		}
	})

	log.Printf("testsink à escuta em %s", *addr)
	log.Printf("  atraso por invocação : %v", *atraso)
	if *taxaFalha > 0 {
		log.Printf("  taxa de falha        : %.0f%% com estado %d", *taxaFalha*100, *estadoFalha)
	} else {
		log.Printf("  taxa de falha        : 0%%")
	}
	log.Printf("  contadores           : GET  %s/counters", enderecoPublico(*addr))
	log.Printf("  reiniciar            : POST %s/reset", enderecoPublico(*addr))
	if err := http.ListenAndServe(*addr, nil); err != nil {
		log.Printf("servidor terminou: %v", err)
		os.Exit(1)
	}
}

func enderecoPublico(addr string) string {
	host := addr
	if strings.HasPrefix(host, ":") {
		host = "localhost" + host
	}
	return "http://" + host
}
