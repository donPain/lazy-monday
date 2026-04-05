package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"time"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

type AuthHandler struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	TokenChan    chan string
	ErrChan      chan error
	server       *http.Server
}

func NewAuthHandler(clientID, clientSecret string) *AuthHandler {
	return &AuthHandler{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  "http://localhost:8080/callback",
		TokenChan:    make(chan string),
		ErrChan:      make(chan error),
	}
}

// StartLogin inicia o fluxo OAuth
func (h *AuthHandler) StartLogin() error {
	// 1. Inicia servidor de callback em background
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", h.handleCallback)
	h.server = &http.Server{Addr: ":8080", Handler: mux}

	go func() {
		if err := h.server.ListenAndServe(); err != http.ErrServerClosed {
			h.ErrChan <- err
		}
	}()

	// 2. Constrói URL de autorização
	authURL := fmt.Sprintf(
		"https://auth.monday.com/oauth2/authorize?client_id=%s&redirect_uri=%s",
		h.ClientID, url.QueryEscape(h.RedirectURI),
	)

	// 3. Abre o navegador
	fmt.Println("Abrindo navegador para autenticação...")
	return openBrowser(authURL)
}

func (h *AuthHandler) handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Código não encontrado", http.StatusBadRequest)
		return
	}

	// Troca o código pelo token
	token, err := h.exchangeCodeForToken(code)
	if err != nil {
		h.ErrChan <- err
		http.Error(w, "Erro ao trocar token", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "<h1>Autenticação concluída!</h1><p>Você pode fechar esta aba e voltar para o terminal.</p>")
	
	h.TokenChan <- token
	
	// Encerra o servidor em breve
	go func() {
		time.Sleep(2 * time.Second)
		h.server.Shutdown(context.Background())
	}()
}

func (h *AuthHandler) exchangeCodeForToken(code string) (string, error) {
	data := url.Values{}
	data.Set("client_id", h.ClientID)
	data.Set("client_secret", h.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", h.RedirectURI)

	resp, err := http.PostForm("https://auth.monday.com/oauth2/token", data)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var res TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	return res.AccessToken, nil
}

func openBrowser(url string) error {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}
	return err
}
