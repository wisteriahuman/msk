package service

import (
	"os"
	"path/filepath"
	"strings"
)

type Collector struct {
	ignorePatterns []string
}

func NewCollector() *Collector {
	return &Collector{
		ignorePatterns: []string{
			".git",
			"node_modules",
			"vendor",
			".idea",
			".vscode",
			"__pycache__",
			"*.exe",
			"*.dll",
			"*.so",
			"*.dylib",
		},
	}
}

func (c *Collector) CollectFiles(root string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		for _, pattern := range c.ignorePatterns {
			if matched, _ := filepath.Match(pattern, info.Name()); matched {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.Contains(relPath, pattern) {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		if !info.IsDir() {
			files = append(files, relPath)
		}

		return nil
	})

	return files, err
}
