// Comando loadtest: gerador de carga para os ensaios do Capítulo IV.
//
// Submete execuções pela API, espera pela conclusão de cada uma e escreve um
// CSV com os tempos observados. É deliberadamente independente do serviço: só
// fala HTTP, para que nada do que mede dependa de instrumentação interna.
//
//	a) entrar e submeter N execuções, com concorrência e ritmo controlados
//	b) consultar cada execução até estar num estado terminal
//	c) escrever o CSV bruto e resumir as estatísticas no fim
//
// Exemplo, para o ensaio de paralelismo (H2):
//
//	go run ./cmd/loadtest -workflow <id> -n 200 -conc 20 -label pool10
//
// A mesma carga deve ser repetida com o serviço configurado com
// WORKER_POOL_SIZE a 1, 4 e 10, e os três CSV comparados.
//
// Nota sobre o ritmo: o endpoint de execução tem um limite de pedidos por
// minuto, por espaço de trabalho, definido em EXECUTE_RATE_LIMIT. Para os
// ensaios, subir esse valor no serviço; caso contrário o que se mede é o
// limitador e não o motor.
package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

type linha struct {
	Indice      int
	Execucao    string
	SubmetidoEm time.Time
	ConcluidoEm time.Time
	Estado      string
	Erro        string
	WallMs      int64
	DuracaoMs   int64

	// EsperaMs é o tempo que a execução passou à espera antes de começar a
	// andar: o tempo total menos o tempo que o motor diz que trabalhou.
	//
	// É uma estimativa, e vale a pena dizê-lo no texto do capítulo. O motor mede
	// a sua própria duração a partir do momento em que começa a executar, pelo
	// que a diferença isola o tempo em fila e o tempo de escrita do estado.
	EsperaMs int64

	FalhaSubmissao string
}

type resumo struct {
	Total        int
	Ok           int
	Falhados     int
	Cancelados   int
	Pausados     int
	SemResposta  int
	WallP50      int64
	WallP95      int64
	WallMax      int64
	DurP50       int64
	DurP95       int64
	DurMax       int64
	DuracaoTotal time.Duration
}

func main() {
	base := flag.String("base", "http://localhost:8080", "endereço base da API")
	email := flag.String("email", os.Getenv("LOADTEST_EMAIL"), "email da conta de ensaio")
	password := flag.String("password", os.Getenv("LOADTEST_PASSWORD"), "palavra-passe da conta de ensaio")
	workflow := flag.String("workflow", "", "identificador do workflow a executar (obrigatório)")
	n := flag.Int("n", 100, "número de execuções a submeter")
	conc := flag.Int("conc", 10, "pedidos em paralelo, tanto na submissão como na consulta")
	rate := flag.Float64("rate", 0, "submissões por segundo; 0 submete o mais rápido possível")
	payload := flag.String("payload", "{}", "corpo JSON do pedido de execução")
	poll := flag.Duration("poll", 250*time.Millisecond, "intervalo entre consultas de estado")
	timeout := flag.Duration("timeout", 30*time.Minute, "tempo máximo de espera pela conclusão de cada execução")
	out := flag.String("out", "", "ficheiro CSV de saída; por omissão loadtest-<label>-<hora>.csv")
	label := flag.String("label", "ensaio", "rótulo do ensaio, usado no nome do ficheiro")
	flag.Parse()

	if *workflow == "" {
		log.Fatal("falta -workflow: o identificador do workflow a executar")
	}
	if *n <= 0 {
		log.Fatal("-n tem de ser maior do que zero")
	}
	if *conc <= 0 {
		*conc = 1
	}

	jar, _ := cookiejar.New(nil)
	cli := &http.Client{Jar: jar, Timeout: 60 * time.Second}

	if *email != "" && *password != "" {
		if err := entrar(cli, *base, *email, *password); err != nil {
			log.Fatalf("falha ao entrar: %v", err)
		}
		log.Printf("sessão iniciada como %s", *email)
	} else {
		log.Printf("sem credenciais: a assumir que o serviço não exige sessão nesta configuração")
	}

	comeco := time.Now()
	linhas := submeter(cli, *base, *workflow, *payload, *n, *conc, *rate)
	log.Printf("submetidas %d execuções em %v", len(linhas), time.Since(comeco).Round(time.Millisecond))

	consultar(cli, *base, linhas, *conc, *poll, *timeout)

	total := time.Since(comeco)
	caminho := *out
	if caminho == "" {
		caminho = fmt.Sprintf("loadtest-%s-%s.csv", *label, comeco.Format("20060102-150405"))
	}
	if err := escreverCSV(caminho, linhas); err != nil {
		log.Fatalf("falha ao escrever o CSV: %v", err)
	}

	r := resumir(linhas, total)
	imprimirResumo(*label, caminho, r)
}

