package config

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

// SaveUploadedFile - yuklangan faylni saqlash
func SaveUploadedFile(file *multipart.FileHeader, uploadDir string) (string, error) {
	// Papka mavjud bo'lmasa, yaratamiz
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
			return "", fmt.Errorf("papka yaratilmadi: %w", err)
		}
	}

	// Faylni ochamiz
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("faylni ochib bo'lmadi: %w", err)
	}
	defer src.Close()

	// Saqlash yo'lini aniqlaymiz
	filePath := filepath.Join(uploadDir, file.Filename)

	// Yangi fayl yaratamiz
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("faylni yaratib bo'lmadi: %w", err)
	}
	defer dst.Close()

	// Kontentni ko'chiramiz
	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("faylni yozib bo'lmadi: %w", err)
	}

	return filePath, nil
}

// DeleteFile - berilgan yo'ldagi faylni o'chirish
func DeleteFile(filePath string) error {
	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("faylni o'chirib bo'lmadi: %w", err)
	}
	return nil
}

// FileExists - fayl mavjudligini tekshirish
func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}
