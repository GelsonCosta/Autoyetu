package webhook

type WebhookNodeSettings struct {
	NodeID            string `json:"node_id"`
	HTTPMethod        string `json:"http_method"`
	WebhookPath       string `json:"webhook_path"`
	Authentication    string `json:"authentication"` // "none", "basicAuth", "headerAuth", "jwtAuth"
	BasicAuthUser     string `json:"basic_auth_user"`
	BasicAuthPassword string `json:"basic_auth_password"`
	HeaderAuthName    string `json:"header_auth_name"`
	HeaderAuthValue   string `json:"header_auth_value"`
	JWTSecret         string `json:"jwt_secret"`
	VerifyToken       string `json:"verify_token,omitempty"`
	RespondMode       string `json:"respond_mode"` // "immediately", "lastNode", "respondNode"
	ResponseCode      int    `json:"response_code"`
	ResponseMessage   string `json:"response_message"`
	RequireSignature  bool   `json:"require_signature"`
}

type WebhookConfig struct {
	ActiveVersion    int                            `json:"active_version"`
	WebhookSecret    string                         `json:"webhook_secret"`
	RequireSignature bool                           `json:"require_signature"`
	HasRespondNode   bool                           `json:"has_respond_node"`
	UserID           uint                           `json:"created_by_user_id"`
	WorkspaceID      string                         `json:"workspace_id"`
	WebhookPaths     map[string]string              `json:"webhook_paths,omitempty"`
	WebhookMethods   map[string]string              `json:"webhook_methods,omitempty"`
	NodesSettings    map[string]WebhookNodeSettings `json:"nodes_settings,omitempty"`

	// ChatSettings é a configuração do nó de chat, quando o workflow tem um. Vive fora de
	// NodesSettings de propósito — ver Service.ExtractChatSettings.
	ChatSettings *WebhookNodeSettings `json:"chat_settings,omitempty"`
}
