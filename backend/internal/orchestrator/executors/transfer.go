package executors

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/storage"
	"github.com/jlaffaye/ftp"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// ─── SFTP / FTP NODES ─────────────────────────────────────────────────────────
//
// Seis nós para trocar ficheiros com servidores SFTP e FTP, o que bancos e
// instituições públicas em Angola ainda usam para extratos, reconciliações e
// remessas. Ver internal/node_definition/transfer_nodes.go para o porquê.
//
// Os dois protocolos partilham a mesma implementação: só mudam o dialer e a porta
// predefinida. Duplicar a lógica deixaria as duas versões a divergir à primeira
// correção feita só de um lado.

const (
	defaultSFTPPort = 22
	defaultFTPPort  = 21

	// transferTimeout limita o estabelecimento da ligação e da sessão. Não é o
	// tempo da transferência: um extrato grande pode demorar mais do que isto a
	// passar, e cortá-lo a meio deixaria um ficheiro truncado no destino.
	transferTimeout = 30 * time.Second
)

// transferFile descreve uma entrada remota sem depender do protocolo. O LIST do
// SFTP e o do FTP não devolvem a mesma coisa, e o resultado do nó tem de ser
// igual para os dois, ou um workflow deixaria de funcionar ao trocar de protocolo.
type transferFile struct {
	Name     string
	Size     int64
	Mode     string
	Modified time.Time
	IsDir    bool
}

// transferClient é uma ligação já autenticada a um servidor SFTP ou FTP.
//
// Os executores não falam com o *sftp.Client nem com o *ftp.ServerConn
// diretamente: pedem a ligação a dialSFTP ou a dialFTP e trabalham só com esta
// interface.
//
// A razão é testabilidade. Não há servidor SFTP nem FTP a correr nos testes, e
// sem esta costura os seis nós só seriam verificáveis contra um servidor a
// sério — o que na prática significa não serem verificados de todo. Os testes
// substituem aquelas duas variáveis por uma implementação em memória e
// exercitam listagem, download, upload e caminhos de erro sem abrir um socket.
type transferClient interface {
	List(ctx context.Context, remotePath string) ([]transferFile, error)
	Download(ctx context.Context, remotePath string) (io.ReadCloser, error)
	Upload(ctx context.Context, remotePath string, reader io.Reader) error
	Close() error
}

// transferDialer abre e autentica a ligação. É o tipo de dialSFTP e dialFTP.
type transferDialer func(cfg transferConfig) (transferClient, error)

// transferConfig reúne os campos de ligação comuns aos seis nós.
type transferConfig struct {
	host       string
	port       int
	user       string
	password   string
	privateKey string
}

// address devolve o endereço host:porta usado pelo dialer.
func (c transferConfig) address() string {
	return net.JoinHostPort(c.host, strconv.Itoa(c.port))
}

// dialSFTP e dialFTP são os pontos de substituição dos testes. Ficam como
// variáveis de pacote, e não como funções chamadas diretamente, precisamente
// para que o teste as possa trocar por um transporte falso.
var (
	dialSFTP transferDialer = dialSFTPClient
	dialFTP  transferDialer = dialFTPClient
)

// readTransferConfig lê e valida os campos de ligação.
//
// A validação acontece antes de qualquer socket: um host em falta é um erro de
// configuração e não deve gastar uma tentativa de ligação contra o parceiro, que
// alguns servidores legados contam e bloqueiam.
func readTransferConfig(data map[string]any, ctx orchestrator.WorkflowContext, defaultPort int) (transferConfig, error) {
	host := strings.TrimSpace(renderNodeString(data, "host", ctx))
	if host == "" {
		return transferConfig{}, fmt.Errorf("o host do servidor é obrigatório")
	}

	port, err := renderNodePort(data, "port", ctx, defaultPort)
	if err != nil {
		return transferConfig{}, err
	}

	return transferConfig{
		host:       host,
		port:       port,
		user:       strings.TrimSpace(renderNodeString(data, "user", ctx)),
		password:   renderNodeString(data, "password", ctx),
		privateKey: renderNodeString(data, "privateKey", ctx),
	}, nil
}

// renderNodePort resolve a porta, que tanto pode chegar como número do painel
// como texto vindo de um template.
func renderNodePort(data map[string]any, key string, ctx orchestrator.WorkflowContext, fallback int) (int, error) {
	rendered := strings.TrimSpace(renderNodeString(data, key, ctx))
	if rendered == "" {
		return fallback, nil
	}

	port, err := strconv.Atoi(rendered)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("a porta %q não é válida: usa um número entre 1 e 65535", rendered)
	}
	return port, nil
}

