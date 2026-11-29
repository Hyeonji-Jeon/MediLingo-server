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
| `GOOGLE_TRANSLATE_API_KEY` | Google Cloud Translation API로 제한한 서버 전용 키 |
| `GOOGLE_TRANSLATE_MONTHLY_LIMIT` | 활성화 시 앱 한도 `450000` |
| `GOOGLE_TRANSLATE_USAGE_DIR` | 현재 파일 기반 카운터 경로. Render Free의 로컬 파일은 휘발성이므로 월간 제한이 재시작과 절전 후 유지되지 않는다. |
| `TRANSLATION_ACCESS_TOKEN` | 인증된 서버 간 프록시를 연결할 때만 설정하는 별도의 긴 랜덤 토큰 |

Render의 기본 `RENDER=true` 환경에서 번역 토큰을 비워 두면 모든 번역 요청이 HTTP 401로 막힌다. 토큰을 설정하더라도 `Authorization: Bearer <token>`이 일치하는 요청만 번역 공급자에 도달한다. 초기 공개 테스트에서는 번역 토큰과 Google 키를 등록하지 않는다. Google 쪽 할당량을 보수적으로 설정하고, 재시작에도 누적되는 월간 사용량 저장 방식이 준비된 뒤 번역을 활성화한다.

[Render 기본 환경변수](https://render.com/docs/environment-variables) · [Render Free 파일시스템](https://render.com/docs/free) · [Google Translation 할당량](https://docs.cloud.google.com/translate/quotas)

## 공개 전 확인

- 현재 프런트엔드는 상대 경로 `/api/medilingo/v1`을 호출한다. Cloudflare Pages에서 사용하려면 해당 경로를 Render로 전달하는 동일 출처 서버 프록시가 필요하다. CORS 설정만으로는 요청이 Render에 도착하지 않는다.
- 약국에서 자동 번역을 사용하려면 프록시가 먼저 약사 또는 허용된 사용자를 인증하고 그 후 서버에서 번역 토큰을 첨부해야 한다. 공개 사용자에게 프록시로 번역을 호출할 수 있게 해 두면 Render의 토큰을 숨겨도 비용을 제어할 수 없다.
- 기존 카드·템플릿 API에는 사용자 인증이 없다. Render 주소에 직접 접근하면 카드 조회·등록·수정·삭제가 가능하므로 실제 저장 데이터를 사용하는 공개 전환은 해당 API의 직접 접근까지 보호한 뒤 진행한다. CORS는 브라우저 정책이며 직접 HTTP 호출의 인증 수단이 아니다.
- 첫 배포 후 `/healthz`의 200, 토큰 없는 번역 요청의 401을 확인한다. Free 인스턴스는 유휴 상태에서 절전되므로 첫 요청이 지연될 수 있다.

```powershell
curl.exe -i https://YOUR-SERVICE.onrender.com/healthz
curl.exe -i -X POST https://YOUR-SERVICE.onrender.com/api/medilingo/v1/card/translation
```

[Cloudflare Pages Functions 라우팅](https://developers.cloudflare.com/pages/functions/routing/) · [Render Free 제한](https://render.com/docs/free)
