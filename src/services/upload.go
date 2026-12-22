package services

import (
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ambanistrasi/src/helper"

	"github.com/google/uuid"
)

const maxImageUploadSize = 2 << 20 // 2 MB

var imageExtByType = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// saveImageUpload menyimpan file gambar ke disk dan mengembalikan URL publiknya.
func saveImageUpload(file *multipart.FileHeader, dir, urlPrefix, filePrefix, label string) (string, error) {
	if file == nil {
		return "", helper.BadRequest(fmt.Sprintf("File %s wajib diunggah", label))
	}
	if file.Size <= 0 {
		return "", helper.BadRequest(fmt.Sprintf("File %s kosong", label))
	}
	if file.Size > maxImageUploadSize {
		return "", helper.BadRequest(fmt.Sprintf("Ukuran %s maksimal 2 MB", label))
	}

	src, err := file.Open()
	if err != nil {
		return "", helper.Internal(fmt.Sprintf("Gagal membuka file %s", label)).WithErr(err)
	}
	defer src.Close()

	header := make([]byte, 512)
	n, err := src.Read(header)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", helper.Internal(fmt.Sprintf("Gagal membaca file %s", label)).WithErr(err)
	}

	ext, ok := imageExtByType[http.DetectContentType(header[:n])]
	if !ok {
		return "", helper.BadRequest(fmt.Sprintf("Format %s harus JPG, PNG, atau WEBP", label))
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", helper.Internal(fmt.Sprintf("Gagal membaca file %s", label)).WithErr(err)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", helper.Internal(fmt.Sprintf("Gagal menyiapkan folder %s", label)).WithErr(err)
	}

	name := filePrefix + "-" + uuid.NewString() + ext
	path := filepath.Join(dir, name)

	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", helper.Internal(fmt.Sprintf("Gagal menyimpan %s", label)).WithErr(err)
	}

	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(path)
		return "", helper.Internal(fmt.Sprintf("Gagal menyimpan %s", label)).WithErr(err)
	}

	if err := dst.Close(); err != nil {
		_ = os.Remove(path)
		return "", helper.Internal(fmt.Sprintf("Gagal menyimpan %s", label)).WithErr(err)
	}

	return urlPrefix + "/" + name, nil
}

// deleteImageUpload menghapus file gambar yang berada di bawah urlPrefix.
func deleteImageUpload(fileURL, dir, urlPrefix, label string) {
	prefix := urlPrefix + "/"
	if !strings.HasPrefix(fileURL, prefix) {
		return
	}

	name := filepath.Base(strings.TrimPrefix(fileURL, prefix))
	if name == "" || name == "." || name == ".." || name == string(filepath.Separator) {
		return
	}

	path := filepath.Join(dir, name)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("[WARN] gagal menghapus %s %s: %v", label, path, err)
	}
}
