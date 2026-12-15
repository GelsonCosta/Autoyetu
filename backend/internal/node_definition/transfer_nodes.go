package node_definition

import "strconv"

// ─── SFTP / FTP NODES ─────────────────────────────────────────────────────────
//
// Bancos e instituições públicas em Angola continuam a trocar ficheiros por SFTP
// e por FTP: extratos, ficheiros de reconciliação, folhas de pagamento e remessas
// saem e entram por aí, muitas vezes de servidores que já não são atualizados há
// anos e cujo único interface é mesmo este. É integração legada, mas sem ela
// qualquer workflow que dependa de um desses parceiros acaba num nó Code com uma
// biblioteca colada à mão.
//
// São seis nós, três por protocolo, com a mesma forma:
//
//	*_LIST     lista um diretório remoto
//	*_DOWNLOAD descarrega um ficheiro para o storage e publica $binary
//	*_UPLOAD   envia para o servidor o ficheiro que estiver em $binary
//
// Os dois protocolos partilham a mesma integração porque, na prática, quem usa um
// costuma ter o outro: o mesmo parceiro expõe SFTP para uns serviços e FTP para
// outros, e separá-los em duas entradas do catálogo só obrigaria a procurar duas
// vezes pelo mesmo servidor.

const (
	transferRootCategoryID = "data_transformation"
	transferIntegrationID  = "transfer_ops"
	transferGroupID        = "transfer_actions"
)

// transferServerProperties devolve os campos de ligação comuns aos seis nós.
// protocol entra nas descrições ("SFTP" ou "FTP") e defaultPort é a porta
// predefinida do protocolo, porque os dois não a partilham.
func transferServerProperties(protocol string, defaultPort int) []NodeProperty {
	properties := []NodeProperty{
		{
			DisplayName: "Servidor",
			Name:        "host",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. sftp.banco.ao",
			Description: "Nome ou endereço IP do servidor " + protocol + ". Aceita expressões e templates, para apontar a ambientes diferentes sem editar o nó.",
		},
		{
			DisplayName: "Porta",
			Name:        "port",
			Type:        "number",
			Default:     float64(defaultPort),
			Description: "Porta do servidor " + protocol + ". A predefinição é a do protocolo, " + strconv.Itoa(defaultPort) + "; só a mudes se o parceiro usar uma porta não normalizada.",
		},
		{
			DisplayName: "Utilizador",
			Name:        "user",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. integracao",
			Description: "Utilizador de autenticação no servidor remoto. Costuma ser uma conta dedicada à integração, com acesso restrito a um diretório.",
		},
		{
			DisplayName: "Password",
			Name:        "password",
			Type:        "string",
			Placeholder: "e.g. {{ $credentials.transferPassword }}",
			Description: "Password de autenticação. Nunca é escrita em mensagens de erro, no histórico de execuções nem no resultado do nó.",
		},
	}

	// A chave privada só existe em SFTP: o FTP não tem autenticação por chave.
	if protocol == "SFTP" {
		properties = append(properties, NodeProperty{
			DisplayName: "Chave Privada (PEM)",
			Name:        "privateKey",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 5},
			Placeholder: "-----BEGIN OPENSSH PRIVATE KEY-----",
			Description: "Chave privada em PEM, alternativa à password. Se preencheres as duas, o servidor escolhe o método que aceitar. Preferível à password sempre que o parceiro a disponibilize, por não viajar pela rede.",
		})
	}

	return properties
}

// transferRemotePathProperty devolve o campo do caminho remoto, cuja descrição
// muda consoante a operação (diretório a listar, ficheiro a descarregar ou
// destino a escrever).
func transferRemotePathProperty(description string) NodeProperty {
	return NodeProperty{
		DisplayName: "Caminho Remoto",
		Name:        "remotePath",
		Type:        "string",
		Required:    true,
		Placeholder: "e.g. /entrada/extratos",
		Description: description,
	}
}

// transferBinaryPropertyField devolve o campo que liga o nó a $binary.
func transferBinaryPropertyField(description string) NodeProperty {
	return NodeProperty{
		DisplayName: "Propriedade Binária",
		Name:        "binaryPropertyName",
		Type:        "string",
		Default:     "data",
		Placeholder: "e.g. data",
		Description: description,
	}
}

// transferListProperties monta os campos dos nós de listagem.
func transferListProperties(protocol string, defaultPort int, varName string) []NodeProperty {
	return append(transferServerProperties(protocol, defaultPort),
		transferRemotePathProperty("Diretório remoto a listar. Aceita expressões e templates, para o diretório poder depender da data ou do parceiro tratado nessa execução."),
		variableNameProperty(varName, "files"),
	)
}

// transferDownloadProperties monta os campos dos nós de download.
func transferDownloadProperties(protocol string, defaultPort int, varName string) []NodeProperty {
	return append(transferServerProperties(protocol, defaultPort),
		transferRemotePathProperty("Ficheiro remoto a descarregar, incluindo o diretório. O nome do ficheiro guardado é o último segmento deste caminho."),
		transferBinaryPropertyField("Propriedade de $binary onde ficam os metadados do ficheiro descarregado (lida como {{ $binary.data }} pelos nós seguintes)."),
		variableNameProperty(varName, "fileName"),
	)
}

