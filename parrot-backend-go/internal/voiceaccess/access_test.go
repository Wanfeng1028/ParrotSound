package voiceaccess

import (
	"testing"

	"parrot-backend-go/internal/model"
	"parrot-backend-go/internal/testutil"
)

func TestLoadAccessible(t *testing.T) {
	db := testutil.OpenDB(t)
	owned := model.Voice{UserID: 1, Name: "mine", Visibility: "private"}
	pub := model.Voice{UserID: 2, Name: "pub", Visibility: "public"}
	foreign := model.Voice{UserID: 2, Name: "secret", Visibility: "private"}
	db.Create(&owned)
	db.Create(&pub)
	db.Create(&foreign)

	if _, err := LoadAccessible(db, owned.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAccessible(db, pub.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAccessible(db, foreign.ID, 1); err == nil {
		t.Fatal("foreign private voice should be rejected")
	}
}
