package src

import (
	"FileOrganizer/utils"
	"fmt"
	"os"
	"path/filepath"
)

func Scanning(root string) error {

	info, err := os.Stat(root)
	if err != nil {
		// I will fix this issue before uploading to github
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("Not A Dictionary")
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}

	for _, files := range entries {
		if files.IsDir() {
			continue
		}

		path := filepath.Join(root, files.Name())

		CleanUp(root, path)
	}

	return nil
}

func CleanUp(root, path string) error {

	ext := filepath.Ext(path)

	cat := utils.GetCategory(ext)

	targetDir := filepath.Join(root, cat)

	err := os.MkdirAll(targetDir, os.ModePerm)
	if err != nil {
		return err
	}

	newPath := utils.UniquePath(targetDir, filepath.Base(path))

	err = os.Rename(path, newPath)
	if err != nil {
		return err
	}

	return nil
}
