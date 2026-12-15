package executors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	json "github.com/goccy/go-json"
)

// ─── TRANSPORTE FALSO ─────────────────────────────────────────────────────────
//
// Os seis nós são testados contra um servidor em memória em vez de um servidor
// SFTP ou FTP a sério: não há nenhum disponível durante os testes, e um que
// houvesse tornaria a suite dependente de rede e de credenciais externas. O
// transporte falso entra pelo mesmo sítio que o real — a variável dialSFTP ou
// dialFTP —, portanto o que os testes exercitam é o caminho de código de
// produção, incluindo os templates, a validação e a filtragem de erros.

type fakeTransferClient struct {
	remote   map[string][]byte
	uploaded map[string][]byte
	modified time.Time

	// listedPath guarda o caminho com que o nó pediu a listagem, para se poder
	// verificar que o campo do painel chega ao servidor tal como foi escrito.
	listedPath string

	// remoteErr simula uma falha do servidor (listagem, descarga ou envio) e
	// dialErr uma falha de ligação. São erros do "outro lado", que podem ecoar o
	// que lhes foi enviado — é o que os testes de fuga de password exploram.
	remoteErr error
	dialErr   error

	closed bool

	// mode é o que este transporte falso reporta por ficheiro. Os dois protocolos
	// não reportam o mesmo: o SFTP traz o modo Unix completo (entry.Mode().String()
	// dá "-rw-r--r--"), enquanto o LIST do FTP não transporta permissões e o
	// ftpClient reduz ao tipo ("-", "d", "l"). O fake tem de espelhar o transporte
	// que está a substituir, ou o teste verifica um contrato que não existe.
	mode string
}

func newFakeTransfer() *fakeTransferClient {
	return &fakeTransferClient{
		remote:   map[string][]byte{},
		uploaded: map[string][]byte{},
		modified: time.Date(2026, 3, 14, 9, 30, 0, 0, time.UTC),
		// Por omissão o modo rico do SFTP; os testes de FTP baixam-no para "-".
		mode: "-rw-r--r--",
	}
}

// guardar deposita um ficheiro no "servidor", com o caminho remoto completo.
func (f *fakeTransferClient) guardar(remotePath string, content []byte) {
	f.remote[remotePath] = content
}

func (f *fakeTransferClient) List(_ context.Context, remotePath string) ([]transferFile, error) {
	if f.remoteErr != nil {
		return nil, f.remoteErr
	}
	f.listedPath = remotePath

	names := make([]string, 0, len(f.remote))
	for name := range f.remote {
		names = append(names, name)
	}
	sort.Strings(names)

	files := make([]transferFile, 0, len(names))
	for _, name := range names {
		files = append(files, transferFile{
			Name:     path.Base(name),
			Size:     int64(len(f.remote[name])),
			Mode:     f.mode,
			Modified: f.modified,
			IsDir:    false,
		})
	}
	return files, nil
}

func (f *fakeTransferClient) Download(_ context.Context, remotePath string) (io.ReadCloser, error) {
	if f.remoteErr != nil {
		return nil, f.remoteErr
	}

	content, exists := f.remote[remotePath]
	if !exists {
		return nil, fmt.Errorf("550 %s: no such file", remotePath)
	}
	return io.NopCloser(bytes.NewReader(content)), nil
}

func (f *fakeTransferClient) Upload(_ context.Context, remotePath string, reader io.Reader) error {
	if f.remoteErr != nil {
		return f.remoteErr
	}

	content, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	f.uploaded[remotePath] = content
	return nil
}

func (f *fakeTransferClient) Close() error {
	f.closed = true
	return nil
}

// instalarTransporteFalso troca o dialer indicado pelo transporte em memória e
// repõe o original no fim do teste. Devolve onde o dialer escreve a configuração
// que recebeu, para os testes poderem verificar a porta depois de os templates
// terem sido resolvidos.
func instalarTransporteFalso(t *testing.T, dial *transferDialer, client *fakeTransferClient) *transferConfig {
	t.Helper()

	original := *dial
	received := &transferConfig{}

	*dial = func(cfg transferConfig) (transferClient, error) {
		*received = cfg
		if client.dialErr != nil {
			return nil, client.dialErr
		}
		return client, nil
	}
	t.Cleanup(func() { *dial = original })

	return received
}

