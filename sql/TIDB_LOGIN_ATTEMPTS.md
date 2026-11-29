# TiDB 로그인 시도 제한

기존 인스턴스에서는 관리자 계정으로 `medilingo`를 선택하고 [테이블 생성 SQL](tidb_login_attempts.sql), [기존 운영 계정에 대한 권한 SQL](tidb_login_attempts_grants.sql) 순서로 실행한다. 권한 SQL의 접두사는 기존 운영 계정과 동일하게 지정한다. 새 인스턴스에서는 전체 스키마와 운영 계정 생성 SQL에 이미 포함되어 있다.

| 컬럼 | 타입 | 용도 |
| --- | --- | --- |
| `attempt_key` | `CHAR(64)`, 기본 키 | IP 범위 또는 전체 제한에 사용하는 고정 길이 키. 원본 IP는 저장하지 않는다. |
| `attempt_count` | `INT UNSIGNED` | 해당 제한 주기에서 사용된 시도 수. 비밀번호가 일치하면 해당 회차를 반환한다. 진행 중인 검증도 제한에 포함된다. |
| `expires_at` | `BIGINT` | 제한 해제 시각. 기존 DB 시각과 동일한 Unix 초 단위다. 만료 정리에 사용하는 인덱스가 있다. |

운영 계정의 추가 권한은 `login_attempts` 테이블에 대한 SELECT, INSERT, UPDATE, DELETE뿐이다. 회원, 카드, 번역 데이터의 변경은 없다.

## 제한과 정리

- 제한은 15분 동안 개별 IPv4 또는 IPv6 /64당 5회, 서비스 전체 100회다. 성공한 인증은 해당 시도를 돌려준다. 진행 중인 요청도 예약으로 잡히므로 동시에 비밀번호를 추측해도 해당 횟수를 넘겨 검증하지 않는다. 비정상 종료로 반환되지 않은 예약은 만료되면 풀린다.
- 인스턴스 간 동일한 TiDB 행을 트랜잭션으로 잠근다. 로그인 과정에서 프로세스당 최대 1분에 한 번, 만료된 레코드를 최대 200건씩 정리한다. 로그인 트래픽이 없으면 다음 요청에서 정리한다.
- Pages는 Cloudflare가 지정한 `CF-Connecting-IP`만 읽고 사용자 요청의 다른 IP 헤더를 전달하지 않는다. Render는 서버 간 토큰 검증 후에만 IP 값을 받는다. Pages 앞에 자체 Worker를 추가할 경우 신뢰 경계를 다시 검토한다.

[Cloudflare 클라이언트 IP 헤더](https://developers.cloudflare.com/fundamentals/reference/http-headers/#cf-connecting-ip)

## 운영 권한으로 검증

`.env.tidb-test`에 `medilingo_render` 연결 정보를 두고 백엔드 루트에서 실행한다.

```powershell
go test -tags tidb_integration -run '^TestTiDBLoginAttempts$' -count=1 -v ./router
```

테스트는 격리된 테스트 키를 사용해 올바른 비밀번호, 잘못된 비밀번호의 동시 요청 10건, 별도 프로세스의 제한 유지, 만료 후 재시도를 확인한다. 테스트가 만든 행만 정리한다.
