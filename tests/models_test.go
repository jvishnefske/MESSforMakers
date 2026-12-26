package tests

import (
	"strings"
	"testing"

	"github.com/makeict/MESSforMakers/models"
)

func TestHashPassword(t *testing.T) {
	h, err := models.HashPassword("correct horse")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if strings.Contains(h, "correct horse") || !strings.HasPrefix(h, "$2") {
		t.Fatalf("not a bcrypt hash: %q", h)
	}
	if !models.CheckPassword(h, "correct horse") {
		t.Error("hash does not verify its own password")
	}
	if models.CheckPassword(h, "correct horsf") {
		t.Error("hash verifies a different password")
	}
}

func TestHashPasswordRejectsTruncation(t *testing.T) {
	if _, err := models.HashPassword(strings.Repeat("a", models.MaxPasswordBytes)); err != nil {
		t.Errorf("72 bytes must be accepted: %v", err)
	}
	if _, err := models.HashPassword(strings.Repeat("a", models.MaxPasswordBytes+1)); err != models.ErrPasswordTooLong {
		t.Errorf("73 bytes: err = %v, want ErrPasswordTooLong", err)
	}
}

func TestGetAllRejectsBadPage(t *testing.T) {
	um := &models.UserModel{}
	for _, p := range [][2]int{{20, 0}, {20, -1}, {0, 1}} {
		if _, err := um.GetAll(p[0], p[1], "", "asc"); err == nil {
			t.Errorf("GetAll(count=%d, page=%d) accepted", p[0], p[1])
		}
	}
}