// usarStorageEmMemoria troca o adapter global por um em memória e repõe o
// original no fim. O download e o upload passam pelo storage, e o adapter de
// ficheiros escreveria em disco a cada execução de teste.
func usarStorageEmMemoria(t *testing.T) {
	t.Helper()

	original := storage.GetDefaultAdapter()
	storage.SetDefaultAdapter(storage.NewMemoryAdapter())
	t.Cleanup(func() { storage.SetDefaultAdapter(original) })
}

// runTransferNode devolve o contexto completo que o executor devolveu, e não
// apenas o valor guardado em variableName: o download publica $binary fora
// dessa chave, e é lá que os testes o têm de ir buscar.
func runTransferNode(t *testing.T, exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error), data map[string]any, ctx orchestrator.WorkflowContext) orchestrator.WorkflowContext {
	t.Helper()
	if ctx == nil {
		ctx = orchestrator.WorkflowContext{}
	}

	out, err := exec(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "transfer-1",
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("executor devolveu erro: %v", err)
	}
	return out
}

// creditosSFTP são os campos de ligação usados na maioria dos testes.
func creditosSFTP(remotePath string) map[string]any {
	return map[string]any{
		"host":       "sftp.banco.ao",
		"user":       "integracao",
		"password":   "segredo-do-banco-2026",
		"remotePath": remotePath,
	}
}

// creditosFTP são os mesmos campos para o protocolo FTP.
func creditosFTP(remotePath string) map[string]any {
	return map[string]any{
		"host":       "ftp.parceiro.ao",
		"user":       "integracao",
		"password":   "segredo-do-parceiro-2026",
		"remotePath": remotePath,
	}
}

// ─── LISTAGEM ─────────────────────────────────────────────────────────────────

func TestSFTPListDevolveFicheirosEContagem(t *testing.T) {
	extrato := []byte("conta;saldo\n0001234567;1500.00\n")
	reconciliacao := []byte("a;b\n1;2\n")

	fake := newFakeTransfer()
	fake.guardar("/entrada/extrato_2026_03.csv", extrato)
	fake.guardar("/entrada/reconciliacao.csv", reconciliacao)

	received := instalarTransporteFalso(t, &dialSFTP, fake)

	out := runNode(t, SFTPListExecutor, "sftp", creditosSFTP("/entrada"), nil)

	if out["count"] != 2 {
		t.Fatalf("esperava 2 ficheiros, veio %v", out["count"])
	}

	files, ok := out["files"].([]any)
	if !ok {
		t.Fatalf("'files' devia ser um array, veio %T", out["files"])
	}
	if len(files) != 2 {
		t.Fatalf("esperava 2 entradas na lista, vieram %d", len(files))
	}

	// A forma da entrada é o contrato com os nós a jusante, por isso é
	// verificada chave a chave.
	primeiro, ok := files[0].(map[string]any)
	if !ok {
		t.Fatalf("cada ficheiro devia ser um objeto, veio %T", files[0])
	}
	for _, chave := range []string{"name", "size", "mode", "modified", "isDir"} {
		if _, existe := primeiro[chave]; !existe {
			t.Errorf("falta a chave %q na entrada do ficheiro: %v", chave, primeiro)
		}
	}
	if primeiro["name"] != "extrato_2026_03.csv" {
		t.Errorf("nome errado: %v", primeiro["name"])
	}
	if primeiro["size"] != int64(len(extrato)) {
		t.Errorf("tamanho errado: %v", primeiro["size"])
	}
	if primeiro["mode"] != "-rw-r--r--" {
		t.Errorf("modo errado: %v", primeiro["mode"])
	}
	if primeiro["modified"] != "2026-03-14T09:30:00Z" {
		t.Errorf("data em formato inesperado: %v", primeiro["modified"])
	}
	if primeiro["isDir"] != false {
		t.Errorf("um ficheiro normal não é um diretório: %v", primeiro["isDir"])
	}

	// O caminho escrito no painel tem de chegar ao servidor tal e qual, e sem a
	// porta configurada a ligação usa a do protocolo.
	if fake.listedPath != "/entrada" {
		t.Errorf("caminho remoto errado: %v", fake.listedPath)
	}
	if received.port != defaultSFTPPort {
		t.Errorf("esperava a porta %d por omissão, veio %d", defaultSFTPPort, received.port)
	}
	if received.host != "sftp.banco.ao" {
		t.Errorf("host errado: %v", received.host)
	}

	// Uma sessão deixada aberta esgota o limite de ligações do parceiro, que nos
	// servidores legados é baixo.
	if !fake.closed {
		t.Error("a ligação devia ter sido fechada no fim")
	}
}