// redactSecret devolve o erro com a password substituída por "***".
//
// Os erros destas bibliotecas nascem do diálogo com um servidor remoto e de
// código de terceiros, portanto não há garantia nenhuma de que não ecoem o que
// lhes foi passado. Um erro que chegue ao histórico de execuções com a password
// lá dentro é a credencial de integração do banco exposta a quem consultar esse
// histórico. Perder a mensagem original é o preço aceitável por não correr esse
// risco, e é por isso que a substituição é aplicada a tudo o que sai daqui.
func redactSecret(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}

	message := strings.ReplaceAll(err.Error(), secret, "***")
	if message == err.Error() {
		return err
	}
	return errors.New(message)
}

// transferVarName resolve o nome da variável do contexto, com o mesmo
// comportamento de omissão usado pelos restantes nós nativos.
func transferVarName(data map[string]any, fallback string) string {
	varName := strings.TrimSpace(maputil.GetString(data, "variableName", fallback))
	if varName == "" {
		return fallback
	}
	return varName
}

// transferBinaryProperty resolve a propriedade de $binary usada pelo nó.
func transferBinaryProperty(data map[string]any) string {
	property := strings.TrimSpace(maputil.GetString(data, "binaryPropertyName", "data"))
	if property == "" {
		return "data"
	}
	return property
}

// ─── SFTP_LIST / FTP_LIST ─────────────────────────────────────────────────────

func SFTPListExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferList(ctx, params, dialSFTP, defaultSFTPPort, "sftp")
}

func FTPListExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferList(ctx, params, dialFTP, defaultFTPPort, "ftp")
}

// executeTransferList é a listagem partilhada pelos dois protocolos.
func executeTransferList(ctx context.Context, params orchestrator.ExecutorParams, dial transferDialer, defaultPort int, defaultVarName string) (orchestrator.WorkflowContext, error) {
	cfg, err := readTransferConfig(params.Data, params.Context, defaultPort)
	if err != nil {
		return nil, err
	}

	remotePath := strings.TrimSpace(renderNodeString(params.Data, "remotePath", params.Context))
	if remotePath == "" {
		return nil, fmt.Errorf("o caminho remoto a listar é obrigatório")
	}

	client, err := dial(cfg)
	if err != nil {
		return nil, fmt.Errorf("não consegui ligar a %s: %w", cfg.address(), redactSecret(err, cfg.password))
	}
	defer func() { _ = client.Close() }()

	files, err := client.List(ctx, remotePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao listar %q em %s: %w", remotePath, cfg.address(), redactSecret(err, cfg.password))
	}

	// O array é sempre materializado, mesmo vazio: um nó a jusante que itere
	// sobre 'files' não deve ter de distinguir "sem ficheiros" de "sem campo".
	items := make([]any, 0, len(files))
	for _, file := range files {
		items = append(items, map[string]any{
			"name":     file.Name,
			"size":     file.Size,
			"mode":     file.Mode,
			"modified": file.Modified.UTC().Format(time.RFC3339),
			"isDir":    file.IsDir,
		})
	}

	return setPathInContext(map[string]any{}, transferVarName(params.Data, defaultVarName), map[string]any{
		"files": items,
		"count": len(items),
	}), nil
}

// ─── SFTP_DOWNLOAD / FTP_DOWNLOAD ─────────────────────────────────────────────

func SFTPDownloadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferDownload(ctx, params, dialSFTP, defaultSFTPPort, "sftp")
}

func FTPDownloadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferDownload(ctx, params, dialFTP, defaultFTPPort, "ftp")
}

