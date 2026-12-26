package task

import "encoding/json"

const (
	QueueDubbing  = "dubbing"
	QueueTeaching = "teaching"
	QueueEvents   = "events"
	QueueDefault  = "default"
)

// 任务类型常量
const (
	TypeDubbingDraft     = "dubbing:draft"
	TypeDubbingPreview   = "dubbing:preview"
	TypeDubbingExport    = "dubbing:export"
	TypeTeachingScript   = "teaching:script"
	TypeTeachingGenerate = "teaching:generate"
)

// DubbingDraftPayload AI 生成文案的 payload
type DubbingDraftPayload struct {
	UserID uint   `json:"userId"`
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
	Kind   string `json:"kind"`
}

// DubbingAudioPayload 试听/导出配音的 payload
type DubbingAudioPayload struct {
	UserID   uint            `json:"userId"`
	Text     string          `json:"text"`
	VoiceID  uint            `json:"voiceId"`
	Title    string          `json:"title"`
	Settings json.RawMessage `json:"settings"`
}

// TeachingGeneratePayload 教学生成任务 payload
type TeachingGeneratePayload struct {
	UserID     uint   `json:"userId"`
	Title      string `json:"title"`
	Script     string `json:"script"`
	VoiceID    *uint  `json:"voiceId"`
	Ratio      string `json:"ratio"`
	Resolution string `json:"resolution"`
	Bitrate    string `json:"bitrate"`
}

// QueueForType 按任务类型选择 Asynq 队列，避免跨服务 Worker 误消费
func QueueForType(taskType string) string {
	switch taskType {
	case TypeDubbingDraft, TypeDubbingPreview, TypeDubbingExport:
		return QueueDubbing
	case TypeTeachingScript, TypeTeachingGenerate:
		return QueueTeaching
	default:
		return QueueDefault
	}
}