func TestFTPListDevolveFicheirosEContagem(t *testing.T) {
	fake := newFakeTransfer()
	fake.mode = "-" // o LIST do FTP não traz permissões; ver ftpEntryMode em transfer.go
	fake.guardar("/pub/remessa.csv", []byte("remessa;2026-03-14\n"))

	received := instalarTransporteFalso(t, &dialFTP, fake)

	out := runNode(t, FTPListExecutor, "ftp", creditosFTP("/pub"), nil)

	if out["count"] != 1 {
		t.Fatalf("esperava 1 ficheiro, veio %v", out["count"])
	}

	files := out["files"].([]any)
	entrada := files[0].(map[string]any)

	if entrada["name"] != "remessa.csv" {
		t.Errorf("nome errado: %v", entrada["name"])
	}
	// O FTP não transporta permissões Unix; o modo fica reduzido ao tipo e não
	// a uma string de permissões inventada.
	if entrada["mode"] != "-" {
		t.Errorf("esperava o modo '-' para um ficheiro FTP, veio %v", entrada["mode"])
	}
	if fake.listedPath != "/pub" {
		t.Errorf("caminho remoto errado: %v", fake.listedPath)
	}
	if received.port != defaultFTPPort {
		t.Errorf("esperava a porta %d por omissão, veio %d", defaultFTPPort, received.port)
	}
	if !fake.closed {
		t.Error("a ligação devia ter sido fechada no fim")
	}
}

// Um diretório sem ficheiros é normal (o parceiro ainda não depositou nada) e
// não pode ser um erro nem um campo ausente: o nó seguinte tem de poder iterar
// sobre uma lista vazia.
func TestSFTPListDiretorioVazioDevolveListaVazia(t *testing.T) {
	instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	out := runNode(t, SFTPListExecutor, "sftp", creditosSFTP("/entrada"), nil)

	if out["count"] != 0 {
		t.Errorf("esperava 0 ficheiros, veio %v", out["count"])
	}
	files, ok := out["files"].([]any)
	if !ok {
		t.Fatalf("'files' devia ser um array mesmo vazio, veio %T", out["files"])
	}
	if len(files) != 0 {
		t.Errorf("esperava a lista vazia, veio %v", files)
	}
}

// ─── DESCARGA ─────────────────────────────────────────────────────────────────

