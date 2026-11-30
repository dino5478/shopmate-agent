package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"shopmate-gateway/internal/models"
)

type Handler struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) List(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var list []models.Order
	if err := h.db.Where("user_id = ?", userID).Order("id desc").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *Handler) Get(c *gin.Context) {
	userID := c.GetInt64("user_id")
	id := c.Param("id")

	var o models.Order
	err := h.db.Where("id = ?", id).First(&o).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "订单不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}
	// 归属校验：不是本人的订单一律 403
	if o.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": "forbidden", "message": "无权查看该订单"})
		return
	}
	c.JSON(http.StatusOK, o)
}
