<div align="center">

# 📂 AI 스마트 파일 분류기
**자연어로 정리하는 안전한 데스크톱 파일 관리자**  
“사진은 추억 폴더로, 문서는 업무 폴더로” – 복잡한 다운로드 폴더, 이제 말로 정리하세요.

</div>

## 🔍 개요
AI에게 자연어로 의도를 전달하면 파일 이름을 기반으로 폴더 이동/분류/격리를 수행하는 **Go + Fyne** 기반 데스크톱 앱입니다. 

## 🚀 주요 기능
- **자연어 분류**: "여행 사진만 모아줘", "과제 관련 파일은 Assignments 폴더로" 등 명령 처리
- **안전한 삭제(Soft Delete)**: 삭제 요청은 실제 삭제가 아닌 `_Trash` 폴더로 이동
- **로컬 실행**: 브라우저 기반이 아닌 데스크톱 네이티브 환경

## 🧠 동작 흐름
1. **수집**: 선택된 디렉터리의 파일/폴더 이름만 스캔 (내용 미전송)
2. **프롬프트 결합**: 사용자의 자연어 명령 + 개별 파일명으로 AI 질의 구성
3. **판단**: 모델 응답을 해석해 이동/무시 여부 결정
4. **실행**: OS 수준 `rename`, 필요 시 `mkdir` 수행
5. **로그**: GUI에 처리 결과 실시간 표시

## 🏗 아키텍처 개요
```
main.go        → 앱 초기화(Fyne App) 및 GUI 표시
gui/gui.go     → 입력 폼, 디렉터리 선택, 로그 뷰, 실행 트리거
classifier/    → Gemini API 호출 + 파일 이동 로직
README.md      → 문서
```

## 🔧 기술 스택
- **Language**: Go Language
- **GUI**: Fyne v2
- **AI**: Google Generative AI (Gemini)
- **빌드 환경**: Windows + TDM-GCC (정적/GUI 빌드 옵션 활용)

## ✅ 요구 사항 (Prerequisites)
| 구분 | 필요 | 비고 |
|------|------|------|
| Go | 1.23 이상 (go.mod엔 1.25.4) | https://go.dev |
| C Compiler | GCC(TDM-GCC 권장) | Fyne 저수준 렌더링 |

## ▶ 실행 (Development Run)
```powershell
# 의존성 정리
go mod tidy

# 전체 패키지 실행 (점 . 중요)
go run .
```

## 🏗 빌드 (Production Build)
정적 링크 + 콘솔 숨김:
```powershell
go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o AI_File_Sorter.exe .
```
실행:
```powershell
./AI_File_Sorter.exe
```

## 🧩 환경 변수 & 설정
| 변수 | 설명 | 
|------|------|
| FYNE_GRAPHICS_DRIVER | 소프트웨어 렌더링 강제 | 
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "1"

## ⚠ 면책
자동 분류 전 중요한 자료는 백업하세요. AI의 판단 오류(Hallucination) 가능성이 있습니다.


---
문의 / 개선 제안은 이슈 등록으로 공유해주세요. 즐거운 정리 되세요! 
