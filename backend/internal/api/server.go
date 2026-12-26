package api

import (
	"net/http"
	"time"

	"github.com/BitCoinOffical/ai-companion/internal/api/handlers"
	"github.com/gin-gonic/gin"
)

const (
	readTimeout = 15 * time.Second
)

type AppConfig struct {
	Port string
}

type ServerHTTP struct {
	engine *gin.Engine
	server *http.Server
	h      *handlers.Handlers
}

func NewServer(cfg *AppConfig, h *handlers.Handlers) *ServerHTTP {
	engine := gin.New()
	return &ServerHTTP{
		engine: engine,
		server: &http.Server{
			Addr:        cfg.Port,
			Handler:     engine,
			ReadTimeout: readTimeout,
		},
		h: h,
	}
}

func (s *ServerHTTP) Run() {
	api := s.engine.Group("/api/v1")
	ai := api.Group("/ai")
	{
		ai.POST("/companion")
	}
}
