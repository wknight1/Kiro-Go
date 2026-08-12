# Kiro-Go 보안 분석 보고서

**분석 일시:** 2026-08-11  
**분석 대상:** Kiro-Go v1.1.5  
**분석 범위:** 전체 소스코드 (Go 백엔드 + 웹 프론트엔드)

---

## 목차

1. [종합 요약](#1-종합-요약)
2. [인증 및 세션 관리](#2-인증-및-세션-관리)
3. [민감 정보 저장 및 노출](#3-민감-정보-저장-및-노출)
4. [네트워크 보안](#4-네트워크-보안)
5. [입력 검증 및 인젝션 방지](#5-입력-검증-및-인젝션-방지)
6. [CORS 및 API 접근 제어](#6-cors-및-api-접근-제어)
7. [인증 토큰 외부 유출 분석](#7-인증-토큰-외부-유출-분석)
8. [발견된 취약점 목록](#8-발견된-취약점-목록)
9. [권장 조치사항](#9-권장-조치사항)

---

## 1. 종합 요약

| 항목 | 평가 |
|------|------|
| 전체 보안 수준 | ⚠️ 중간 위험 |
| 키/자격증명 외부 유출 | ✅ 업스트림 Kiro API로만 전달 (의도된 동작) |
| 어드민 인증 | ❌ 취약 (평문 비밀번호 헤더/쿠키) |
| 데이터 저장 암호화 | ❌ 없음 (평문 JSON) |
| TLS 검증 | ✅ 정상 (InsecureSkipVerify 없음) |
| 입력 검증 | ✅ 대부분 양호 |
| CORS 설정 | ❌ 와일드카드 허용 |
| Rate Limiting | ⚠️ API 키 쿼터만 존재, 서버 레벨 없음 |

### 핵심 결론

Kiro-Go는 **Kiro 계정 자격증명을 외부 제3자에게 유출하지 않습니다.** 토큰은 오직 AWS/Kiro 공식 엔드포인트(`codewhisperer.us-east-1.amazonaws.com`, `q.{region}.amazonaws.com`, `runtime.{region}.kiro.dev`)로만 전송됩니다.

그러나 **어드민 패널 보안이 취약**하여, 어드민 접근 권한이 탈취되면 저장된 모든 자격증명이 노출됩니다.

---

## 2. 인증 및 세션 관리

### 2.1 어드민 패널 인증 방식

**파일:** `proxy/handler.go` — `handleAdminAPI()` (line 2401~2410)

```go
password := r.Header.Get("X-Admin-Password")
if password == "" {
    cookie, _ := r.Cookie("admin_password")
    if cookie != nil {
        password = cookie.Value
    }
}
if password != config.GetPassword() {
    w.WriteHeader(401)
    ...
}
```

**문제점:**

- **[HIGH] 평문 비밀번호 헤더 전송:** `X-Admin-Password` 헤더로 매 요청마다 비밀번호 원문을 전송합니다. HTTPS 없이 사용하면 네트워크 스니핑으로 즉시 탈취됩니다.
- **[HIGH] 쿠키에 비밀번호 원문 저장:** `admin_password` 쿠키에 비밀번호가 평문으로 저장됩니다. `HttpOnly`, `Secure`, `SameSite` 플래그가 설정되지 않아 XSS 공격 시 탈취 가능합니다.
- **[HIGH] 타이밍 공격 취약:** `password != config.GetPassword()`는 문자열 직접 비교로, 상수 시간 비교(`crypto/subtle.ConstantTimeCompare`)를 사용하지 않습니다.
- **[MEDIUM] 세션 토큰 없음:** 진정한 세션 관리가 없습니다. 비밀번호 자체가 세션 역할을 하므로 비밀번호 변경 시 기존 "세션"을 무효화할 방법이 없습니다.
- **[MEDIUM] 브루트포스 방어 없음:** 로그인 시도 횟수 제한이 없어 브루트포스 공격에 무방비입니다.

### 2.2 비밀번호 저장 방식

**파일:** `config/config.go`

```go
type Config struct {
    Password string `json:"password"` // Admin panel password
    ...
}
```

**문제점:**

- **[HIGH] 비밀번호 평문 저장:** `data/config.json`에 비밀번호가 평문으로 저장됩니다. bcrypt/argon2 같은 해시 함수를 전혀 사용하지 않습니다.
- **[MEDIUM] 기본 비밀번호:** 기본값이 `"changeme"`로 설정되어 있어, 변경하지 않으면 누구나 어드민에 접근할 수 있습니다.

### 2.3 API 키 인증 (클라이언트→프록시)

**파일:** `proxy/auth.go`

```go
func (h *Handler) authenticate(r *http.Request) (*config.ApiKeyEntry, error) {
    if !config.IsApiKeyRequired() {
        return nil, nil  // 인증 없이 통과
    }
    ...
}
```

**긍정적 측면:**

- API 키 인증이 꺼져 있으면 전체 통과 (의도된 설계)
- 활성화 시 토큰/크레딧 한도 초과 검사 존재
- 키 없이 인증 활성화 시 fail-closed (모든 요청 거부)

**문제점:**

- **[LOW] 레거시 단일 API 키 직접 비교:** 레거시 경로에서 `provided != expected` 직접 비교로 타이밍 공격 가능

### 2.4 Microsoft SSO / OAuth 보안

**파일:** `auth/microsoft_sso.go`

**긍정적 측면:**

- PKCE(Proof Key for Code Exchange) 구현 확인
- `constantTimeEqual()` 함수로 state 파라미터 검증
- Microsoft 허용 호스트 화이트리스트 적용
- 콜백 URL이 반드시 `localhost:3128`이어야 함 (SSRF 방지)
- 세션 만료 TTL (10분) 및 최대 동시 세션 수(64) 제한 존재

---

## 3. 민감 정보 저장 및 노출

### 3.1 config.json — 평문 저장

`data/config.json`에 다음 민감 정보가 **암호화 없이 평문**으로 저장됩니다:

| 필드 | 민감도 | 설명 |
|------|--------|------|
| `password` | 🔴 HIGH | 어드민 비밀번호 평문 |
| `accessToken` | 🔴 HIGH | OAuth 액세스 토큰 |
| `refreshToken` | 🔴 HIGH | OAuth 리프레시 토큰 |
| `clientSecret` | 🔴 HIGH | OIDC 클라이언트 시크릿 |
| `kiroApiKey` | 🔴 HIGH | Kiro API 키 (`ksk_...`) |
| `apiKeys[].Key` | 🔴 HIGH | 로컬 API 키 평문 |

파일 퍼미션은 `0600`으로 올바르게 설정되어 있지만, 평문 저장은 파일 접근 권한이 우회되거나 백업이 유출될 경우 모든 자격증명이 노출됩니다.

### 3.2 /admin/api/accounts/{id}/full 엔드포인트

**파일:** `proxy/handler.go` — `apiGetAccountFull()`

```go
result := map[string]interface{}{
    "accessToken":   account.AccessToken,
    "refreshToken":  account.RefreshToken,
    "clientSecret":  account.ClientSecret,
    "kiroApiKey":    account.KiroApiKey,   // 평문 API 키 반환
    ...
}
```

**[HIGH]** 어드민 인증 후 특정 계정의 모든 민감 자격증명(accessToken, refreshToken, clientSecret, kiroApiKey)을 API로 전부 노출합니다. 어드민 패스워드 탈취 시 모든 계정 자격증명이 즉시 추출 가능합니다.

### 3.3 /admin/api/export 엔드포인트

**파일:** `proxy/handler.go` — `apiExportAccounts()`

```go
Credentials: ExportCredentials{
    AccessToken:  a.AccessToken,
    RefreshToken: a.RefreshToken,
    ClientSecret: a.ClientSecret,
    ...
},
```

**[HIGH]** 모든 계정의 자격증명을 JSON 형태로 일괄 내보내기할 수 있습니다. 어드민 접근 권한이 있으면 전체 자격증명 덤프가 가능합니다.

### 3.4 /admin/api/accounts 목록 (긍정적)

**파일:** `proxy/handler.go` — `apiGetAccounts()`

일반 계정 목록 API는 토큰을 노출하지 않고 `"hasToken": accountBearerToken(&a) != ""`로 존재 여부만 반환합니다. 이 부분은 올바르게 구현되어 있습니다.

### 3.5 로컬 API 키 마스킹 (긍정적)

**파일:** `config/apikeys.go`

```go
func MaskApiKey(key string) string {
    return key[:6] + "****" + key[len(key)-4:]
}
```

UI 표시 시 마스킹 함수가 존재하지만, 실제 전체 값이 저장/전송되는 경로가 별도로 존재하므로 마스킹은 표시 목적에만 한정됩니다.

---

## 4. 네트워크 보안

### 4.1 아웃바운드 엔드포인트 (토큰 유출 분석)

Kiro-Go가 토큰을 실제로 전송하는 엔드포인트를 코드에서 확인했습니다:

| 엔드포인트 | 목적 | 정상 여부 |
|-----------|------|----------|
| `https://codewhisperer.us-east-1.amazonaws.com/*` | Kiro REST API | ✅ 공식 AWS |
| `https://q.{region}.amazonaws.com/*` | Kiro 리저널 API | ✅ 공식 AWS |
| `https://runtime.{region}.kiro.dev/*` | Kiro 런타임 API | ✅ 공식 Kiro |
| `https://oidc.{region}.amazonaws.com/*` | AWS OIDC 토큰 갱신 | ✅ 공식 AWS |
| `https://login.microsoftonline.com/*` | Microsoft SSO | ✅ 공식 MS |
| `https://idc.{region}.amazonaws.com/*` | IAM Identity Center | ✅ 공식 AWS |

**결론:** 코드 분석 결과, 자격증명이 제3자 서버로 유출되는 경로는 발견되지 않았습니다.

**리전 검증 코드 확인:**

```go
// kiro_api.go
var kiroRegionPattern = regexp.MustCompile(`^[a-z]{2}(?:-[a-z0-9]+)+-[0-9]+$`)

func regionalizeURLForRegion(rawURL, region string) string {
    if !kiroRegionPattern.MatchString(region) {
        return rawURL  // 패턴 불일치 시 기본 URL 사용
    }
    ...
}
```

사용자 입력 리전 값이 엄격한 정규식으로 검증되므로 리전 값을 통한 SSRF는 불가합니다.

### 4.2 TLS 검증

전체 코드베이스에서 `InsecureSkipVerify`, `TLSClientConfig`, `SkipVerify` 등의 패턴이 **발견되지 않았습니다.** 모든 아웃바운드 HTTPS 연결은 기본 TLS 검증을 사용합니다.

### 4.3 프록시 설정 보안

**파일:** `proxy/handler.go` — `apiUpdateProxy()`

```go
if !strings.HasPrefix(req.ProxyURL, "http://") &&
   !strings.HasPrefix(req.ProxyURL, "https://") &&
   !strings.HasPrefix(req.ProxyURL, "socks5://") &&
   !strings.HasPrefix(req.ProxyURL, "socks5h://") {
    w.WriteHeader(400)
    ...
}
```

프록시 URL 형식 검증이 존재합니다. 그러나 프록시를 악의적인 서버로 설정하면 모든 아웃바운드 트래픽(토큰 포함)이 해당 프록시를 통과하므로, **어드민 접근 권한 탈취 = 토큰 전체 탈취**가 될 수 있습니다.

### 4.4 응답 크기 제한 (긍정적)

```go
// 프로파일 응답 크기 제한
const maxProfileResponseBytes = 1 << 20  // 1MB
const maxProfileErrorBytes    = 64 << 10 // 64KB

// 일부 엔드포인트의 요청 크기 제한
r.Body = http.MaxBytesReader(w, r.Body, 32<<10)  // 32KB
r.Body = http.MaxBytesReader(w, r.Body, 16<<10)  // 16KB
```

일부 엔드포인트에는 요청/응답 크기 제한이 있습니다. 그러나 메인 AI API 엔드포인트(`/v1/messages`, `/v1/chat/completions`)에는 크기 제한이 없어 대용량 요청이 가능합니다.

### 4.5 서버 바인딩

기본 설정이 `Host: "0.0.0.0"`으로 모든 인터페이스에 바인딩됩니다. 외부 노출 의도가 없는 경우 방화벽 설정이 필요합니다.

---

## 5. 입력 검증 및 인젝션 방지

### 5.1 ARN 검증 (긍정적)

```go
// kiro_api.go
var (
    kiroRegionPattern  = regexp.MustCompile(`^[a-z]{2}(?:-[a-z0-9]+)+-[0-9]+$`)
    kiroAccountPattern = regexp.MustCompile(`^[0-9]{12}$`)
    kiroProfilePattern = regexp.MustCompile(`^[A-Za-z0-9+=,.@_-]+$`)
)
```

Profile ARN의 각 구성요소를 정규식으로 엄격하게 검증합니다. ARN 인젝션을 통한 공격을 방지합니다.

### 5.2 Microsoft SSO SSRF 방지 (긍정적)

```go
// auth/microsoft_sso.go
allowedHosts := map[string]bool{
    "login.microsoftonline.com":        true,
    "login.microsoftonline.us":         true,
    "login.partner.microsoftonline.cn": true,
}
```

Microsoft 외부 IdP 엔드포인트가 화이트리스트로 제한되어 있습니다. IP 주소 직접 사용 차단, 기본 HTTPS 포트만 허용합니다.

### 5.3 요청 페이로드 검증 (긍정적)

Claude/OpenAI 요청에 대한 구조적 검증:
- 빈 메시지 배열 거부
- assistant-prefill 거부
- thinking 설정 범위 검증 (budget_tokens ≥ 1024 등)

### 5.4 웹 검색 URL (주의)

**파일:** `proxy/websearch.go`

웹 검색 기능이 MCP API를 통해 동작하며, 검색 쿼리가 외부 서비스로 전달됩니다. 사용자의 프롬프트 내용 일부가 웹 검색 쿼리로 변환되어 전송될 수 있습니다.

---

## 6. CORS 및 API 접근 제어

### 6.1 와일드카드 CORS

**파일:** `proxy/handler.go` — `ServeHTTP()`

```go
w.Header().Set("Access-Control-Allow-Origin", "*")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Api-Key, ...")
```

**[MEDIUM]** 모든 오리진에서의 요청을 허용합니다. API 프록시 특성상 어느 정도 의도된 설정일 수 있으나, 어드민 패널까지 동일한 CORS 정책이 적용됩니다.

브라우저에서 어드민 패널에 접근하는 경우, 다른 도메인의 악성 페이지에서 어드민 API를 호출할 수 있습니다 (단, `X-Admin-Password` 헤더가 필요하므로 실질적 위험은 제한적).

### 6.2 /v1/models 엔드포인트 (인증 없음)

```go
case path == "/v1/models" || path == "/models":
    h.handleModels(w, r)  // 인증 없음
```

**[LOW]** 모델 목록이 인증 없이 공개됩니다. 직접적인 보안 위협은 아니지만, 정보 노출(information disclosure)에 해당합니다.

### 6.3 /health 엔드포인트 (인증 없음)

버전 정보와 업타임이 인증 없이 공개됩니다. 공격자가 버전별 취약점을 파악하는 데 활용될 수 있습니다.

---

## 7. 인증 토큰 외부 유출 분석

### 7.1 토큰 전송 경로 상세 분석

**파일:** `proxy/kiro_headers.go` — `applyKiroBaseHeaders()`

```go
func applyKiroBaseHeaders(req *http.Request, account *config.Account, values kiroHeaderValues) {
    token := accountBearerToken(account)
    if token != "" {
        req.Header.Set("Authorization", "Bearer "+token)
    }
    ...
}
```

토큰은 `Authorization: Bearer` 헤더로 설정되며, 이 함수는 다음 두 경우에만 호출됩니다:
1. `setKiroHeaders()` → REST API 호출 (AWS/Kiro 공식 도메인)
2. `buildStreamingHeaderValues()` → 스트리밍 API 호출 (AWS/Kiro 공식 도메인)

**제3자 유출 없음** — 토큰이 공격자 제어 서버로 전달되는 코드 경로는 존재하지 않습니다.

### 7.2 프록시 설정을 통한 간접 유출 위험

어드민 패널에서 아웃바운드 프록시 URL을 변경할 수 있습니다. 어드민 권한이 탈취된 경우:

```
공격자가 proxyURL을 http://attacker.com:8080으로 설정
→ 모든 Kiro API 요청이 공격자 서버를 경유
→ Authorization 헤더의 토큰이 공격자에게 노출
```

이는 어드민 권한 탈취 이후의 2차 공격 경로입니다.

### 7.3 응답 저장소 (responses_store.go)

`/v1/responses` API의 응답이 로컬 디스크에 저장됩니다:

```go
func responsesDir() string {
    return filepath.Join(config.GetConfigDir(), "responses")
}
```

저장된 응답에 민감한 대화 내용이 포함될 수 있습니다. 파일 접근 권한 설정이 중요합니다.

---

## 8. 발견된 취약점 목록

| # | 심각도 | 위치 | 설명 |
|---|--------|------|------|
| V-01 | 🔴 HIGH | `config/config.go` | 어드민 비밀번호 평문 저장 (bcrypt 없음) |
| V-02 | 🔴 HIGH | `proxy/handler.go:2404` | 비밀번호를 요청 헤더/쿠키에 평문 전송 |
| V-03 | 🔴 HIGH | `proxy/handler.go:2407` | 비밀번호 직접 비교 (타이밍 공격 취약) |
| V-04 | 🔴 HIGH | `proxy/handler.go:apiGetAccountFull()` | 어드민 인증 후 토큰/시크릿 전체 노출 |
| V-05 | 🔴 HIGH | `proxy/handler.go:apiExportAccounts()` | 전체 자격증명 일괄 내보내기 기능 |
| V-06 | 🔴 HIGH | `config/config.go:Load()` | 기본 비밀번호 `"changeme"` 하드코딩 |
| V-07 | 🟠 MEDIUM | `proxy/handler.go:ServeHTTP()` | CORS 와일드카드 (`*`) 설정 |
| V-08 | 🟠 MEDIUM | `proxy/handler.go` | 어드민 패널 브루트포스 방어 없음 |
| V-09 | 🟠 MEDIUM | `proxy/handler.go` | 세션 관리 없음 (비밀번호가 곧 세션 토큰) |
| V-10 | 🟠 MEDIUM | `proxy/handler.go` | 메인 API 엔드포인트 요청 크기 제한 없음 |
| V-11 | 🟡 LOW | `proxy/handler.go` | `/v1/models`, `/health` 정보 노출 (인증 없음) |
| V-12 | 🟡 LOW | `proxy/auth.go` | 레거시 API 키 비상수 시간 비교 |
| V-13 | 🟡 LOW | `config/config.go` | 서버 기본 바인딩 `0.0.0.0` |

---

## 9. 권장 조치사항

### 9.1 즉시 조치 (HIGH)

**비밀번호 해시화 적용:**
```go
// 저장 시
import "golang.org/x/crypto/bcrypt"
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
cfg.PasswordHash = string(hash)

// 검증 시
err := bcrypt.CompareHashAndPassword([]byte(cfg.PasswordHash), []byte(provided))
```

**세션 토큰 도입:**
```go
// 로그인 성공 시 랜덤 세션 토큰 발급
sessionToken := generateSecureToken(32)
http.SetCookie(w, &http.Cookie{
    Name:     "session",
    Value:    sessionToken,
    HttpOnly: true,
    Secure:   true,  // HTTPS에서만
    SameSite: http.SameSiteStrictMode,
    MaxAge:   3600,
})
```

**타이밍 공격 방지:**
```go
import "crypto/subtle"
if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
    // 인증 실패
}
```

### 9.2 단기 조치 (MEDIUM)

**브루트포스 방어:**
```go
// IP별 실패 횟수 추적, 5회 실패 시 잠금
type loginTracker struct {
    attempts int
    lockedUntil time.Time
}
```

**apiGetAccountFull 응답 필터링:**
- 토큰/시크릿은 기본적으로 마스킹
- 명시적 "reveal" 액션을 별도로 두거나 재인증 요구

**CORS 제한:**
```go
// 어드민 API는 same-origin만 허용
if strings.HasPrefix(path, "/admin/") {
    w.Header().Set("Access-Control-Allow-Origin", "")
} else {
    w.Header().Set("Access-Control-Allow-Origin", "*")
}
```

**요청 크기 제한 추가:**
```go
// 메인 API �핸들러에도 적용
r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB
```

### 9.3 장기 조치 (권장)

- **HTTPS 강제:** Reverse proxy(nginx/caddy) 앞에 두어 TLS 종료 처리
- **민감 필드 암호화 저장:** config.json의 토큰/시크릿을 AES-GCM으로 암호화 (키는 환경변수로 분리)
- **감사 로그:** 어드민 API 접근, 자격증명 조회, 내보내기 이벤트 로깅
- **Docker 시크릿 활용:** `ADMIN_PASSWORD` 환경변수를 Docker Secret으로 관리

---

## 부록: 보안 체크리스트

운영 배포 전 확인 사항:

- [ ] `ADMIN_PASSWORD` 환경변수로 강력한 비밀번호 설정 (`changeme` 변경 필수)
- [ ] 리버스 프록시(nginx)로 HTTPS 적용
- [ ] 방화벽으로 8080 포트 외부 노출 제한 (필요한 IP만 허용)
- [ ] `data/` 디렉토리 파일 퍼미션 확인 (소유자만 읽기)
- [ ] Docker 사용 시 내부 네트워크에서만 접근 가능하도록 설정
- [ ] 정기적인 자격증명 로테이션 계획 수립
- [ ] 로그 레벨을 `info` 이상으로 유지 (debug 로그는 민감 정보 포함 가능)

---

*이 보고서는 소스코드 정적 분석을 기반으로 작성되었습니다. 런타임 동적 분석 및 침투 테스트는 별도로 수행되어야 합니다.*
