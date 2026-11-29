# Render Free Web Service 배포 준비

## Render 설정

백엔드 전용 GitHub 저장소를 선택한다. `go.mod`가 저장소 루트에 있으므로 Root Directory는 비운다.

| 설정 | 값 |
| --- | --- |
| Runtime / Instance Type | Go / Free |
| Build Command | `go build -trimpath -o medilingo .` |
| Start Command | `./medilingo` |
| Health Check Path | `/healthz` |
| Auto-Deploy | Off |

Render는 `PORT`를 주입하며 기본값은 10000이다. 서버는 `0.0.0.0:$PORT`에 바인딩한다. 로컬에서 PORT가 없으면 기존 `HTTP_ADDR` 또는 `127.0.0.1:8080`을 사용한다. Go 런타임은 `go.mod`에 필요한 Go 1.27.4 이상인지 빌드 로그에서 확인한다. `GET /healthz`는 프로세스 응답을 확인하며 DB나 번역 서비스를 호출하지 않는다.

[Render 웹 서비스](https://render.com/docs/web-services) · [런타임 버전](https://render.com/docs/language-support) · [Health Checks](https://render.com/docs/health-checks)

## TiDB 권한과 네트워크

TiDB 관리자 계정으로 [tidb_render_user.sql](sql/tidb_render_user.sql)의 접두사와 비밀번호 자리표시자를 SQL 편집기에서 바꿔 실행한다. 비밀번호에 작은따옴표를 쓰면 SQL 문자열 규칙에 맞춰 이스케이프한다. `SHOW GRANTS`로 템플릿 조회, 카드 CRUD, 번역 조회·삽입·삭제 권한만 있는지 확인한다. 앱 계정의 테이블 변경 권한이나 관리자 권한은 필요하지 않다.

Render 서비스의 **Connect → Outbound**에 표시되는 모든 CIDR을 TiDB Starter의 **Public Endpoint 방화벽**에 등록한다. Render 기본 대역은 같은 리전의 다른 서비스와 공유된다. TiDB 사용자 인증 및 TLS도 함께 적용한다. 대시보드의 인스턴스 호스트와 포트를 사용한다.

[TiDB 사용자명 접두사](https://docs.pingcap.com/tidbcloud/select-cluster-tier/?compatibility=mysql&plan=starter) · [TiDB 방화벽](https://docs.pingcap.com/tidbcloud/connect-via-standard-connection-serverless/) · [Render 아웃바운드 IP](https://render.com/docs/outbound-ip-addresses)

## 환경변수

Render Dashboard의 Environment에 입력한다. 저장소, Cloudflare 공개 빌드 변수, 브라우저에 시크릿을 넣지 않는다.

| 변수 | 값 |
| --- | --- |
| `GIN_MODE` | `release` |
| `DB_MODE` | `tidb`. 서버 인증서와 호스트명을 검증한다. |
| `DB_HOST`, `DB_PORT` | TiDB Connect에 표시된 호스트와 포트 |
| `DB_USER`, `DB_PASSWORD` | 접두사가 붙은 전용 계정과 비밀번호 |
| `DB_NAME` | `medilingo` |
| `CORS_ALLOWED_ORIGINS` | 직접 교차 출처 호출이 필요한 경우에만 실제 HTTPS Origin을 쉼표로 구분해 입력한다. 경로와 끝 슬래시는 제외한다. 동일 출처 프록시에서는 보통 비워도 된다. |
| `TRANSLATION_PROVIDER` | Google 번역 활성화 시 `google` |
| `TRANSLATION_ENABLED` | 운영 기본값 `false`. 사용량 테이블과 설정을 확인한 뒤 별도 승인 시에만 `true`. |
| `GOOGLE_TRANSLATE_API_KEY` | Google Cloud Translation API로 제한한 서버 전용 키 |
| `GOOGLE_TRANSLATE_MONTHLY_LIMIT` | 기본 450,000자. 1~450,000 범위에서 낮출 수 있다. 사용량은 TiDB에 기록한다. |
| `API_PROXY_TOKEN` | Pages Functions의 동명 Secret과 일치하는 긴 랜덤 서버 간 토큰 |
| `AUTH_PASSWORD_HASH`, `AUTH_SESSION_KEY` | 로컬에서 `go run ./cmd/auth-config`로 생성한다. Render에만 해시·서명 키를 등록한다. |

Render의 기본 `RENDER=true` 환경에서는 디자인·카드·번역 API가 서버 간 토큰과 7일 사용자 세션을 모두 요구한다. 운영 번역은 기본 비활성이며, 활성화 시에도 `TRANSLATION_PROVIDER=google`, `DB_MODE=tidb`, 유효한 키와 한도 설정이 필요하다. TiDB 사용량 커밋이 실패하면 HTTP 503을 반환한다. 배포 전에 [TiDB 로그인 시도 제한 SQL](sql/TIDB_LOGIN_ATTEMPTS.md)을 적용한다. 제한 저장소를 사용할 수 없으면 새 로그인은 HTTP 503을 반환한다.

[Render 기본 환경변수](https://render.com/docs/environment-variables) · [Render Free 파일시스템](https://render.com/docs/free) · [Google Translation 할당량](https://docs.cloud.google.com/translate/quotas)

운영 번역 활성화 전 [TiDB 월별 사용량 SQL](sql/TIDB_TRANSLATION_MONTHLY_USAGE.md)을 적용한다.

## 공개 전 확인

- 현재 프런트엔드는 상대 경로 `/api/medilingo/v1`을 호출한다. Cloudflare Pages에서 사용하려면 해당 경로를 Render로 전달하는 동일 출처 서버 프록시가 필요하다. CORS 설정만으로는 요청이 Render에 도착하지 않는다.
- Pages 프록시에서 사용자 인증 방식과 허용 사용자를 설정한 후 연결한다. 토큰을 공개 프런트엔드 변수나 브라우저에 넣지 않는다.
- 첫 배포 후 `/healthz`의 200, 토큰 없는 디자인·카드·번역 요청의 401을 확인한다. Free 인스턴스는 유휴 상태에서 절전되므로 첫 요청이 지연될 수 있다.

```powershell
curl.exe -i https://YOUR-SERVICE.onrender.com/healthz
curl.exe -i -X POST https://YOUR-SERVICE.onrender.com/api/medilingo/v1/card/translation
```

[Cloudflare Pages Functions 라우팅](https://developers.cloudflare.com/pages/functions/routing/) · [Render Free 제한](https://render.com/docs/free)
