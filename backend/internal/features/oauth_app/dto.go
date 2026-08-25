package oauth_app

type RegisterOAuthAppRequest struct {
	Name         string `json:"name" binding:"required"`
	ClientID     string `json:"client_id" binding:"required"`
	ClientSecret string `json:"client_secret" binding:"required"`
	AuthURL      string `json:"auth_url" binding:"required"`
	TokenURL     string `json:"token_url" binding:"required"`
	Scopes       string `json:"scopes"`
}

type UpdateOAuthAppRequest struct {
	Name         string `json:"name"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	AuthURL      string `json:"auth_url"`
	TokenURL     string `json:"token_url"`
	Scopes       string `json:"scopes"`
}
