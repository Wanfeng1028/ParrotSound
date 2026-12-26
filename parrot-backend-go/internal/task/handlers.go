package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"parrot-backend-go/internal/ai"
	"parrot-backend-go/internal/event"
	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/voiceaccess"

	"github.com/hibiken/asynq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Handlers Asynq 任务处理器集合
type Handlers struct {
	queue *Queue
	ai    *ai.Client
	db    *gorm.DB
}

func NewHandlers(queue *Queue, aiClient *ai.Client, db *gorm.DB) *Handlers {
	return &Handlers{queue: queue, ai: aiClient, db: db}
}

// Register 注册所有任务处理器到 mux
func (h *Handlers) Register(mux *asynq.ServeMux) {
	mux.HandleFunc(TypeDubbingDraft, h.HandleDubbingDraft)
	mux.HandleFunc(TypeDubbingPreview, h.HandleDubbingPreview)
	mux.HandleFunc(TypeDubbingExport, h.HandleDubbingExport)
	mux.HandleFunc(TypeTeachingScript, h.HandleTeachingScript)
	mux.HandleFunc(TypeTeachingGenerate, h.HandleTeachingGenerate)
}

// HandleDubbingDraft AI 生成配音文案
func (h *Handlers) HandleDubbingDraft(ctx context.Context, t *asynq.Task) error {
	return h.handleDraft(ctx, t, "dubbing")
}

// HandleTeachingScript AI 生成教学讲解稿
func (h *Handlers) HandleTeachingScript(ctx context.Context, t *asynq.Task) error {
	return h.handleDraft(ctx, t, "teaching")
}

func (h *Handlers) handleDraft(ctx context.Context, t *asynq.Task, defaultKind string) error {
	taskID := t.ResultWriter().TaskID()

	if !h.queue.claimTask(taskID) {
		return nil
	}

	var payload DubbingDraftPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.queue.MarkFailed(taskID, "payload 解析失败")
		return nil
	}

	h.queue.updateProgress(taskID, 30)

	aiCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	kind := payload.Kind
	if kind == "" {
		kind = defaultKind
	}
	prompt := payload.Prompt
	if kind == "teaching" {
		prompt = fmt.Sprintf("请为一节课程生成一段条理清晰、适合课堂讲解的中文讲稿：%s", payload.Prompt)
	} else {
		prompt = fmt.Sprintf("根据以下需求生成一段适合语音配音的中文文稿，要求自然、可朗读：%s", payload.Prompt)
	}

	content, err := h.ai.BuildDraft(aiCtx, prompt, kind, payload.Model)
	if err != nil {
		if ai.IsRetryable(err) {
			h.queue.logTaskError(taskID, err)
			return err
		}
		h.queue.MarkFailed(taskID, err.Error())
		return nil
	}

	h.queue.markCompleted(taskID, map[string]string{"content": content})
	return nil
}

// HandleDubbingPreview 试听配音：创建 job 记录
func (h *Handlers) HandleDubbingPreview(ctx context.Context, t *asynq.Task) error {
	taskID := t.ResultWriter().TaskID()

	if !h.queue.claimTask(taskID) {
		return nil
	}

	var payload DubbingAudioPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.queue.MarkFailed(taskID, "payload 解析失败")
		return nil
	}

	h.queue.updateProgress(taskID, 50)

	var voice model.Voice
	if err := h.db.First(&voice, payload.VoiceID).Error; err != nil {
		h.queue.MarkFailed(taskID, "音色不存在")
		return nil
	}

	title := payload.Title
	if title == "" {
		if len([]rune(payload.Text)) > 12 {
			title = string([]rune(payload.Text)[:12]) + "..."
		} else {
			title = payload.Text
		}
	}

	audioURL := voice.SampleAudioURL
	if audioURL == "" {
		audioURL = "/api/media/demo-audio"
	}

	job := &model.Job{
		UserID:    payload.UserID,
		Type:      "audio",
		Title:     title,
		Text:      payload.Text,
		VoiceID:   &payload.VoiceID,
		VoiceName: voice.Name,
		Status:    "completed",
		AudioURL:  audioURL,
		Settings:  datatypes.JSON(payload.Settings),
	}
	if err := h.db.Create(job).Error; err != nil {
		h.queue.logTaskError(taskID, err)
		return err
	}

	h.queue.markCompleted(taskID, job)
	return nil
}