func TestSFTPDownloadPublicaBinario(t *testing.T) {
	usarStorageEmMemoria(t)

	conteudo := []byte("%PDF-1.7 extrato do banco")
	fake := newFakeTransfer()
	fake.guardar("/saida/extrato_2026_03.pdf", conteudo)
	instalarTransporteFalso(t, &dialSFTP, fake)

	out := runTransferNode(t, SFTPDownloadExecutor, creditosSFTP("/saida/extrato_2026_03.pdf"),
		orchestrator.WorkflowContext{"__executionId": "exec_sftp_download"})

	binMap, ok := out["$binary"].(map[string]any)
	if !ok {
		t.Fatalf("esperava $binary no resultado, chaves: %v", keysOf(out))
	}

	binary, ok := binMap["data"].(storage.BinaryObject)
	if !ok {
		t.Fatalf("esperava um storage.BinaryObject em $binary.data, veio %T", binMap["data"])
	}
	if binary.FileSize <= 0 {
		t.Errorf("o ficheiro guardado ficou vazio: %d bytes", binary.FileSize)
	}
	if binary.FileSize != int64(len(conteudo)) {
		t.Errorf("tamanho errado: esperava %d, veio %d", len(conteudo), binary.FileSize)
	}
	// O nome guardado é o último segmento do caminho remoto, não o caminho todo.
	if binary.FileName != "extrato_2026_03.pdf" {
		t.Errorf("nome do ficheiro errado: %v", binary.FileName)
	}

	sftpOut, ok := out["sftp"].(map[string]any)
	if !ok {
		t.Fatalf("esperava o resultado em 'sftp', veio %T", out["sftp"])
	}
	if sftpOut["fileName"] != "extrato_2026_03.pdf" {
		t.Errorf("fileName errado: %v", sftpOut["fileName"])
	}
	if sftpOut["fileSize"] != binary.FileSize {
		t.Errorf("fileSize do resultado não bate com o do storage: %v vs %d", sftpOut["fileSize"], binary.FileSize)
	}
	if sftpOut["remotePath"] != "/saida/extrato_2026_03.pdf" {
		t.Errorf("remotePath errado: %v", sftpOut["remotePath"])
	}

	// O que ficou no storage tem de ser exatamente o que o servidor tinha.
	stream, err := storage.ReadStream(context.Background(), binary.StoragePath)
	if err != nil {
		t.Fatalf("não consegui reabrir o binário: %v", err)
	}
	guardado, _ := io.ReadAll(stream)
	_ = stream.Close()

	if !bytes.Equal(guardado, conteudo) {
		t.Errorf("o conteúdo guardado não é o do servidor:\n  servidor: %q\n  storage:  %q", conteudo, guardado)
	}
}

func TestFTPDownloadPublicaBinario(t *testing.T) {
	usarStorageEmMemoria(t)

	conteudo := []byte("conta;saldo\n000999;250.00\n")
	fake := newFakeTransfer()
	fake.guardar("/pub/extrato.csv", conteudo)
	instalarTransporteFalso(t, &dialFTP, fake)

	out := runTransferNode(t, FTPDownloadExecutor, creditosFTP("/pub/extrato.csv"),
		orchestrator.WorkflowContext{"__executionId": "exec_ftp_download"})

	binMap, ok := out["$binary"].(map[string]any)
	if !ok {
		t.Fatalf("esperava $binary no resultado, chaves: %v", keysOf(out))
	}

	binary, ok := binMap["data"].(storage.BinaryObject)
	if !ok {
		t.Fatalf("esperava um storage.BinaryObject em $binary.data, veio %T", binMap["data"])
	}
	if binary.FileSize != int64(len(conteudo)) {
		t.Errorf("tamanho errado: esperava %d, veio %d", len(conteudo), binary.FileSize)
	}
	if binary.FileName != "extrato.csv" {
		t.Errorf("nome do ficheiro errado: %v", binary.FileName)
	}

	if out["ftp"].(map[string]any)["remotePath"] != "/pub/extrato.csv" {
		t.Errorf("remotePath errado: %v", out["ftp"].(map[string]any)["remotePath"])
	}
}

// A propriedade de $binary é configurável porque um workflow pode transportar
// vários ficheiros ao mesmo tempo.
func TestSFTPDownloadRespeitaPropriedadeBinaria(t *testing.T) {
	usarStorageEmMemoria(t)

	fake := newFakeTransfer()
	fake.guardar("/saida/extrato.csv", []byte("a;b\n"))
	instalarTransporteFalso(t, &dialSFTP, fake)

	data := creditosSFTP("/saida/extrato.csv")
	data["binaryPropertyName"] = "fatura"

	out := runTransferNode(t, SFTPDownloadExecutor, data, nil)

	binMap := out["$binary"].(map[string]any)
	if _, existe := binMap["fatura"]; !existe {
		t.Errorf("esperava o binário em $binary.fatura, veio %v", binMap)
	}
	if _, existe := binMap["data"]; existe {
		t.Error("a propriedade por omissão não devia estar preenchida quando outra é escolhida")
	}
}