// executeTransferDownload descarrega para o storage e publica $binary.
func executeTransferDownload(ctx context.Context, params orchestrator.ExecutorParams, dial transferDialer, defaultPort int, defaultVarName string) (orchestrator.WorkflowContext, error) {
	cfg, err := readTransferConfig(params.Data, params.Context, defaultPort)
	if err != nil {
		return nil, err
	}

	remotePath := strings.TrimSpace(renderNodeString(params.Data, "remotePath", params.Context))
	if remotePath == "" {
		return nil, fmt.Errorf("o caminho remoto do ficheiro a descarregar é obrigatório")
	}

	binaryProperty := transferBinaryProperty(params.Data)

	client, err := dial(cfg)
	if err != nil {
		return nil, fmt.Errorf("não consegui ligar a %s: %w", cfg.address(), redactSecret(err, cfg.password))
	}
	defer func() { _ = client.Close() }()

	stream, err := client.Download(ctx, remotePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao descarregar %q de %s: %w", remotePath, cfg.address(), redactSecret(err, cfg.password))
	}
	defer func() { _ = stream.Close() }()

	// path.Base e não filepath.Base: o caminho é do servidor remoto, que é POSIX
	// mesmo quando o workflow corre em Windows. filepath.Base cortaria em "\" e
	// devolveria o caminho inteiro como nome de ficheiro.
	fileName := path.Base(remotePath)

	executionID := maputil.GetString(params.Context, "__executionId", "exec_direct")
	binary, err := storage.SaveStream(ctx, executionID, fileName, "", stream)
	if err != nil {
		return nil, fmt.Errorf("falha ao guardar %q no storage: %w", remotePath, err)
	}

	result := setPathInContext(map[string]any{}, transferVarName(params.Data, defaultVarName), map[string]any{
		"fileName":   binary.FileName,
		"fileSize":   binary.FileSize,
		"remotePath": remotePath,
	})

	// $binary viaja no mesmo contexto devolvido, como no nó HTTP Request, e não
	// numa chave própria: é assim que getBinaryObjectFromContext o encontra
	// quando um nó de upload o for consumir, quer esteja na raiz quer dentro da
	// variável deste nó.
	result["$binary"] = map[string]any{binaryProperty: binary}
	return result, nil
}

// ─── SFTP_UPLOAD / FTP_UPLOAD ─────────────────────────────────────────────────

func SFTPUploadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferUpload(ctx, params, dialSFTP, defaultSFTPPort, "sftp")
}

func FTPUploadExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	return executeTransferUpload(ctx, params, dialFTP, defaultFTPPort, "ftp")
}

// executeTransferUpload envia para o servidor o ficheiro que estiver em $binary.
func executeTransferUpload(ctx context.Context, params orchestrator.ExecutorParams, dial transferDialer, defaultPort int, defaultVarName string) (orchestrator.WorkflowContext, error) {
	cfg, err := readTransferConfig(params.Data, params.Context, defaultPort)
	if err != nil {
		return nil, err
	}

	remotePath := strings.TrimSpace(renderNodeString(params.Data, "remotePath", params.Context))
	if remotePath == "" {
		return nil, fmt.Errorf("o caminho remoto de destino é obrigatório")
	}

	binaryProperty := transferBinaryProperty(params.Data)
	binary, found := getBinaryObjectFromContext(params.Context, binaryProperty)
	if !found || binary.StoragePath == "" {
		return nil, fmt.Errorf("não encontrei o binário $binary.%s no contexto; liga este nó a um nó que produza um ficheiro", binaryProperty)
	}

	stream, err := storage.ReadStream(ctx, binary.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("falha ao abrir $binary.%s no storage: %w", binaryProperty, err)
	}
	defer func() { _ = stream.Close() }()

	client, err := dial(cfg)
	if err != nil {
		return nil, fmt.Errorf("não consegui ligar a %s: %w", cfg.address(), redactSecret(err, cfg.password))
	}
	defer func() { _ = client.Close() }()

	// O tamanho é contado à saída e não lido de binary.FileSize: aquele valor
	// vem dos metadados e pode estar a zero se o objeto tiver sido construído à
	// mão por outro nó, o que daria um "enviado com sucesso, 0 bytes" enganador.
	counter := &transferCounter{}
	if err := client.Upload(ctx, remotePath, io.TeeReader(stream, counter)); err != nil {
		return nil, fmt.Errorf("falha ao enviar para %q em %s: %w", remotePath, cfg.address(), redactSecret(err, cfg.password))
	}

	return setPathInContext(map[string]any{}, transferVarName(params.Data, defaultVarName), map[string]any{
		"remotePath": remotePath,
		"fileSize":   counter.total,
		"success":    true,
	}), nil
}

// transferCounter conta os bytes efetivamente entregues ao servidor.
type transferCounter struct {
	total int64
}

func (c *transferCounter) Write(p []byte) (int, error) {
	c.total += int64(len(p))
	return len(p), nil
}

// ─── LIGAÇÕES REAIS ───────────────────────────────────────────────────────────

// sftpClient liga o *sftp.Client, e o *ssh.Client que o sustenta, à interface.
type sftpClient struct {
	client *sftp.Client
	ssh    *ssh.Client
}

func (c *sftpClient) List(ctx context.Context, remotePath string) ([]transferFile, error) {
	entries, err := c.client.ReadDirContext(ctx, remotePath)
	if err != nil {
		return nil, err
	}

	files := make([]transferFile, 0, len(entries))
	for _, entry := range entries {
		files = append(files, transferFile{
			Name:     entry.Name(),
			Size:     entry.Size(),
			Mode:     entry.Mode().String(),
			Modified: entry.ModTime(),
			IsDir:    entry.IsDir(),
		})
	}
	return files, nil
}

