package handlers

import (
	"fmt"
	"klippy/database"
	"klippy/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	Rdb *redis.Client
}

func NewHandler(rdb *redis.Client) *Handler {
	return &Handler{Rdb: rdb}
}

func (h *Handler) GetShorten(c *gin.Context) {
	req := models.GetShortenReq{}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrRes{
			Code:    http.StatusBadRequest,
			Message: "Invalid request format"})
		return
	}

	shortCode := generateShortCode(6)

	err := h.Rdb.Set(database.Ctx, shortCode, req.Url, 0).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrRes{
			Code:    http.StatusInternalServerError,
			Message: "Internal server error"})
		return
	}
	fullShortURL := "http://localhost:8085/" + shortCode

	c.JSON(200, models.GetShortenRes{
		Message:     "URL shortened successfully",
		OriginalURL: req.Url,
		ShortCode:   fullShortURL,
	})
}

func (h *Handler) GetRedirectShortURL(c *gin.Context) {
	shortCode := c.Param("short_code")

	originalURL, err := h.Rdb.Get(database.Ctx, shortCode).Result()
	if err == redis.Nil {
		c.JSON(http.StatusNotFound, models.ErrRes{
			Code:    http.StatusNotFound,
			Message: "Short code not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrRes{
			Code:    http.StatusInternalServerError,
			Message: "Internal server error"})
		return
	}
	fmt.Printf("Redirecting to: %s\n", originalURL)
	c.Redirect(http.StatusFound, originalURL)
}
