package util

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SaveUploadedFile 保存 multipart 上传文件到指定路径
func SaveUploadedFile(fh *multipart.FileHeader, dst string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, src)
	return err
}

// SaveUpload 以唯一文件名保存上传文件，返回对外 URL（/uploads/<name>）
func SaveUpload(fh *multipart.FileHeader, uploadDir string) (string, error) {
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	name := fmt.Sprintf("%d-%d%s", time.Now().UnixNano(), time.Now().Unix()%1e6, ext)
	dst := filepath.Join(uploadDir, name)
	if err := SaveUploadedFile(fh, dst); err != nil {
		return "", err
	}
	return "/uploads/" + name, nil
}
