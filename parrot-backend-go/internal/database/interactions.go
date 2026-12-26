package database

import (
	"fmt"

	"gorm.io/gorm"
)

// DeduplicateInteractions 在创建 uk_interaction 之前去掉重复互动记录。
// 表尚不存在时直接返回，避免升级路径或首次启动失败。
func DeduplicateInteractions(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if !db.Migrator().HasTable("interactions") {
		return nil
	}

	var sql string
	switch db.Dialector.Name() {
	case "postgres":
		sql = `
DELETE FROM interactions a
USING interactions b
WHERE a.id > b.id
  AND a.user_id = b.user_id
  AND a.actor_id = b.actor_id
  AND a.voice_id = b.voice_id
  AND a.type = b.type`
	default:
		sql = `
DELETE FROM interactions
WHERE id NOT IN (
  SELECT MIN(id) FROM interactions GROUP BY user_id, actor_id, voice_id, type
)`
	}
	if err := db.Exec(sql).Error; err != nil {
		return fmt.Errorf("deduplicate interactions: %w", err)
	}
	return nil
}
