package handler

import (
	"WBTech_L3.5/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
)

type Handler struct {
	services *service.Service
	logger   zlog.Zerolog
	ttl      int
}

func NewHandler(services *service.Service, logger zlog.Zerolog, ttl int) *Handler {
	return &Handler{
		services: services,
		logger:   logger,
		ttl:      ttl,
	}
}

func (h *Handler) InitRoutes() *ginext.Engine {
	r := ginext.New("")

	r.POST("/events", handlerFunc(h.logger, h.handleCreateEvent))
	r.GET("/events/:id", handlerFunc(h.logger, h.handleGetEvent))
	r.GET("/events", handlerFunc(h.logger, h.handleGetAllEvents)) // Добавлен для получения списка на главной
	r.POST("/events/:id/book", handlerFunc(h.logger, h.handleBookPlace))
	r.POST("/events/:id/confirm", handlerFunc(h.logger, h.handleConfirmBooking))

	r.GET("/config", h.handleGetConfig)

	r.Static("/static", "./web")

	r.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})
	r.GET("/admin", func(c *gin.Context) {
		c.File("./web/admin.html")
	})

	return r
}
