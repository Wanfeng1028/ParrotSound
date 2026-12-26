package voiceaccess

import (
	"fmt"

	"parrot-backend-go/internal/model"

	"gorm.io/gorm"
)

// LoadAccessible 返回用户可使用的音色：本人所有，或公开音色。
func LoadAccessible(db *gorm.DB, voiceID, userID uint) (*model.Voice, error) {
	if db == nil || voiceID == 0 {
		return nil, fmt.Errorf("请选择有效的音色")
	}
	var voice model.Voice
	if err := db.Where("id = ? AND (visibility = ? OR user_id = ?)", voiceID, "public", userID).
		First(&voice).Error; err != nil {
		return nil, fmt.Errorf("请选择有效的音色")
	}
	return &voice, nil
}
