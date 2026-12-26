package dto

import (
	"encoding/json"

	"parrot-backend-go/internal/model"
	"parrot-backend-go/kitex_gen/dubbing"
	"parrot-backend-go/kitex_gen/user"
	"parrot-backend-go/kitex_gen/voice"
	"parrot-backend-go/pkg/util"
)

// SafeUser 将 Thrift User 转为前端契约（securityAnswers 为对象而非 base64）
func SafeUser(u *user.User) map[string]interface{} {
	if u == nil {
		return nil
	}
	answers := map[string]interface{}{"q1": "", "q2": "", "q3": ""}
	if len(u.SecurityAnswers) > 0 {
		var parsed map[string]interface{}
		if err := json.Unmarshal(u.SecurityAnswers, &parsed); err == nil && parsed != nil {
			answers = parsed
		}
	}
	return map[string]interface{}{
		"id":              u.Id,
		"email":           u.Email,
		"username":        u.Username,
		"phone":           u.Phone,
		"age":             u.Age,
		"gender":          u.Gender,
		"avatarUrl":       u.AvatarUrl,
		"securityAnswers": answers,
		"role":            u.Role,
		"status":          u.Status,
		"createdAt":       u.CreatedAt,
	}
}

// VoiceModel 将 Thrift Voice 转为前端 VoiceModel（含 stats）
func VoiceModel(v *voice.Voice) map[string]interface{} {
	if v == nil {
		return nil
	}
	return map[string]interface{}{
		"id":             v.Id,
		"userId":         v.UserId,
		"name":           v.Name,
		"description":    v.Description,
		"tag":            v.Tag,
		"language":       v.Language,
		"visibility":     v.Visibility,
		"coverUrl":       v.CoverUrl,
		"sampleAudioUrl": v.SampleAudioUrl,
		"createdAt":      v.CreatedAt,
		"stats": map[string]interface{}{
			"play":     v.PlayCount,
			"like":     v.LikeCount,
			"favorite": v.FavoriteCount,
			"use":      v.UseCount,
		},
	}
}

// VoiceModels 批量转换
func VoiceModels(list []*voice.Voice) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(list))
	for _, v := range list {
		if v == nil {
			continue
		}
		out = append(out, VoiceModel(v))
	}
	return out
}

// DubbingJob 将 Thrift Job 转为前端 DubbingJob
func DubbingJob(j *dubbing.Job, userID uint) map[string]interface{} {
	if j == nil {
		return nil
	}
	item := map[string]interface{}{
		"id":        j.Id,
		"userId":    userID,
		"type":      "audio",
		"title":     j.Title,
		"text":      j.Text,
		"status":    j.Status,
		"createdAt": j.CreatedAt,
		"updatedAt": j.UpdatedAt,
		"settings":  map[string]interface{}{},
		"voiceId":   nil,
		"voiceName": "",
		"audioUrl":  "",
	}
	if j.VoiceId != nil {
		item["voiceId"] = *j.VoiceId
	}
	if j.VoiceName != nil {
		item["voiceName"] = *j.VoiceName
	}
	if j.AudioUrl != nil {
		item["audioUrl"] = *j.AudioUrl
	}
	return item
}

// JobFromModel 将本地 Job 模型转为前端结构
func JobFromModel(j *model.Job) map[string]interface{} {
	if j == nil {
		return nil
	}
	return map[string]interface{}{
		"id":        j.ID,
		"userId":    j.UserID,
		"type":      j.Type,
		"title":     j.Title,
		"text":      j.Text,
		"voiceId":   j.VoiceID,
		"voiceName": j.VoiceName,
		"status":    j.Status,
		"audioUrl":  j.AudioURL,
		"settings":  util.DecodeJSONMap(j.Settings),
		"createdAt": j.CreatedAt,
		"updatedAt": j.UpdatedAt,
	}
}

// Notification 通知 JSON（字段名与 Node 版对齐）
func Notification(n model.Notification) map[string]interface{} {
	return map[string]interface{}{
		"id":        n.ID,
		"userId":    n.UserID,
		"type":      n.Type,
		"title":     n.Title,
		"desc":      n.Desc,
		"read":      n.IsRead,
		"createdAt": n.CreatedAt,
	}
}
