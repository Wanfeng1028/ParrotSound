package teaching

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"parrot-backend-go/internal/config"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/task"
	"parrot-backend-go/internal/voiceaccess"
	"parrot-backend-go/pkg/response"

	"github.com/cloudwego/hertz/pkg/app"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Handler struct {
	db    *gorm.DB
	queue *task.Queue
	cfg   *config.Config
}

func NewHandler(db *gorm.DB, queue *task.Queue, cfg *config.Config) *Handler {
	return &Handler{db: db, queue: queue, cfg: cfg}
}

// ListProjects GET /api/teaching/projects
func (h *Handler) ListProjects(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "12"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 12
	}

	var projects []model.TeachingProject
	var total int64
	h.db.Model(&model.TeachingProject{}).Where("user_id = ?", userID).Count(&total)
	h.db.Where("user_id = ?", userID).Order("updated_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&projects)

	response.OK(c, map[string]interface{}{
		"items": map[string]interface{}{
			"items":    projects,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
		"models": h.listModels(),
	})
}

// SaveProject POST /api/teaching/projects
func (h *Handler) SaveProject(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	var req struct {
		ID              uint          `json:"id"`
		Title           string        `json:"title"`
		Script          string        `json:"script"`
		Ratio           string        `json:"ratio"`
		Resolution      string        `json:"resolution"`
		Bitrate         string        `json:"bitrate"`
		SubtitleEnabled *bool         `json:"subtitleEnabled"`
		VoiceID         *uint         `json:"voiceId"`
		VoiceName       string        `json:"voiceName"`
		SpeakerID       string        `json:"speakerId"`
		SpeakerName     string        `json:"speakerName"`
		BackgroundID    string        `json:"backgroundId"`
		BackgroundName  string        `json:"backgroundName"`
		Status          string        `json:"status"`
		Mode            string        `json:"mode"`
		Slides          []interface{} `json:"slides"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		response.Fail400(c, "请输入项目标题")
		return
	}

	slidesJSON, _ := json.Marshal(req.Slides)
	if string(slidesJSON) == "null" {
		slidesJSON = []byte("[]")
	}

	subtitleEnabled := true
	if req.SubtitleEnabled != nil {
		subtitleEnabled = *req.SubtitleEnabled
	}

	project := &model.TeachingProject{
		UserID:          userID,
		Title:           title,
		Script:          req.Script,
		Ratio:           defaultIfEmpty(req.Ratio, "16:9"),
		Resolution:      defaultIfEmpty(req.Resolution, "1080P"),
		Bitrate:         defaultIfEmpty(req.Bitrate, "default"),
		SubtitleEnabled: subtitleEnabled,
		VoiceID:         req.VoiceID,
		VoiceName:       req.VoiceName,
		SpeakerID:       req.SpeakerID,
		SpeakerName:     req.SpeakerName,
		BackgroundID:    req.BackgroundID,
		BackgroundName:  req.BackgroundName,
		Status:          defaultIfEmpty(req.Status, "draft"),
		Mode:            defaultIfEmpty(req.Mode, "course"),
		Slides:          datatypes.JSON(slidesJSON),
	}

	if req.ID > 0 {
		var existing model.TeachingProject
		if err := h.db.Where("id = ? AND user_id = ?", req.ID, userID).First(&existing).Error; err != nil {
			response.Fail404(c, "教学项目不存在")
			return
		}
		project.ID = req.ID
		project.CreatedAt = existing.CreatedAt
		if err := h.db.Save(project).Error; err != nil {
			response.Fail400(c, "保存失败")
			return
		}
	} else {
		if err := h.db.Create(project).Error; err != nil {
			response.Fail400(c, "保存失败")
			return
		}
	}

	response.OK(c, project, "教学项目已保存")
}

// AIScript POST /api/teaching/ai-script（入队任务）
func (h *Handler) AIScript(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	var req struct {
		Prompt string `json:"prompt"`
		Model  string `json:"model"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		response.Fail400(c, "请输入讲解需求")
		return
	}

	payload := task.DubbingDraftPayload{
		UserID: userID,
		Prompt: prompt,
		Model:  req.Model,
		Kind:   "teaching",
	}

	taskID, err := h.queue.Submit(ctx, task.TypeTeachingScript, userID, payload)
	if err != nil {
		response.Fail400(c, err.Error())
		return
	}
	response.TaskCreated(c, taskID)
}

// Generate POST /api/teaching/generate（入队任务）
func (h *Handler) Generate(ctx context.Context, c *app.RequestContext) {
	userID := c.MustGet("userID").(uint)
	var req struct {
		Title      string `json:"title"`
		Script     string `json:"script"`
		VoiceID    *uint  `json:"voiceId"`
		Ratio      string `json:"ratio"`
		Resolution string `json:"resolution"`
		Bitrate    string `json:"bitrate"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		response.Fail400(c, "请求参数错误")
		return
	}

	title := strings.TrimSpace(req.Title)
	script := strings.TrimSpace(req.Script)
	if title == "" || script == "" {
		response.Fail400(c, "请先保存项目并填写讲稿")
		return
	}

	if req.VoiceID != nil && *req.VoiceID > 0 {
		if _, err := voiceaccess.LoadAccessible(h.db, *req.VoiceID, userID); err != nil {
			response.Fail404(c, "请选择有效的音色")
			return
		}
	}

	payload := task.TeachingGeneratePayload{
		UserID:     userID,
		Title:      title,
		Script:     script,
		VoiceID:    req.VoiceID,
		Ratio:      req.Ratio,
		Resolution: req.Resolution,
		Bitrate:    req.Bitrate,
	}

	taskID, err := h.queue.Submit(ctx, task.TypeTeachingGenerate, userID, payload)
	if err != nil {
		response.Fail400(c, err.Error())
		return
	}
	response.TaskCreated(c, taskID)
}

func (h *Handler) listModels() []map[string]interface{} {
	models := make([]map[string]interface{}, len(h.cfg.AIModels))
	for i, id := range h.cfg.AIModels {
		models[i] = map[string]interface{}{
			"id":        id,
			"provider":  h.cfg.AIProvider,
			"label":     id,
			"isDefault": id == h.cfg.AIDefaultModel,
		}
	}
	return models
}

func defaultIfEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