// ─── ENVIO ────────────────────────────────────────────────────────────────────

func TestSFTPUploadLeBinarioDoContexto(t *testing.T) {
	usarStorageEmMemoria(t)

	conteudo := []byte("remessa;2026-03-14;1500000;AOA\n")
	stored, err := storage.SaveStream(context.Background(), "exec_upload", "remessa.csv", "text/csv", bytes.NewReader(conteudo))
	if err != nil {
		t.Fatalf("falha ao preparar o binário: %v", err)
	}

	fake := newFakeTransfer()
	instalarTransporteFalso(t, &dialSFTP, fake)

	out := runNode(t, SFTPUploadExecutor, "sftp", creditosSFTP("/entrada/remessa.csv"),
		orchestrator.WorkflowContext{"$binary": map[string]any{"data": stored}})

	if out["success"] != true {
		t.Errorf("esperava success=true, veio %v", out["success"])
	}
	if out["remotePath"] != "/entrada/remessa.csv" {
		t.Errorf("remotePath errado: %v", out["remotePath"])
	}
	// O tamanho é o que foi efetivamente enviado.
	if out["fileSize"] != int64(len(conteudo)) {
		t.Errorf("tamanho errado: esperava %d, veio %v", len(conteudo), out["fileSize"])
	}

	enviado, existe := fake.uploaded["/entrada/remessa.csv"]
	if !existe {
		t.Fatalf("o ficheiro não chegou ao servidor; recebidos: %v", fake.uploaded)
	}
	if !bytes.Equal(enviado, conteudo) {
		t.Errorf("o conteúdo enviado foi alterado:\n  esperado: %q\n  enviado:  %q", conteudo, enviado)
	}
	if !fake.closed {
		t.Error("a ligação devia ter sido fechada no fim")
	}
}

func TestFTPUploadLeBinarioDoContexto(t *testing.T) {
	usarStorageEmMemoria(t)

	conteudo := []byte("pagamento;0001234567;50000\n")
	stored, err := storage.SaveStream(context.Background(), "exec_upload_ftp", "pagamento.csv", "", bytes.NewReader(conteudo))
	if err != nil {
		t.Fatalf("falha ao preparar o binário: %v", err)
	}

	fake := newFakeTransfer()
	instalarTransporteFalso(t, &dialFTP, fake)

	out := runNode(t, FTPUploadExecutor, "ftp", creditosFTP("/pub/pagamento.csv"),
		orchestrator.WorkflowContext{"$binary": map[string]any{"data": stored}})

	if out["success"] != true {
		t.Errorf("esperava success=true, veio %v", out["success"])
	}
	if !bytes.Equal(fake.uploaded["/pub/pagamento.csv"], conteudo) {
		t.Errorf("o conteúdo enviado não é o esperado: %q", fake.uploaded["/pub/pagamento.csv"])
	}
}

// O que o download publica é o que o upload consome: é este o encadeamento que
// o motor faz entre dois nós, e o único que prova que o $binary dos dois se
// entende.
func TestSFTPDownloadEUploadPassamOBinario(t *testing.T) {
	usarStorageEmMemoria(t)

	conteudo := []byte("extrato;2026-03-14;saldo 1500.00\n")
	fake := newFakeTransfer()
	fake.guardar("/saida/extrato.csv", conteudo)
	instalarTransporteFalso(t, &dialSFTP, fake)

	baixado := runTransferNode(t, SFTPDownloadExecutor, creditosSFTP("/saida/extrato.csv"),
		orchestrator.WorkflowContext{"__executionId": "exec_roundtrip"})

	// O contexto que sai do download entra no upload tal como está.
	subido := runNode(t, SFTPUploadExecutor, "sftp", creditosSFTP("/entrada/extrato_recebido.csv"), baixado)

	if subido["success"] != true {
		t.Fatalf("o envio falhou: %v", subido)
	}
	if !bytes.Equal(fake.uploaded["/entrada/extrato_recebido.csv"], conteudo) {
		t.Errorf("o ficheiro deu a volta alterado:\n  esperado: %q\n  enviado:  %q",
			conteudo, fake.uploaded["/entrada/extrato_recebido.csv"])
	}
}

