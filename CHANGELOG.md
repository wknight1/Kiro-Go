# CHANGELOG

## [Unreleased]

### 추가
- 한국어(ko) 다국어 지원 — 웹 관리 패널 및 README_KO.md
- `docs/아키텍처.md`, `docs/기능목록.md`, `docs/개발가이드.md` 문서화
- `Makefile` 추가 (`make build`, `make test`, `make check`, `make run`, `make clean`)
- `.github/workflows/ci.yml` — Go 빌드/vet/테스트 CI 워크플로우 (race detector 포함)
- `logger` 패키지 단위 테스트 추가 (커버리지 0% → 94.3%)
- `pool` 패키지 테스트 보강 (커버리지 45% → 58%)
- `SECURITY_REPORT.md` 보안 분석 보고서

### 수정
- `config.go` 데이터 레이스 수정 — `cfgPath` 초기화/읽기 동시성 보호
- 어드민 비밀번호 비교를 `crypto/subtle.ConstantTimeCompare`로 교체 (타이밍 공격 방어)
- `proxy/kiro_api_test.go` — IAM Identity Center idc 리전 테스트 기대값 현행화
- `kiroProfileRegionCandidates` — idc 계정의 auth 리전을 candidates에 포함하도록 개선
- unchecked `json.Decode` 2곳에 EOF 방어 코드 추가
- 전체 Go 소스코드 중국어 주석 → 영어로 완전 전환
- `version.json` changelog 중국어 제거
- GitHub URL `Quorinex/Kiro-Go` → `wknight1/Kiro-Go` 전체 현행화
- Docker 이미지 `ghcr.io/quorinex/kiro-go` → `ghcr.io/wknight1/kiro-go`
- `.gitignore`에 `.kiro/` 추가

## [1.1.5] - 2026-07-29

### 추가
- 스트림 무결성 감지 — 빈 스트림 및 절단된 스트림 감지 (#146)
- 베트남어(vi) 다국어 지원 추가

### 수정
- 업스트림 stop reason, tool call, cancellation 올바르게 읽기 (#145)
