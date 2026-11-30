package feedback

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"shopmate-gateway/internal/models"
)

type Handler struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

type createReq struct {
	MessageID int64   `json:"message_id" binding:"required"`
	Type      string  `json:"type" binding:"required,oneof=up down"`
	Comment   *string `json:"comment"`
}

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "bad_request", "message": err.Error()})
		return
	}

	var msg models.Message
	if err := h.db.First(&msg, req.MessageID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": "not_found", "message": "消息不存在"})
		return
	}

	// 归属校验：只能反馈自己会话里的消息
	var session models.ChatSession
	if err := h.db.First(&session, msg.SessionID).Error; err != nil || session.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"code": "forbidden", "message": "无权反馈该消息"})
		return
	}

	fb := models.Feedback{MessageID: req.MessageID, Type: req.Type, Comment: req.Comment}
	if err := h.db.Create(&fb).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "db_error", "message": err.Error()})
		return
	}

	// 点踩 = 数据飞轮入口：把问题写进问题池（同问题累加频次）
	if req.Type == "down" {
		h.recordQuestion(userID, session.ID, h.precedingUserQuery(msg))
	}

	c.JSON(http.StatusCreated, gin.H{"id": fb.ID, "type": fb.Type})
}

func (h *Handler) precedingUserQuery(msg models.Message) string {
	var row models.Message
	err := h.db.Where("session_id = ? AND role = ? AND id < ?", msg.SessionID, "user", msg.ID).
		Order("id desc").First(&row).Error
	if err != nil {
		return "(未知问题)"
	}
	return row.Content
}

func (h *Handler) recordQuestion(userID, sessionID int64, query string) {
	var existing models.QuestionPool
	err := h.db.Where("query = ? AND status = ?", query, "pending").First(&existing).Error
	if err == nil {
		existing.Freq++
		_ = h.db.Save(&existing).Error
		return
	}

	uid := userID
	sid := sessionID
	qp := models.QuestionPool{
		UserID:            &uid,
		SessionID:         &sid,
		Query:             query,
		Entry:             "thumbs_down",
		RetrievalSnapshot: datatypes.JSON([]byte(`{"reason":"thumbs_down","chunks":[]}`)),
		Freq:              1,
		Status:            "pending",
	}
	_ = h.db.Create(&qp).Error
}