// ─── LIGAÇÃO E CONFIGURAÇÃO ───────────────────────────────────────────────────

// Um host em falta é um erro de configuração e tem de ser travado antes de abrir
// o socket: alguns servidores legados contam as tentativas falhadas e bloqueiam a
// conta.
func TestSFTPListSemHostNaoAbreLigacao(t *testing.T) {
	ligou := false

	original := dialSFTP
	dialSFTP = func(transferConfig) (transferClient, error) {
		ligou = true
		return newFakeTransfer(), nil
	}
	t.Cleanup(func() { dialSFTP = original })

	runNodeErr(t, SFTPListExecutor, map[string]any{
		"user":       "integracao",
		"password":   "segredo",
		"remotePath": "/entrada",
	})

	if ligou {
		t.Error("o nó devia ter falhado a validar antes de tentar ligar")
	}
}

func TestFTPListSemHostNaoAbreLigacao(t *testing.T) {
	ligou := false

	original := dialFTP
	dialFTP = func(transferConfig) (transferClient, error) {
		ligou = true
		return newFakeTransfer(), nil
	}
	t.Cleanup(func() { dialFTP = original })

	runNodeErr(t, FTPListExecutor, map[string]any{
		"user":       "integracao",
		"password":   "segredo",
		"remotePath": "/pub",
	})

	if ligou {
		t.Error("o nó devia ter falhado a validar antes de tentar ligar")
	}
}

func TestSFTPListSemCaminhoRemotoFalha(t *testing.T) {
	instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	runNodeErr(t, SFTPListExecutor, map[string]any{
		"host":     "sftp.banco.ao",
		"user":     "integracao",
		"password": "segredo",
	})
}

func TestSFTPPortaExplicitaSobrepoeAPredefinicao(t *testing.T) {
	received := instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	data := creditosSFTP("/entrada")
	data["port"] = float64(2222)

	runNode(t, SFTPListExecutor, "sftp", data, nil)

	if received.port != 2222 {
		t.Errorf("a porta configurada foi ignorada: veio %d", received.port)
	}
}

func TestSFTPPortaInvalidaFalha(t *testing.T) {
	instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	data := creditosSFTP("/entrada")
	data["port"] = float64(70000)

	runNodeErr(t, SFTPListExecutor, data)
}

// O host e o caminho podem vir de uma credencial ou de um nó anterior: o que o
// teste garante é que são resolvidos antes de chegar ao servidor.
func TestSFTPListResolveTemplates(t *testing.T) {
	fake := newFakeTransfer()
	fake.guardar("/entrada/2026/03/extrato.csv", []byte("a;b\n"))
	received := instalarTransporteFalso(t, &dialSFTP, fake)

	ctx := orchestrator.WorkflowContext{"json": map[string]any{
		"servidor": "sftp.parceiro.ao",
		"pasta":    "/entrada/2026/03",
	}}

	runNode(t, SFTPListExecutor, "sftp", map[string]any{
		"host":       "{{ $json.servidor }}",
		"user":       "integracao",
		"password":   "segredo",
		"remotePath": "{{ $json.pasta }}",
	}, ctx)

	if received.host != "sftp.parceiro.ao" {
		t.Errorf("o host não foi resolvido a partir do contexto: %q", received.host)
	}
	if fake.listedPath != "/entrada/2026/03" {
		t.Errorf("o caminho remoto não foi resolvido a partir do contexto: %q", fake.listedPath)
	}
}

