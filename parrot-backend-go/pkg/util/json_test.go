package util

import (
	"testing"

	"gorm.io/datatypes"
)

func TestDecodeJSON(t *testing.T) {
	if DecodeJSON(nil) != nil {
		t.Fatal("nil")
	}
	v := DecodeJSON(datatypes.JSON([]byte(`{"content":"hi"}`)))
	m, ok := v.(map[string]interface{})
	if !ok || m["content"] != "hi" {
		t.Fatalf("%#v", v)
	}
}
