package handlers

import (
	"net/http"

	"github.com/Divyamsirswal/url-shortener/internal/models"
	"github.com/Divyamsirswal/url-shortener/internal/store"
	"github.com/Divyamsirswal/url-shortener/pkg/utils"
	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	Store *store.URLStore
}

func (h *URLHandler) CreateShortURL(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		OriginalURL string `json:"original_url" binding:"required,url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid URL"})
		return
	}

	shortCode := utils.GenerateShortCode(6)

	url := &models.URL{
		UserID:      userID.(int),
		OriginalURL: req.OriginalURL,
		ShortCode:   shortCode,
	}

	if err := h.Store.CreateURL(c.Request.Context(), url); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short URL"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Short URL created successfully",
		"short_url":  "http://localhost:8080/" + url.ShortCode,
		"short_code": url.ShortCode,
		"clicks":     url.Clicks,
	})
}

func (h *URLHandler) RedirectURL(c *gin.Context) {
	shortCode := c.Param("short_code")
	originalURL, err := h.Store.GetAndIncrementClicks(c.Request.Context(), shortCode)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.Redirect(http.StatusFound, originalURL)

}