// ─── ERROS DO SERVIDOR ────────────────────────────────────────────────────────

func TestSFTPDownloadFicheiroInexistenteFalha(t *testing.T) {
	usarStorageEmMemoria(t)
	instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	runNodeErr(t, SFTPDownloadExecutor, creditosSFTP("/saida/nao_existe.csv"))
}

func TestFTPDownloadFicheiroInexistenteFalha(t *testing.T) {
	usarStorageEmMemoria(t)
	instalarTransporteFalso(t, &dialFTP, newFakeTransfer())

	runNodeErr(t, FTPDownloadExecutor, creditosFTP("/pub/nao_existe.csv"))
}

func TestSFTPUploadSemBinarioNoContextoFalha(t *testing.T) {
	instalarTransporteFalso(t, &dialSFTP, newFakeTransfer())

	// Contexto sem $binary nenhum: o nó não pode inventar um ficheiro vazio para
	// enviar, porque isso sobrescreveria o destino no parceiro com zero bytes.
	runNodeErr(t, SFTPUploadExecutor, creditosSFTP("/entrada/remessa.csv"))
}

func TestFTPUploadComPropriedadeBinariaAusenteFalha(t *testing.T) {
	usarStorageEmMemoria(t)

	stored, err := storage.SaveStream(context.Background(), "exec_ftp_upload", "remessa.csv", "", bytes.NewReader([]byte("x")))
	if err != nil {
		t.Fatalf("falha ao preparar o binário: %v", err)
	}

	instalarTransporteFalso(t, &dialFTP, newFakeTransfer())

	data := creditosFTP("/pub/remessa.csv")
	data["binaryPropertyName"] = "fatura"

	// O contexto tem $binary.data, mas o nó foi configurado para $binary.fatura.
	runNodeErrCtx(t, FTPUploadExecutor, data, orchestrator.WorkflowContext{
		"$binary": map[string]any{"data": stored},
	})
}

func TestSFTPListErroDoSobreviveSemTags(t *testing.T) {
	fake := newFakeTransfer()
	fake.remoteErr = fmt.Errorf("550 /entrada: permission denied")
	instalarTransporteFalso(t, &dialSFTP, fake)

	_, err := SFTPListExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{},
		Data:    creditosSFTP("/entrada"),
	})
	if err == nil {
		t.Fatal("esperava um erro do servidor")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("a mensagem do servidor devia sobreviver ao tratamento: %v", err)
	}
	if !strings.Contains(err.Error(), "/entrada") {
		t.Errorf("o erro devia dizer em que caminho falhou: %v", err)
	}
}

// ─── A PASSWORD NUNCA PODE SAIR ───────────────────────────────────────────────

// As mensagens de erro vêm de bibliotecas de terceiros e do próprio servidor
// remoto, portanto não há forma de as controlar na origem. O que este teste fixa
// é a garantia do lado de cá: mesmo um erro que ecoe a password é filtrado antes
// de ser devolvido, porque este texto acaba no histórico de execuções, que é
// consultável por qualquer membro do workspace.
func TestSFTPErroDeOperacaoNaoExpoeAPassword(t *testing.T) {
	const senha = "segredo-do-banco-2026"

	fake := newFakeTransfer()
	fake.remoteErr = fmt.Errorf("535 autenticação falhou para integracao (password %s)", senha)
	instalarTransporteFalso(t, &dialSFTP, fake)

	_, err := SFTPListExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{},
		Data:    creditosSFTP("/entrada"),
	})
	if err == nil {
		t.Fatal("esperava um erro")
	}
	if strings.Contains(err.Error(), senha) {
		t.Errorf("a password saiu na mensagem de erro: %v", err)
	}
	// O resto da mensagem tem de continuar a ser útil para diagnosticar.
	if !strings.Contains(err.Error(), "535") {
		t.Errorf("a filtragem levou informação útil atrás: %v", err)
	}
}