// HandleDubbingExport 导出配音：创建 job + 发通知
func (h *Handlers) HandleDubbingExport(ctx context.Context, t *asynq.Task) error {
	taskID := t.ResultWriter().TaskID()

	if !h.queue.claimTask(taskID) {
		return nil
	}

	var payload DubbingAudioPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.queue.MarkFailed(taskID, "payload 解析失败")
		return nil
	}

	h.queue.updateProgress(taskID, 50)

	var voice model.Voice
	if err := h.db.First(&voice, payload.VoiceID).Error; err != nil {
		h.queue.MarkFailed(taskID, "音色不存在")
		return nil
	}

	title := payload.Title
	if title == "" {
		title = "导出音频"
	}
	audioURL := voice.SampleAudioURL
	if audioURL == "" {
		audioURL = "/api/media/demo-audio"
	}

	job := &model.Job{
		UserID:    payload.UserID,
		Type:      "audio",
		Title:     title,
		Text:      payload.Text,
		VoiceID:   &payload.VoiceID,
		VoiceName: voice.Name,
		Status:    "completed",
		AudioURL:  audioURL,
		Settings:  datatypes.JSON(payload.Settings),
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(job).Error; err != nil {
			return err
		}
		return event.AppendToOutbox(tx, event.EventDubbingExportDone,
			event.DubbingExportDoneEvent{
				UserID: payload.UserID,
				JobID:  job.ID,
				Title:  job.Title,
			})
	})
	if err != nil {
		h.queue.logTaskError(taskID, err)
		return err
	}

	h.queue.markCompleted(taskID, job)
	return nil
}

// HandleTeachingGenerate 教学生成：创建 teaching job + 通知
func (h *Handlers) HandleTeachingGenerate(ctx context.Context, t *asynq.Task) error {
	taskID := t.ResultWriter().TaskID()
	if !h.queue.claimTask(taskID) {
		return nil
	}

	var payload TeachingGeneratePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.queue.MarkFailed(taskID, "payload 解析失败")
		return nil
	}

	h.queue.updateProgress(taskID, 40)

	audioURL := "/api/media/demo-audio"
	voiceName := ""
	if payload.VoiceID != nil && *payload.VoiceID > 0 {
		voice, err := voiceaccess.LoadAccessible(h.db, *payload.VoiceID, payload.UserID)
		if err != nil {
			h.queue.MarkFailed(taskID, "请选择有效的音色")
			return nil
		}
		voiceName = voice.Name
		if voice.SampleAudioURL != "" {
			audioURL = voice.SampleAudioURL
		}
	}

	settings, _ := json.Marshal(map[string]string{
		"ratio":      defaultIfEmpty(payload.Ratio, "16:9"),
		"resolution": defaultIfEmpty(payload.Resolution, "1080P"),
		"bitrate":    defaultIfEmpty(payload.Bitrate, "default"),
	})

	job := &model.Job{
		UserID:    payload.UserID,
		Type:      "teaching",
		Title:     payload.Title,
		Text:      payload.Script,
		VoiceID:   payload.VoiceID,
		VoiceName: voiceName,
		Status:    "completed",
		AudioURL:  audioURL,
		Settings:  datatypes.JSON(settings),
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(job).Error; err != nil {
			return err
		}
		_ = tx.Model(&model.TeachingProject{}).
			Where("user_id = ? AND title = ?", payload.UserID, payload.Title).
			Updates(map[string]interface{}{"status": "completed"}).Error
		return event.AppendToOutbox(tx, event.EventTeachingGenerateDone, event.TeachingGenerateDoneEvent{
			UserID: payload.UserID,
			JobID:  job.ID,
			Title:  job.Title,
		})
	})
	if err != nil {
		h.queue.logTaskError(taskID, err)
		return err
	}

	h.queue.markCompleted(taskID, job)
	return nil
}

func defaultIfEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