func (c *sftpClient) Download(_ context.Context, remotePath string) (io.ReadCloser, error) {
	return c.client.Open(remotePath)
}

func (c *sftpClient) Upload(_ context.Context, remotePath string, reader io.Reader) error {
	file, err := c.client.Create(remotePath)
	if err != nil {
		return err
	}

	if _, err := io.Copy(file, reader); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}

func (c *sftpClient) Close() error {
	// Fechar a sessão SFTP não fecha a ligação SSH que a transporta; são duas
	// coisas distintas e ambas têm de ser fechadas, ou o processo do servidor
	// fica pendurado até ao timeout.
	sessionErr := c.client.Close()
	if err := c.ssh.Close(); sessionErr == nil {
		return err
	}
	return sessionErr
}

// dialSFTPClient abre a ligação SSH e o canal SFTP por cima dela.
func dialSFTPClient(cfg transferConfig) (transferClient, error) {
	auth := make([]ssh.AuthMethod, 0, 2)

	if strings.TrimSpace(cfg.privateKey) != "" {
		signer, err := ssh.ParsePrivateKey([]byte(cfg.privateKey))
		if err != nil {
			return nil, fmt.Errorf("a chave privada não é um PEM válido: %w", redactSecret(err, cfg.password))
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}
	if cfg.password != "" {
		auth = append(auth, ssh.Password(cfg.password))
	}
	if len(auth) == 0 {
		return nil, fmt.Errorf("é preciso indicar uma password ou uma chave privada para autenticar no servidor")
	}

	sshConfig := &ssh.ClientConfig{
		User: cfg.user,
		Auth: auth,
		// As instituições que ainda expõem SFTP raramente publicam uma chave de
		// host estável — mudam de servidor sem avisar e não fornecem a
		// fingerprint —, portanto a verificação estrita inviabilizaria a
		// integração na maior parte dos casos reais. Fica registado que a
		// ligação é, por isso, vulnerável a um ataque man-in-the-middle: só é
		// tão confiável como a rede onde corre.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), //nolint:gosec
		Timeout:         transferTimeout,
	}

	conn, err := ssh.Dial("tcp", cfg.address(), sshConfig)
	if err != nil {
		return nil, err
	}

	client, err := sftp.NewClient(conn)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &sftpClient{client: client, ssh: conn}, nil
}

// ftpClient liga o *ftp.ServerConn à interface.
type ftpClient struct {
	conn *ftp.ServerConn
}

func (c *ftpClient) List(ctx context.Context, remotePath string) ([]transferFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	entries, err := c.conn.List(remotePath)
	if err != nil {
		return nil, err
	}

	files := make([]transferFile, 0, len(entries))
	for _, entry := range entries {
		files = append(files, transferFile{
			Name:     entry.Name,
			Size:     int64(entry.Size),
			Mode:     ftpEntryMode(entry),
			Modified: entry.Time,
			IsDir:    entry.Type == ftp.EntryTypeFolder,
		})
	}
	return files, nil
}

func (c *ftpClient) Download(ctx context.Context, remotePath string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.conn.Retr(remotePath)
}

func (c *ftpClient) Upload(ctx context.Context, remotePath string, reader io.Reader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.conn.Stor(remotePath, reader)
}

func (c *ftpClient) Close() error {
	return c.conn.Quit()
}

// ftpEntryMode devolve o que o protocolo deixa saber sobre o modo. O LIST do FTP
// não transporta permissões Unix e a biblioteca guarda apenas o tipo, portanto
// fica o prefixo que um 'ls -l' mostraria — em vez de uma string de permissões
// inventada, que pareceria real sem o ser e levaria a decisões erradas.
func ftpEntryMode(entry *ftp.Entry) string {
	switch entry.Type {
	case ftp.EntryTypeFolder:
		return "d"
	case ftp.EntryTypeLink:
		return "l"
	default:
		return "-"
	}
}

// dialFTPClient abre a ligação FTP e autentica-se.
func dialFTPClient(cfg transferConfig) (transferClient, error) {
	// FTP simples e não FTPS, porque é o que estes servidores legados expõem. O
	// tráfego, password incluída, segue em claro na rede.
	conn, err := ftp.DialTimeout(cfg.address(), transferTimeout)
	if err != nil {
		return nil, err
	}

	if err := conn.Login(cfg.user, cfg.password); err != nil {
		_ = conn.Quit()
		return nil, err
	}

	return &ftpClient{conn: conn}, nil
}