func TestFTPErroDeOperacaoNaoExpoeAPassword(t *testing.T) {
	const senha = "segredo-do-parceiro-2026"

	fake := newFakeTransfer()
	fake.remoteErr = fmt.Errorf("530 Login incorrect for password %s", senha)
	instalarTransporteFalso(t, &dialFTP, fake)

	_, err := FTPDownloadExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{},
		Data:    creditosFTP("/pub/extrato.csv"),
	})
	if err == nil {
		t.Fatal("esperava um erro")
	}
	if strings.Contains(err.Error(), senha) {
		t.Errorf("a password saiu na mensagem de erro: %v", err)
	}
}

// A falha de ligação é o caminho mais provável para uma password vazar: é a
// biblioteca de SSH ou de FTP que escreve a mensagem, e é ela que costuma incluir
// o que recebeu.
func TestSFTPErroDeLigacaoNaoExpoeAPassword(t *testing.T) {
	const senha = "segredo-do-banco-2026"

	fake := newFakeTransfer()
	fake.dialErr = fmt.Errorf("ssh: handshake failed: authentication error with password %s", senha)
	instalarTransporteFalso(t, &dialSFTP, fake)

	_, err := SFTPListExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{},
		Data:    creditosSFTP("/entrada"),
	})
	if err == nil {
		t.Fatal("esperava um erro de ligação")
	}
	if strings.Contains(err.Error(), senha) {
		t.Errorf("a password saiu na mensagem de erro de ligação: %v", err)
	}
}

// O erro de envio também tem de ser filtrado: é o mesmo caminho, com o binário
// já aberto.
func TestSFTPErroDeEnvioNaoExpoeAPassword(t *testing.T) {
	usarStorageEmMemoria(t)

	const senha = "segredo-do-banco-2026"

	stored, err := storage.SaveStream(context.Background(), "exec_leak", "remessa.csv", "", bytes.NewReader([]byte("x")))
	if err != nil {
		t.Fatalf("falha ao preparar o binário: %v", err)
	}

	fake := newFakeTransfer()
	fake.remoteErr = fmt.Errorf("550 quota exceeded (password %s)", senha)
	instalarTransporteFalso(t, &dialSFTP, fake)

	_, err = SFTPUploadExecutor(context.Background(), orchestrator.ExecutorParams{
		Context: orchestrator.WorkflowContext{"$binary": map[string]any{"data": stored}},
		Data:    creditosSFTP("/entrada/remessa.csv"),
	})
	if err == nil {
		t.Fatal("esperava um erro de envio")
	}
	if strings.Contains(err.Error(), senha) {
		t.Errorf("a password saiu na mensagem de erro de envio: %v", err)
	}
}

// O resultado do nó é persistido e mostrado no editor: a password não pode
// aparecer lá, nem por via dos campos de ligação nem por descuido.
func TestSFTPResultadoNaoLevaAPassword(t *testing.T) {
	usarStorageEmMemoria(t)

	const senha = "segredo-do-banco-2026"

	fake := newFakeTransfer()
	fake.guardar("/saida/extrato.csv", []byte("conta;saldo\n"))
	instalarTransporteFalso(t, &dialSFTP, fake)

	out := runTransferNode(t, SFTPDownloadExecutor, creditosSFTP("/saida/extrato.csv"),
		orchestrator.WorkflowContext{"__executionId": "exec_leak_result"})

	serializado, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("falha ao serializar o resultado: %v", err)
	}
	if strings.Contains(string(serializado), senha) {
		t.Errorf("a password apareceu no resultado do nó: %s", serializado)
	}
}

func TestFTPResultadoNaoLevaAPassword(t *testing.T) {
	fake := newFakeTransfer()
	instalarTransporteFalso(t, &dialFTP, fake)

	out := runNode(t, FTPListExecutor, "ftp", creditosFTP("/pub"), nil)

	serializado, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("falha ao serializar o resultado: %v", err)
	}
	if strings.Contains(string(serializado), "segredo-do-parceiro-2026") {
		t.Errorf("a password apareceu no resultado do nó: %s", serializado)
	}
}