func entrar(cli *http.Client, base, email, password string) error {
	corpo, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := cli.Post(base+"/api/auth/login", "application/json", bytes.NewReader(corpo))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("estado %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func submeter(cli *http.Client, base, workflow, payload string, n, conc int, rate float64) []*linha {
	linhas := make([]*linha, n)
	for i := range linhas {
		linhas[i] = &linha{Indice: i}
	}

	var (
		mu     sync.Mutex
		espera *time.Ticker
	)
	if rate > 0 {
		espera = time.NewTicker(time.Duration(float64(time.Second) / rate))
		defer espera.Stop()
	}

	trabalho := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range trabalho {
				if espera != nil {
					<-espera.C
				}
				l := linhas[idx]
				l.SubmetidoEm = time.Now()

				url := fmt.Sprintf("%s/api/workflows/%s/execute", base, workflow)
				resp, err := cli.Post(url, "application/json", bytes.NewReader([]byte(payload)))
				if err != nil {
					l.FalhaSubmissao = err.Error()
					continue
				}
				corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
				resp.Body.Close()

				if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
					l.FalhaSubmissao = fmt.Sprintf("estado %d: %s", resp.StatusCode, string(corpo))
					continue
				}

				var r struct {
					ExecutionID string `json:"execution_id"`
				}
				if err := json.Unmarshal(corpo, &r); err != nil || r.ExecutionID == "" {
					l.FalhaSubmissao = "resposta sem execution_id: " + string(corpo)
					continue
				}
				mu.Lock()
				l.Execucao = r.ExecutionID
				mu.Unlock()
			}
		}()
	}

	for i := 0; i < n; i++ {
		trabalho <- i
	}
	close(trabalho)
	wg.Wait()
	return linhas
}

type estadoExecucao struct {
	Status      string `json:"status"`
	Error       string `json:"error"`
	DurationMs  int64  `json:"duration_ms"`
	CompletedAt string `json:"completed_at"`
}

func consultar(cli *http.Client, base string, linhas []*linha, conc int, poll, timeout time.Duration) {
	pendentes := make(chan *linha)
	var wg sync.WaitGroup

	for w := 0; w < conc; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for l := range pendentes {
				esperarConclusao(cli, base, l, poll, timeout)
			}
		}()
	}

	for _, l := range linhas {
		if l.FalhaSubmissao == "" && l.Execucao != "" {
			pendentes <- l
		}
	}
	close(pendentes)
	wg.Wait()
}

