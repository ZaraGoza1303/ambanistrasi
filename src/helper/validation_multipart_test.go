package helper_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"

	"github.com/gin-gonic/gin"
)

func TestBindFormWithAvatar(t *testing.T) {
	gin.SetMode(gin.TestMode)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("name", "Budi"); err != nil {
		t.Fatalf("gagal menulis field name: %v", err)
	}
	if err := writer.WriteField("email", "budi@example.com"); err != nil {
		t.Fatalf("gagal menulis field email: %v", err)
	}
	if err := writer.WriteField("phone", "08123456789"); err != nil {
		t.Fatalf("gagal menulis field phone: %v", err)
	}
	part, err := writer.CreateFormFile("avatar", "avatar.png")
	if err != nil {
		t.Fatalf("gagal membuat file avatar: %v", err)
	}
	if _, err := part.Write([]byte("fake-image")); err != nil {
		t.Fatalf("gagal menulis file avatar: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("gagal menutup multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPatch, "/api/profile", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = req

	var dst dto.UpdateProfileRequest
	if err := helper.BindForm(c, &dst); err != nil {
		t.Fatalf("BindForm gagal: %v", err)
	}

	if dst.Name == nil || *dst.Name != "Budi" {
		t.Fatalf("name tidak ter-bind: %+v", dst.Name)
	}
	if dst.Email == nil || *dst.Email != "budi@example.com" {
		t.Fatalf("email tidak ter-bind: %+v", dst.Email)
	}
	if dst.Phone == nil || *dst.Phone != "08123456789" {
		t.Fatalf("phone tidak ter-bind: %+v", dst.Phone)
	}
	if dst.Avatar == nil || dst.Avatar.Filename != "avatar.png" {
		t.Fatalf("avatar tidak ter-bind: %+v", dst.Avatar)
	}
}
