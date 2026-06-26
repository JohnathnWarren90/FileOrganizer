package utils

import (
	"FileOrganizer/models"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GetCategory(ext string) string {

	category, exists := models.Ext_Category[ext]

	if !exists {
		return "other"
	}

	return category
}

func UniquePath(dir, name string) string {
	ext := filepath.Ext(name)
	filename := strings.TrimPrefix(name, ext)

	newPath := filepath.Join(dir, filename)

	i := 1

	for {
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			break
		}

		newFile := fmt.Sprintf("%s(%d)%s", name, i, ext)
		newPath = filepath.Join(dir, newFile)
		i++
	}
	return newPath
}
