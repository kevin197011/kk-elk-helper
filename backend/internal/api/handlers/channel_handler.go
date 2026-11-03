// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kk/elk-helper/backend/internal/models"
	"github.com/kk/elk-helper/backend/internal/service/channel"
	"github.com/kk/elk-helper/backend/internal/worker/notifier"
)

// ChannelHandler handles notification channel APIs.
type ChannelHandler struct {
	service *channel.Service
}

// NewChannelHandler creates a ChannelHandler.
func NewChannelHandler() *ChannelHandler {
	return &ChannelHandler{service: channel.NewService()}
}

// GetChannels lists all channels.
func (h *ChannelHandler) GetChannels(c *gin.Context) {
	channels, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": channels})
}

// GetChannel returns one channel by ID.
func (h *ChannelHandler) GetChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel ID"})
		return
	}
	ch, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": ch})
}

// CreateChannel creates a channel.
func (h *ChannelHandler) CreateChannel(c *gin.Context) {
	var ch models.Channel
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(&ch); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "invalid webhook_url" || err.Error() == "webhook_url is required" || err.Error() == "name is required" ||
			len(err.Error()) >= 20 && err.Error()[:20] == "invalid channel type" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": ch})
}

// UpdateChannel updates a channel.
func (h *ChannelHandler) UpdateChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel ID"})
		return
	}
	var ch models.Channel
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Update(uint(id), &ch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated})
}

// DeleteChannel deletes a channel.
func (h *ChannelHandler) DeleteChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel ID"})
		return
	}
	if err := h.service.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// TestChannel sends a type-specific test message.
func (h *ChannelHandler) TestChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel ID"})
		return
	}
	ch, err := h.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	sender, err := notifier.NewSender(ch.Type, ch.WebhookURL)
	if err != nil {
		_ = h.service.UpdateTestResult(uint(id), "failed", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	now := time.Now()
	from := now.Add(-5 * time.Minute)
	sample := []map[string]interface{}{
		{"@timestamp": now.Format(time.RFC3339), "message": "ELK Helper channel test", "response_code": 200},
	}
	if err := sender.SendAlert("channel-test", "test-index", sample, 1, from, now, 1); err != nil {
		_ = h.service.UpdateTestResult(uint(id), "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	_ = h.service.UpdateTestResult(uint(id), "success", "")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Webhook 测试成功"})
}

// SetDefaultChannel marks a channel as default.
func (h *ChannelHandler) SetDefaultChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid channel ID"})
		return
	}
	if err := h.service.SetDefault(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
