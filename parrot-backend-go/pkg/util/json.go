package util

import (
	"encoding/json"

	"gorm.io/datatypes"
)

// DecodeJSON 将 JSONB/[]byte 解码为可直接序列化给前端的对象。
// 空值返回 nil，避免前端拿到 base64。
func DecodeJSON(raw datatypes.JSON) interface{} {
	if len(raw) == 0 {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal(raw, &v); err != nil {
		return string(raw)
	}
	return v
}

// DecodeJSONMap 解码为 map，失败返回空 map
func DecodeJSONMap(raw datatypes.JSON) map[string]interface{} {
	out := map[string]interface{}{}
	if len(raw) == 0 {
		return out
	}
	_ = json.Unmarshal(raw, &out)
	return out
}
