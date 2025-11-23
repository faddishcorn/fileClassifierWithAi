package classifier

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func ClassifyFiles(apiKey, targetDir, prompt string, logChan chan string) {
	defer close(logChan)

	if targetDir == "" {
		logChan <- "No target directory provided. Please select a folder."
		return
	}

	// gemini 클라이언트 생성
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		logChan <- fmt.Sprintf("Failed to create client: %v", err)
		return
	}
	defer client.Close()

	// generative 모델 생성
	model := client.GenerativeModel("gemini-2.0-flash")

	// Read the files and folders from the target directory
	files, err := os.ReadDir(targetDir)
	if err != nil {
		logChan <- fmt.Sprintf("Failed to read directory: %v", err)
		return
	}

	// 각 파일 및 폴더에 대해 수행
	for _, file := range files {
		content := fmt.Sprintf("User instruction: '%s'. File name: '%s'. Based on the instruction, what folder should this file be moved to? Respond with ONLY the folder name. If it should not be moved, respond with 'ignore'.", prompt, file.Name())

		resp, err := model.GenerateContent(ctx, genai.Text(content))
		if err != nil {
			logChan <- fmt.Sprintf("Failed to generate content for %s: %v", file.Name(), err)
			continue
		}

		folderName := ""
		if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
			if text, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
				folderName = strings.TrimSpace(string(text))
				if parts := strings.Split(folderName, ":"); len(parts) > 1 {
					folderName = strings.TrimSpace(parts[len(parts)-1])
				}
				folderName = strings.ReplaceAll(folderName, "\n", "")
				folderName = strings.ReplaceAll(folderName, "\r", "")
			}
		}

		if folderName == "" || strings.ToLower(folderName) == "ignore" {
			logChan <- fmt.Sprintf("Ignoring %s", file.Name())
			continue
		}

		destDir := fmt.Sprintf("%s/%s", targetDir, folderName)
		if _, err := os.Stat(destDir); os.IsNotExist(err) {
			if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
				logChan <- fmt.Sprintf("Failed to create directory %s: %v", destDir, err)
				continue
			}
		}

		oldPath := fmt.Sprintf("%s/%s", targetDir, file.Name())
		newPath := fmt.Sprintf("%s/%s", destDir, file.Name())
		if err := os.Rename(oldPath, newPath); err != nil {
			logChan <- fmt.Sprintf("Failed to move %s to %s: %v", oldPath, newPath, err)
			continue
		}

		logChan <- fmt.Sprintf("Moved %s to %s", oldPath, newPath)
	}
}