// transferUploadProperties monta os campos dos nós de upload.
func transferUploadProperties(protocol string, defaultPort int, varName string) []NodeProperty {
	return append(transferServerProperties(protocol, defaultPort),
		transferRemotePathProperty("Caminho de destino no servidor, com o nome do ficheiro. O diretório tem de existir: estes nós não criam diretórios remotos."),
		transferBinaryPropertyField("Propriedade de $binary com o ficheiro a enviar (por exemplo $binary.data). É preenchida por um nó de download, de leitura de ficheiro ou de anexo."),
		variableNameProperty(varName, "success"),
	)
}

// ─── SFTP_LIST ────────────────────────────────────────────────────────────────

var SFTPListDescriptor = NodeDescriptor{
	Type:           "SFTP_LIST",
	DisplayName:    "SFTP: Listar Ficheiros",
	Description:    "Lista um diretório de um servidor SFTP e devolve o que lá está, com nome, tamanho, modo, data de modificação e se é um diretório. É o nó que diz o que o parceiro depositou antes de o workflow decidir o que processar: um servidor onde caem ficheiros novos todos os dias só é automatizável se houver como os enumerar. Cada entrada sai em {{sftp.files}} e a contagem em {{sftp.count}}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"sftp", "ssh", "listar", "ficheiros", "diretorio", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferListProperties("SFTP", 22, "sftp"),
}

// ─── SFTP_DOWNLOAD ────────────────────────────────────────────────────────────

var SFTPDownloadDescriptor = NodeDescriptor{
	Type:           "SFTP_DOWNLOAD",
	DisplayName:    "SFTP: Descarregar Ficheiro",
	Description:    "Descarrega um ficheiro de um servidor SFTP e guarda-o no storage da plataforma, publicando-o em $binary. O conteúdo nunca passa pela memória do motor do workflow: é encaminhado em blocos, para que um extrato de centenas de megabytes não pese na execução. O resultado traz {{sftp.fileName}}, {{sftp.fileSize}} e {{sftp.remotePath}}, e o ficheiro fica acessível aos nós seguintes como {{ $binary.data }}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"sftp", "ssh", "descarregar", "download", "ficheiros", "binario", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferDownloadProperties("SFTP", 22, "sftp"),
}

// ─── SFTP_UPLOAD ──────────────────────────────────────────────────────────────

var SFTPUploadDescriptor = NodeDescriptor{
	Type:           "SFTP_UPLOAD",
	DisplayName:    "SFTP: Enviar Ficheiro",
	Description:    "Envia para um servidor SFTP o ficheiro que estiver em $binary, lendo-o do storage da plataforma em blocos. É o caminho de saída para os parceiros que só aceitam receber por SFTP, tipicamente remessas e ficheiros de pagamento gerados no próprio workflow. O resultado traz {{sftp.remotePath}}, {{sftp.fileSize}} e {{sftp.success}}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"sftp", "ssh", "enviar", "upload", "ficheiros", "binario", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferUploadProperties("SFTP", 22, "sftp"),
}

// ─── FTP_LIST ─────────────────────────────────────────────────────────────────

var FTPListDescriptor = NodeDescriptor{
	Type:           "FTP_LIST",
	DisplayName:    "FTP: Listar Ficheiros",
	Description:    "Lista um diretório de um servidor FTP e devolve o que lá está, com nome, tamanho, modo, data de modificação e se é um diretório. Serve os parceiros que nunca migraram para SFTP e ainda expõem FTP simples. O modo das entradas é apenas o tipo ('d' para diretório, 'l' para link, '-' para ficheiro), porque o LIST do FTP não transporta as permissões Unix. Cada entrada sai em {{ftp.files}} e a contagem em {{ftp.count}}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"ftp", "listar", "ficheiros", "diretorio", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferListProperties("FTP", 21, "ftp"),
}

// ─── FTP_DOWNLOAD ─────────────────────────────────────────────────────────────

var FTPDownloadDescriptor = NodeDescriptor{
	Type:           "FTP_DOWNLOAD",
	DisplayName:    "FTP: Descarregar Ficheiro",
	Description:    "Descarrega um ficheiro de um servidor FTP e guarda-o no storage da plataforma, publicando-o em $binary. O conteúdo é encaminhado em blocos, sem passar pela memória do motor. Atenção que o FTP simples não cifra a ligação nem a password: usa-o apenas em redes de confiança ou quando o parceiro não oferece alternativa. O resultado traz {{ftp.fileName}}, {{ftp.fileSize}} e {{ftp.remotePath}}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"ftp", "descarregar", "download", "ficheiros", "binario", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferDownloadProperties("FTP", 21, "ftp"),
}

// ─── FTP_UPLOAD ───────────────────────────────────────────────────────────────

var FTPUploadDescriptor = NodeDescriptor{
	Type:           "FTP_UPLOAD",
	DisplayName:    "FTP: Enviar Ficheiro",
	Description:    "Envia para um servidor FTP o ficheiro que estiver em $binary, lendo-o do storage da plataforma em blocos. É o caminho de saída para os parceiros que só aceitam receber por FTP. Tal como o download, a ligação não é cifrada. O resultado traz {{ftp.remotePath}}, {{ftp.fileSize}} e {{ftp.success}}.",
	Icon:           "server",
	Category:       "action",
	RootCategoryID: transferRootCategoryID,
	IntegrationID:  transferIntegrationID,
	GroupID:        transferGroupID,
	Tags:           []string{"ftp", "enviar", "upload", "ficheiros", "binario", "transferencia", "legado", "banco"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties:     transferUploadProperties("FTP", 21, "ftp"),
}
