.PHONY: build test vet run clean help

BINARY := kiro-go
BUILD_FLAGS := -ldflags="-s -w"

## build: 바이너리 빌드
build:
	go build $(BUILD_FLAGS) -o $(BINARY) .

## test: 테스트 실행 (race detector 포함)
test:
	go test -race -count=1 ./...

## test-race: race detector 포함 테스트 (알려진 레이스 조건 주의)
test-race:
	go test -race -count=1 ./...

## vet: 정적 분석
vet:
	go vet ./...

## check: vet + test 통합 실행
check: vet test

## run: 로컬 실행 (data/ 디렉토리 자동 생성)
run:
	mkdir -p data
	go run . 

## clean: 빌드 아티팩트 제거
clean:
	rm -f $(BINARY) $(BINARY).exe
	go clean ./...

## help: 사용 가능한 명령어 출력
help:
	@echo "사용 가능한 명령어:"
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  make /'
