# Kiro-Go

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)](https://www.docker.com/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Kiro 계정을 OpenAI / Anthropic 호환 API 서비스로 변환합니다.

[English](README.md) | [中文](README_CN.md) | [Tiếng Việt](README_VI.md) | [한국어](README_KO.md)

이 프로젝트가 도움이 되셨다면 Star를 눌러주세요 ⭐

## 주요 기능

- Anthropic `/v1/messages`, OpenAI `/v1/chat/completions` & OpenAI `/v1/responses` 지원
- 라운드-로빈 로드 밸런싱이 적용된 멀티 계정 풀
- 토큰 자동 갱신, SSE 스트리밍, 웹 관리 패널
- 다양한 인증 방식: AWS Builder ID, IAM Identity Center (기업 SSO), Microsoft Enterprise SSO, SSO Token, 로컬 캐시, Credentials JSON, Kiro API Key
- 사용량 추적, 계정 가져오기/내보내기, 다국어 지원 (중문 / 영문 / 베트남어 / 한국어)
- 아웃바운드 프록시 설정 지원 (SOCKS5 / HTTP)

## 빠른 시작

### Docker Compose (권장)

```bash
git clone https://github.com/wknight1/Kiro-Go.git
cd Kiro-Go
mkdir -p data
docker-compose up -d
```

### Docker Run

```bash
docker run -d \
  --name kiro-go \
  -p 8080:8080 \
  -e ADMIN_PASSWORD=your_secure_password \
  -v /path/to/data:/app/data \
  --restart unless-stopped \
  ghcr.io/wknight1/kiro-go:latest
```

### 소스에서 빌드

```bash
git clone https://github.com/wknight1/Kiro-Go.git
cd Kiro-Go
go build -o kiro-go .
./kiro-go
```

### Zeabur에 배포

이 레포는 `Dockerfile`을 포함하고 있어 Zeabur에서 바로 빌드 및 실행됩니다.

**옵션 1: 대시보드 (원클릭)**

1. 이 레포를 GitHub 계정으로 Fork합니다.
2. Zeabur에서 새 서비스를 생성하고 **GitHub에서 배포**를 선택한 후 Fork한 레포를 선택합니다.
3. Zeabur가 `Dockerfile`을 자동으로 감지하여 이미지를 빌드합니다.
4. **네트워킹** 탭에서 포트 `8080`을 노출하고 도메인을 연결합니다.
5. **환경변수** 탭에서 최소한 `ADMIN_PASSWORD` (관리 패널 비밀번호)를 설정합니다.
6. 재배포 후에도 계정/설정이 유지되려면 `/app/data`에 볼륨을 마운트합니다.

**옵션 2: CLI**

```bash
npm i -g zeabur
zeabur auth login
zeabur deploy
```

> 프로젝트 루트에서 명령어를 실행하세요. CLI는 `.zeabur/context.json`에 대상 프로젝트/서비스 정보를 저장합니다 (개인 ID가 포함되므로 커밋하지 마세요).

서비스가 실행되면 `https://<your-domain>/admin`을 열어 로그인하세요.

설정은 `data/config.json`에 자동으로 생성됩니다. 영속성을 위해 `/app/data`를 마운트하세요. 기본 관리자 비밀번호는 `changeme`이며, `ADMIN_PASSWORD` 환경변수로 재정의하거나 운영 전에 관리 패널에서 변경하세요.

## 사용 방법

`http://localhost:8080/admin`을 열고 로그인한 후 계정을 추가하면 API를 호출할 수 있습니다:

```bash
# Claude
curl http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "anthropic-version: 2023-06-01" \
  -d '{"model":"claude-sonnet-4.5","max_tokens":1024,"messages":[{"role":"user","content":"안녕하세요!"}]}'

# OpenAI
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer any" \
  -d '{"model":"gpt-4o","messages":[{"role":"user","content":"안녕하세요!"}]}'
```

### Kiro API Key 계정 추가

관리 패널에서 계정 추가 시 **API Key**를 선택하고 `ksk_...` (또는 `ksk_...|region`)을 붙여넣으세요.

Credentials API를 통해 가져올 수도 있습니다:

```bash
curl -X POST http://localhost:8080/admin/api/auth/credentials \
  -H "Content-Type: application/json" \
  -H "Cookie: <admin-session>" \
  -d '{"kiroApiKey":"ksk_your_key|us-east-1","authMethod":"api_key","nickname":"cli-key"}'
```

API Key 계정은 `tokentype: API_KEY`로 Kiro CLI 런타임(`https://runtime.{region}.kiro.dev/`)을 호출합니다. OAuth 갱신을 건너뛰고 `profileArn`을 사용하지 않습니다.

## Thinking 모드

모델명에 접미사(기본값: `-thinking`)를 추가하면 됩니다 (예: `claude-sonnet-4.5-thinking`). 최상위 `thinking` 설정(`{"type":"enabled","budget_tokens":2048}` 또는 `{"type":"adaptive"}`)을 포함한 Claude 호환 요청도 Thinking 모드를 자동으로 활성화합니다. 관리 패널의 설정 - Thinking 모드에서 출력 형식을 설정할 수 있습니다.

## 아웃바운드 프록시

제한된 네트워크 환경의 사용자는 관리 패널의 **설정 - 아웃바운드 프록시 설정**에서 아웃바운드 프록시를 설정할 수 있습니다. SOCKS5 및 HTTP 프록시를 지원합니다.

설정은 재시작 없이 즉시 적용됩니다.

## 환경 변수

| 변수명 | 설명 | 기본값 |
|--------|------|--------|
| `CONFIG_PATH` | 설정 파일 경로 | `data/config.json` |
| `ADMIN_PASSWORD` | 관리 패널 비밀번호 (설정 파일 재정의) | - |

## 기여하기

친근한 토론을 환영합니다. 문제가 생기면 먼저 Claude Code, Codex 또는 유사한 도구에 도움을 요청해보세요 — 대부분의 문제는 그 방식으로 해결됩니다. PR은 더욱 환영합니다.

## 친구 링크

- [LINUX DO](https://linux.do)

## 면책 조항

교육 및 연구 목적으로만 사용하세요. Amazon, AWS 또는 Kiro와 무관합니다. 사용자는 관련 서비스 약관 및 법률을 준수할 책임이 있습니다. 사용에 따른 책임은 사용자에게 있습니다.

## 라이선스

[MIT](LICENSE)
