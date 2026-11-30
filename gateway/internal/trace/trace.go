package trace

import (
	"net/http"
	"time"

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

// Get 同时处理 /trace/recent 和 /trace/{request_id}。
// 用同一个参数路由，避免 Gin 的静态/通配路由冲突。
func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	if id == "recent" {
		h.recent(c)
		return
	}

	var rows []models.AuditLog
	if err := h.db.Where("request_id = ?", id).Order("id").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "没有这条链路记录"})
		return
	}

	spans := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		spans = append(spans, gin.H{
			"node":       r.Node,
			"tool":       r.Tool,
			"latency_ms": r.LatencyMs,
			"error":      r.Error,
			"time":       r.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{"request_id": id, "spans": spans})
}

type recentItem struct {
	RequestID string    `json:"request_id"`
	Nodes     int       `json:"nodes"`
	LastTime  time.Time `json:"last_time"`
}

func (h *Handler) recent(c *gin.Context) {
	// 和 Python 一样：取最近 300 条 span，按 request_id 归并
	var rows []models.AuditLog
	if err := h.db.Order("id desc").Limit(300).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}

	seen := map[string]*recentItem{}
	order := make([]string, 0)
	for _, r := range rows {
		if item, ok := seen[r.RequestID]; ok {
			item.Nodes++
		} else {
			seen[r.RequestID] = &recentItem{
				RequestID: r.RequestID,
				Nodes:     1,
				LastTime:  r.CreatedAt,
			}
			order = append(order, r.RequestID)
		}
	}

	out := make([]recentItem, 0, len(order))
	for _, id := range order {
		out = append(out, *seen[id])
	}
	if len(out) > 20 {
		out = out[:20]
	}
	c.JSON(http.StatusOK, out)
}