func esperarConclusao(cli *http.Client, base string, l *linha, poll, timeout time.Duration) {
	limite := time.Now().Add(timeout)
	url := fmt.Sprintf("%s/api/executions/%s", base, l.Execucao)

	for time.Now().Before(limite) {
		resp, err := cli.Get(url)
		if err == nil {
			corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				var e estadoExecucao
				if err := json.Unmarshal(corpo, &e); err == nil {
					switch e.Status {
					case "SUCCESS", "FAILED", "CANCELLED":
						l.ConcluidoEm = time.Now()
						l.Estado = e.Status
						l.Erro = e.Error
						l.DuracaoMs = e.DurationMs
						l.WallMs = l.ConcluidoEm.Sub(l.SubmetidoEm).Milliseconds()
						l.EsperaMs = l.WallMs - e.DurationMs
						if l.EsperaMs < 0 {
							l.EsperaMs = 0
						}
						return
					}
				}
			}
		}
		time.Sleep(poll)
	}

	l.Estado = "SEM_RESPOSTA"
	l.ConcluidoEm = time.Now()
	l.WallMs = l.ConcluidoEm.Sub(l.SubmetidoEm).Milliseconds()
}

func escreverCSV(caminho string, linhas []*linha) error {
	f, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	_ = w.Write([]string{
		"indice", "execucao", "submetido_em", "concluido_em", "estado", "erro",
		"wall_ms", "duracao_ms", "espera_ms", "falha_submissao",
	})

	for _, l := range linhas {
		concluido := ""
		if !l.ConcluidoEm.IsZero() {
			concluido = l.ConcluidoEm.Format(time.RFC3339Nano)
		}
		_ = w.Write([]string{
			strconv.Itoa(l.Indice),
			l.Execucao,
			l.SubmetidoEm.Format(time.RFC3339Nano),
			concluido,
			l.Estado,
			l.Erro,
			strconv.FormatInt(l.WallMs, 10),
			strconv.FormatInt(l.DuracaoMs, 10),
			strconv.FormatInt(l.EsperaMs, 10),
			l.FalhaSubmissao,
		})
	}
	return w.Error()
}

func resumir(linhas []*linha, total time.Duration) resumo {
	r := resumo{Total: len(linhas), DuracaoTotal: total}
	var wall, dur []int64

	for _, l := range linhas {
		switch l.Estado {
		case "SUCCESS":
			r.Ok++
		case "FAILED":
			r.Falhados++
		case "CANCELLED":
			r.Cancelados++
		case "SEM_RESPOSTA":
			r.SemResposta++
		default:
			r.Pausados++
		}
		if l.FalhaSubmissao != "" {
			r.SemResposta++
		}
		if l.WallMs > 0 {
			wall = append(wall, l.WallMs)
		}
		if l.DuracaoMs > 0 {
			dur = append(dur, l.DuracaoMs)
		}
	}

	r.WallP50, r.WallP95, r.WallMax = percentis(wall)
	r.DurP50, r.DurP95, r.DurMax = percentis(dur)
	return r
}

func percentis(v []int64) (p50, p95, maximo int64) {
	if len(v) == 0 {
		return 0, 0, 0
	}
	sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	em := func(p float64) int64 {
		idx := int(p * float64(len(v)-1))
		return v[idx]
	}
	return em(0.50), em(0.95), v[len(v)-1]
}

func imprimirResumo(label, caminho string, r resumo) {
	log.Printf("")
	log.Printf("ensaio: %s", label)
	log.Printf("  execuções submetidas : %d", r.Total)
	log.Printf("  concluídas com êxito : %d", r.Ok)
	log.Printf("  falhadas             : %d", r.Falhados)
	log.Printf("  canceladas           : %d", r.Cancelados)
	log.Printf("  suspensas ou sem resposta : %d", r.Pausados+r.SemResposta)
	log.Printf("  tempo total do ensaio: %v", r.DuracaoTotal.Round(time.Millisecond))
	if r.DuracaoTotal > 0 && r.Ok > 0 {
		log.Printf("  débito               : %.2f execuções/s", float64(r.Ok)/r.DuracaoTotal.Seconds())
	}
	log.Printf("  tempo de parede (ms) : p50 %d | p95 %d | máx %d", r.WallP50, r.WallP95, r.WallMax)
	log.Printf("  duração do motor (ms): p50 %d | p95 %d | máx %d", r.DurP50, r.DurP95, r.DurMax)
	log.Printf("  CSV                  : %s", caminho)
}
