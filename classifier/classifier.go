package classifier

import (
	"context"
	"fmt"
	"os"
	"path/filepath" // 경로 처리를 위해 추가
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

	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		logChan <- fmt.Sprintf("Failed to create client: %v", err)
		return
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.0-flash")

	files, err := os.ReadDir(targetDir)
	if err != nil {
		logChan <- fmt.Sprintf("Failed to read directory: %v", err)
		return
	}

	for _, file := range files {
		// 1. 파일인지 폴더인지 구분
		itemType := "File"
		if file.IsDir() {
			itemType = "Folder"
		}

		// 2. 프롬프트에 타입 정보 포함 (Folder라고 명시)
		content := fmt.Sprintf(`
		User instruction: '%s'
		Target Item: '%s' (Type: %s)
		
		Task: Based on the instruction, decide the destination folder name for this item.
		- If it's a Folder, you can move it inside another folder.
		- Respond with ONLY the folder name.
		- If it should not be moved, respond with 'ignore'.
		`, prompt, file.Name(), itemType)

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
				// 윈도우 경로 금지 문자 제거
				folderName = strings.ReplaceAll(folderName, "/", "")
				folderName = strings.ReplaceAll(folderName, "\\", "")
			}
		}

		if folderName == "" || strings.ToLower(folderName) == "ignore" {
			logChan <- fmt.Sprintf("Ignoring %s", file.Name())
			continue
		}

		// 3. 자기 자신으로의 이동 방지 (image -> image 폴더 이동 막기)
		if strings.EqualFold(file.Name(), folderName) {
			logChan <- fmt.Sprintf("Skipping %s: Cannot move folder into itself.", file.Name())
			continue
		}

		// 경로 생성 (filepath.Join 사용 권장)
		destDir := filepath.Join(targetDir, folderName)
		
		// 대상 폴더 생성
		if _, err := os.Stat(destDir); os.IsNotExist(err) {
			if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
				logChan <- fmt.Sprintf("Failed to create directory %s: %v", destDir, err)
				continue
			}
		}

		oldPath := filepath.Join(targetDir, file.Name())
		newPath := filepath.Join(destDir, file.Name())

		// 4. 이동 실행
		if err := os.Rename(oldPath, newPath); err != nil {
			// 폴더 이동 시 권한 문제나 사용 중인 파일 체크
			logChan <- fmt.Sprintf("Failed to move %s to %s: %v", oldPath, newPath, err)
			continue
		}

		logChan <- fmt.Sprintf("Moved [%s] %s to %s", itemType, file.Name(), folderName)
	}
}