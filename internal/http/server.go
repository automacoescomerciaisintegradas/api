package http

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"api-iau2/internal/common/legacy"
	"api-iau2/internal/common/storage/sqlite"
	"api-iau2/internal/config"
	"api-iau2/internal/modules/auth"
	"api-iau2/internal/modules/group"
	"api-iau2/internal/modules/instance"
	"api-iau2/internal/modules/kanban"
	"api-iau2/internal/modules/message"
	"api-iau2/internal/modules/proxy"
	"api-iau2/internal/modules/settings"
)

type Server struct {
	httpServer *http.Server
}

type infoResponse struct {
	Name           string    `json:"name"`
	PublicURL      string    `json:"publicUrl"`
	DBPath         string    `json:"dbPath"`
	SessionsDBPath string    `json:"sessionsDbPath"`
	StartedAt      time.Time `json:"startedAt"`
}

func New(cfg config.Config) *Server {
	startedAt := time.Now().UTC()
	mux := http.NewServeMux()

	// Logger middleware wrapper
	loggerMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("REQUEST: %s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})

	legacyClient := legacy.NewHTTPClient(cfg.LegacyAPIURL, cfg.LegacyAPIHost, cfg.LegacyAPIKey)
	legacyCRMClient := legacy.NewHTTPClient(cfg.LegacyCRMURL, "", "")

	settingsService := settings.NewService(cfg.DBPath)
	settingsHandler := settings.NewHandler(settingsService)

	// Settings / AI Routes
	mux.HandleFunc("/api/settings/all", settingsHandler.FetchAll)
	mux.HandleFunc("/api/settings/golang", settingsHandler.SaveGolang)
	mux.HandleFunc("/api/settings/golang/test", settingsHandler.TestGolang)
	mux.HandleFunc("/api/settings/evolution", settingsHandler.SaveEvolution)
	mux.HandleFunc("/api/evolution/test", settingsHandler.TestEvolution)
	mux.HandleFunc("/api/settings/mercadopago", settingsHandler.SaveMercadoPago)
	mux.HandleFunc("/api/settings/mercadopago/test", settingsHandler.TestMercadoPago)
	mux.HandleFunc("/api/settings/openai", settingsHandler.SaveOpenAI)
	mux.HandleFunc("/api/settings/openai/test", settingsHandler.TestOpenAI)
	mux.HandleFunc("/api/settings/openai/ollama/models", settingsHandler.GetOllamaModels)
	mux.HandleFunc("/api/settings/webhook/test", settingsHandler.TestWebhook)
	mux.HandleFunc("/api/settings/n8n", settingsHandler.SaveN8N)
	mux.HandleFunc("/api/settings/company", settingsHandler.SaveCompany)
	mux.HandleFunc("/api/settings/call-agent", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			settingsHandler.GetCallAgent(w, r)
		} else {
			settingsHandler.SaveCallAgent(w, r)
		}
	})
	mux.HandleFunc("/api/webhook/mercadopago/info", settingsHandler.GetMpWebhookInfo)
	mux.HandleFunc("/api/ai/agent-config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			settingsHandler.GetAgentConfig(w, r)
		} else {
			settingsHandler.SaveAgentConfig(w, r)
		}
	})
	mux.HandleFunc("/api/ai/test", settingsHandler.TestAgent)

	instanceStore, instanceStoreErr := sqlite.NewInstanceStore(cfg.DBPath)
	if instanceStoreErr == nil {
		instanceAdapter := instance.NewLegacyAdapter(legacyClient)
		instanceService := instance.NewService(instanceStore, instanceAdapter)
		instanceHandler := instance.NewHandler(instanceService)

		// V1 Routes
		mux.HandleFunc("/v1/instance/fetchInstances", instanceHandler.FetchInstances)
		mux.HandleFunc("/v1/instance/create", instanceHandler.CreateInstance)
		mux.HandleFunc("/v1/instance/connectionState/", instanceHandler.ConnectionState)
		mux.HandleFunc("/v1/instance/logout/", instanceHandler.LogoutInstance)
		mux.HandleFunc("/v1/instance/delete/", instanceHandler.DeleteInstance)

		// API Routes (Legacy frontend compatibility)
		mux.HandleFunc("/api/instance/fetchInstances", instanceHandler.FetchInstances)
		mux.HandleFunc("/api/instance/create", instanceHandler.CreateInstance)
		mux.HandleFunc("/api/instance/connectionState/", instanceHandler.LegacyConnectionState)
		mux.HandleFunc("/api/instance/logout/", instanceHandler.LegacyLogoutInstance)
		mux.HandleFunc("/api/instance/pairPhone/", instanceHandler.PairPhone)
		mux.HandleFunc("/api/chat/instances", instanceHandler.FetchInstances)

		// New routes for SIP & Webhook
		mux.HandleFunc("/api/instance/sip/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/setup") {
				instanceHandler.SetupSIP(w, r)
			} else {
				instanceHandler.GetSIP(w, r)
			}
		})
		mux.HandleFunc("/api/instance/webhook/", instanceHandler.GetWebhook)
		mux.HandleFunc("/api/instance/update/", instanceHandler.UpdateInstance)

		// QR Code & Connect Routes
		mux.HandleFunc("/v1/instance/connect/", instanceHandler.GetQRCode)
		mux.HandleFunc("/v1/instance/qrcode/", instanceHandler.GetQRCode)
		mux.HandleFunc("/api/instance/connect/", instanceHandler.GetQRCode)
		mux.HandleFunc("/api/instance/qrcode/", instanceHandler.GetQRCode)

		// Webhook Event Routes
		mux.HandleFunc("/v1/instance/events", instanceHandler.HandleEventWebhook)
		mux.HandleFunc("/v1/instance/events/", instanceHandler.HandleEventWebhook)
		mux.HandleFunc("/api/instance/events", instanceHandler.HandleEventWebhook)
		mux.HandleFunc("/api/instance/events/", instanceHandler.HandleEventWebhook)
		mux.HandleFunc("/api/instance/webhook/events", instanceHandler.HandleEventWebhook)
	}

	messageHandler := message.NewHandler(legacyClient)
	mux.HandleFunc("/v1/message/sendText/", messageHandler.ProxyMessage)
	mux.HandleFunc("/v1/message/sendWhatsAppAudio/", messageHandler.ProxyMessage)
	mux.HandleFunc("/v1/message/sendMedia/", messageHandler.ProxyMessage)

	// API Messaging Routes
	mux.HandleFunc("/api/iau2-api/send-text", messageHandler.ProxyMessage)
	mux.HandleFunc("/api/iau2-api/send-media", messageHandler.ProxyMessage)
	mux.HandleFunc("/api/iau2-api/channels/resolve-links", messageHandler.ResolveLinks)

	groupHandler := group.NewHandler(legacyClient)
	mux.HandleFunc("/v1/group/list/", groupHandler.ProxyGroup)

	authStore := auth.NewStore(cfg.DBPath)
	authHandler := auth.NewHandler(authStore, cfg.JWTSecret)

	// Auth routes — MUST be registered before the /v1/ and /api/ catch-all proxy
	mux.HandleFunc("/v1/auth/login", authHandler.Login)
	mux.HandleFunc("/v1/auth/register", authHandler.Register)
	mux.HandleFunc("/v1/auth/me", authHandler.Me)
	mux.HandleFunc("/v1/subscription/me", authHandler.SubscriptionMe)
	mux.HandleFunc("/api/auth/login", authHandler.Login)
	mux.HandleFunc("/api/auth/register", authHandler.Register)
	mux.HandleFunc("/api/auth/me", authHandler.Me)
	mux.HandleFunc("/api/subscription/me", authHandler.SubscriptionMe)

	kanbanStore, kanbanErr := kanban.NewStore(cfg.DBPath)
	if kanbanErr == nil {
		kanbanHandler := kanban.NewHandler(kanbanStore, filepath.Join(filepath.Dir(cfg.DBPath), "kanban_attachments"))

		mux.HandleFunc("/api/funnels", kanbanHandler.ListFunnels)
		mux.HandleFunc("/api/kanban/conversation/{id}/stage", kanbanHandler.GetConversationStage)
		mux.HandleFunc("/api/kanban/{id}/move-to-stage", kanbanHandler.MoveToStage)
		mux.HandleFunc("/api/kanban/{id}/remove", kanbanHandler.RemoveFromKanban)
		mux.HandleFunc("/api/conversations/{id}/scheduled-messages", kanbanHandler.ScheduledMessages)
		mux.HandleFunc("/api/conversations/{id}/scheduled-messages/{msgId}", kanbanHandler.ScheduledMessageItem)

		kanbanDispatcher := kanban.NewDispatcher(kanbanStore, kanban.ChatwootConfig{
			APIURL:    cfg.ChatwootAPIURL,
			APIToken:  cfg.ChatwootAPIToken,
			AccountID: cfg.ChatwootAccountID,
		})
		kanbanDispatcher.Start(context.Background(), 30*time.Second)
	} else {
		log.Printf("kanban module disabled: %v", kanbanErr)
	}

	proxyHandler := proxy.NewHandler(legacyClient, legacyCRMClient)
	mux.HandleFunc("/v1/", proxyHandler.ProxyRequest)
	mux.HandleFunc("/api/", proxyHandler.ProxyRequest)

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		payload := map[string]any{
			"ok":      true,
			"service": cfg.AppName,
			"status":  "ok",
		}
		if instanceStoreErr != nil {
			payload["db"] = "degraded"
			payload["dbError"] = instanceStoreErr.Error()
		} else {
			payload["db"] = "ok"
		}
		writeJSON(w, http.StatusOK, payload)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		// Proxy to healthz or just return same
		payload := map[string]any{
			"ok":      true,
			"status":  "ok",
			"service": cfg.AppName,
		}
		writeJSON(w, http.StatusOK, payload)
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, infoResponse{
			Name:           cfg.AppName,
			PublicURL:      cfg.PublicURL,
			DBPath:         cfg.DBPath,
			SessionsDBPath: cfg.SessionsDBPath,
			StartedAt:      startedAt,
		})
	})

	legacyAssets := http.FileServer(http.Dir(filepath.Join(cfg.LegacyDir, "assets")))
	legacyJS := http.FileServer(http.Dir(filepath.Join(cfg.LegacyDir, "js")))
	webFiles := http.FileServer(http.Dir(cfg.SiteDir))

	mux.Handle("/assets/", http.StripPrefix("/assets/", legacyAssets))
	mux.Handle("/js/", http.StripPrefix("/js/", legacyJS))

	// Frontend Route Mappings
	mux.HandleFunc("/manager", serveFile(filepath.Join(cfg.SiteDir, "manager.html")))
	mux.HandleFunc("/manager.html", serveFile(filepath.Join(cfg.SiteDir, "manager.html")))
	mux.HandleFunc("/docs", serveFile(filepath.Join(cfg.SiteDir, "iau2-docs.html")))
	mux.HandleFunc("/docs/", serveFile(filepath.Join(cfg.SiteDir, "iau2-docs.html")))
	mux.HandleFunc("/docs.html", serveFile(filepath.Join(cfg.SiteDir, "iau2-docs.html")))

	// Instâncias / Containers
	mux.HandleFunc("/instancias", serveFile(filepath.Join(cfg.SiteDir, "instancias.html")))
	mux.HandleFunc("/instancias/", serveFile(filepath.Join(cfg.SiteDir, "instancias.html")))
	mux.HandleFunc("/instancias.html", serveFile(filepath.Join(cfg.SiteDir, "instancias.html")))
	mux.HandleFunc("/containers", serveFile(filepath.Join(cfg.SiteDir, "instancias.html")))
	mux.HandleFunc("/containers/", serveFile(filepath.Join(cfg.SiteDir, "instancias.html")))

	// Connections / Images (Mapping image to manager or gallery if exists)
	mux.HandleFunc("/connections", serveFile(filepath.Join(cfg.SiteDir, "connections.html")))
	mux.HandleFunc("/connections/", serveFile(filepath.Join(cfg.SiteDir, "connections.html")))
	mux.HandleFunc("/connections.html", serveFile(filepath.Join(cfg.SiteDir, "connections.html")))
	mux.HandleFunc("/image", serveFile(filepath.Join(cfg.SiteDir, "connections.html")))
	mux.HandleFunc("/image/", serveFile(filepath.Join(cfg.SiteDir, "connections.html")))

	mux.HandleFunc("/dashboard", serveFile(filepath.Join(cfg.SiteDir, "index.html")))
	mux.HandleFunc("/dashboard.html", serveFile(filepath.Join(cfg.SiteDir, "index.html")))
	mux.HandleFunc("/disparador", serveFile(filepath.Join(cfg.SiteDir, "disparador.html")))
	mux.HandleFunc("/disparador.html", serveFile(filepath.Join(cfg.SiteDir, "disparador.html")))
	mux.HandleFunc("/groups", serveFile(filepath.Join(cfg.SiteDir, "groups.html")))
	mux.HandleFunc("/groups.html", serveFile(filepath.Join(cfg.SiteDir, "groups.html")))
	mux.HandleFunc("/channels", serveFile(filepath.Join(cfg.SiteDir, "channels.html")))
	mux.HandleFunc("/channels.html", serveFile(filepath.Join(cfg.SiteDir, "channels.html")))
	mux.HandleFunc("/kanban", serveFile(filepath.Join(cfg.SiteDir, "kanban.html")))
	mux.HandleFunc("/kanban.html", serveFile(filepath.Join(cfg.SiteDir, "kanban.html")))
	mux.HandleFunc("/crm", serveFile(filepath.Join(cfg.SiteDir, "crm.html")))
	mux.HandleFunc("/crm.html", serveFile(filepath.Join(cfg.SiteDir, "crm.html")))
	mux.HandleFunc("/webhooks", serveFile(filepath.Join(cfg.SiteDir, "webhooks.html")))
	mux.HandleFunc("/webhooks.html", serveFile(filepath.Join(cfg.SiteDir, "webhooks.html")))
	mux.HandleFunc("/settings", serveFile(filepath.Join(cfg.SiteDir, "settings.html")))
	mux.HandleFunc("/settings.html", serveFile(filepath.Join(cfg.SiteDir, "settings.html")))
	mux.HandleFunc("/sistema", serveFile(filepath.Join(cfg.SiteDir, "settings.html")))
	mux.HandleFunc("/login", serveFile(filepath.Join(cfg.SiteDir, "login.html")))
	mux.HandleFunc("/login.html", serveFile(filepath.Join(cfg.SiteDir, "login.html")))
	mux.HandleFunc("/pairing", serveFile(filepath.Join(cfg.SiteDir, "pairing.html")))
	mux.HandleFunc("/pairing.html", serveFile(filepath.Join(cfg.SiteDir, "pairing.html")))
	mux.HandleFunc("/home", serveFile(filepath.Join(cfg.SiteDir, "home.html")))
	mux.HandleFunc("/architecture", serveFile(filepath.Join(cfg.SiteDir, "architecture.html")))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(cfg.SiteDir, "home.html"))
			return
		}

		path := filepath.Join(cfg.SiteDir, strings.TrimPrefix(filepath.Clean(r.URL.Path), "/"))
		if fileExists(path) {
			webFiles.ServeHTTP(w, r)
			return
		}

		// Tenta acrescentar ".html" no SiteDir (permite rotas limpas no frontend apontando para web/)
		if !strings.HasSuffix(path, "/") {
			htmlPath := path + ".html"
			if fileExists(htmlPath) {
				http.ServeFile(w, r, htmlPath)
				return
			}
		}

		// Se não encontrou no SiteDir (web/), tenta no LegacyDir (public/)
		legacyPath := filepath.Join(cfg.LegacyDir, strings.TrimPrefix(filepath.Clean(r.URL.Path), "/"))
		if fileExists(legacyPath) {
			http.ServeFile(w, r, legacyPath)
			return
		}

		// Se não encontrou o arquivo direto, tenta acrescentar ".html" no LegacyDir (permite rotas limpas no frontend)
		if !strings.HasSuffix(legacyPath, "/") {
			legacyHTMLPath := legacyPath + ".html"
			if fileExists(legacyHTMLPath) {
				http.ServeFile(w, r, legacyHTMLPath)
				return
			}
		}

		http.NotFound(w, r)
	})

	return &Server{
		httpServer: &http.Server{
			Addr:              ":" + cfg.Port,
			Handler:           loggerMux,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
}

func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}

func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("serving file: %s for request: %s", path, r.URL.Path)
		http.ServeFile(w, r, path)
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return !info.IsDir()
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
