# MediLingo TiDB Cloud Starter 이전

## 1. 대상 DB와 연결 준비

1. TiDB Cloud에서 **MySQL-compatible Starter → Free Instance**를 선택하고 **Spending Limit을 $0**으로 유지한다. Render 서비스의 **Connect → Outbound**에 표시되는 CIDR을 TiDB Public Endpoint 방화벽에 등록한다. 초기 이전 작업에 사용하는 PC의 IP도 작업 중에만 허용한다.
2. TiDB의 **Connect**에서 호스트, 포트, 접두사를 포함한 사용자명, TLS 연결 명령을 복사한다. Windows의 MySQL CLI에서는 콘솔에서 안내하는 CA를 지정하고 `--ssl-mode=VERIFY_IDENTITY`로 접속한다. 비밀번호는 명령줄에 넣지 않고 프롬프트에서 입력한다.
3. 관리 계정으로 비어 있는 대상 DB를 선택하고 아래 값을 확인한다.

   ```sql
   SELECT DATABASE(), VERSION();
   SHOW TABLES;
   SHOW SESSION STATUS LIKE 'Ssl_cipher';
   SHOW COLLATION LIKE 'utf8mb4_0900_ai_ci';
   SHOW GLOBAL VARIABLES LIKE 'tidb_enable_check_constraint';
   SHOW GLOBAL VARIABLES LIKE 'tidb_enable_foreign_key';
   SHOW SESSION VARIABLES LIKE 'foreign_key_checks';
   ```

   TLS 암호 값이 비어 있지 않아야 한다. 정렬 규칙이 조회되고 외래 키 관련 설정은 ON이어야 한다. CHECK 설정이 OFF이면 대상 인스턴스 관리 계정으로 `SET GLOBAL tidb_enable_check_constraint = ON;`을 실행하고 새 세션에서 ON을 확인한다. 서비스 권한이나 버전 제약으로 설정하거나 검증할 수 없으면 이전을 중단한다.

[Starter 생성](https://docs.pingcap.com/tidbcloud/create-tidb-cluster-serverless/?plan=starter) · [TiDB TLS](https://docs.pingcap.com/tidbcloud/secure-connections-to-serverless-clusters/) · [CHECK 설정](https://docs.pingcap.com/tidb/stable/system-variables/#tidb_enable_check_constraint)

## 2. 스키마와 기본 디자인 등록

백엔드 저장소 루트에서 MySQL CLI를 연 경우 아래 명령을 실행한다. 실행 중 오류가 나면 중단하고 이미 생성된 객체를 확인한다. 이 SQL은 빈 DB에 한 번 실행하도록 작성했다.

```sql
SOURCE sql/tidb_schema.sql;
SHOW CREATE TABLE card_templates;
SHOW CREATE TABLE card_details;
SHOW CREATE TABLE card_translations;
SELECT template_id, template_name, template_key, active_yn, reg_at, mod_at
FROM card_templates ORDER BY template_id;
```

신규 DB의 기본 디자인은 `1 / shelf-teal`, `2 / shelf-coral`, `3 / shelf-navy`, `4 / shelf-pink`, `5 / shelf-orange`이며 모두 활성 상태다. 앞 세 디자인의 등록 시각은 `1795691455`이고, 분홍·주황 헤더형은 등록 시점의 시간을 사용한다. 기존 DB에서는 `seed_shelf_templates.sql`로 누락된 디자인을 추가하며 ID는 달라질 수 있다. 두 CHECK와 두 외래 키가 정의에 남아 있는지 확인한다. 테스트 대상으로 범위를 제한해 잘못된 활성 값이나 언어 코드, 존재하지 않는 부모 ID의 입력이 거부되는지도 검증한다.

새 카드의 `reg_at`과 카드 수정 시 `mod_at`은 Go Repository에서 Unix 초로 기록한다. 템플릿 등록을 SQL로 수행하면 `reg_at`을 직접 지정하고, 수정할 때는 같은 UPDATE에서 `mod_at = UNIX_TIMESTAMP()`를 설정한다. 기존 MariaDB에 있는 시각 기본값과 트리거는 그대로 사용 가능하다.

## 3. 기존 저장 카드가 있을 때

애플리케이션 쓰기를 잠시 멈춘 뒤 MariaDB에서 일관된 스냅샷을 내보낸다. 테이블 생성문과 트리거를 제외한 명시적 컬럼 목록의 INSERT만 추출한다. 우선 원본 템플릿의 ID·키·데이터를 비교한다. 기본 3종 외에 참조되는 템플릿이 있으면 원래 ID로 먼저 등록하고, ID나 키가 충돌하면 대상에 데이터를 쓰기 전에 해결한다.

MariaDB 도구의 데이터 전용 덤프 예시다. 실제 설정의 호스트·사용자·DB 이름을 넣고 비밀번호는 프롬프트에서 입력한다.

```powershell
mariadb-dump.exe --host=LOCAL_HOST --port=LOCAL_PORT --user=LOCAL_USER --password --single-transaction --skip-lock-tables --no-create-info --skip-triggers --skip-add-locks --skip-disable-keys --complete-insert --default-character-set=utf8mb4 --result-file=cards-data.sql LOCAL_DB card_details card_translations
```

덤프에 포함된 세션 설정·버전 주석·외래 키 검사 비활성화 구문은 적용 대상에서 제외하고 INSERT만 검토한다. 대상에서 외래 키 검사를 켠 상태로 `card_details` → `card_translations` 순서로 가져온다. 원본과 대상의 테이블별 행 수, ID, 언어 코드, `reg_at`과 `mod_at`을 비교한다. 내보낸 파일은 Git에 추가하지 않는다.

## 4. Render 환경변수

| 변수 | 값 |
| --- | --- |
| `DB_MODE` | Render에서는 `tidb`. 기존 로컬은 생략하거나 `mariadb`. |
| `DB_HOST`, `DB_PORT` | TiDB Connect 화면의 호스트와 포트. |
| `DB_USER`, `DB_PASSWORD` | 접두사를 포함한 TiDB 사용자명과 비밀번호. 앱에는 템플릿 조회와 카드·번역 CRUD에 필요한 권한만 부여한다. |
| `DB_NAME` | 스키마를 적용한 대상 DB 이름. |
| `PORT` | Render가 자동 설정한다. 서버는 `0.0.0.0:$PORT`에 바인딩한다. 로컬에서는 기존 `HTTP_ADDR`을 계속 사용할 수 있다. |

TiDB 모드는 Go 시스템 신뢰 저장소로 서버 인증서와 호스트명을 검증한다. Render에서 별도 컨테이너를 쓴다면 루트 CA가 설치되어 있어야 한다. TiDB 연결 풀은 서버 프로세스당 최대 8개, 유휴 최대 2개로 시작한다. Cloudflare Pages는 기존대로 백엔드 API 주소를 사용한다.

[Render 포트 설정](https://render.com/docs/web-services#port-binding) · [Render 아웃바운드 IP](https://render.com/docs/outbound-ip-addresses)

## 5. 전환 전 확인

로컬 Go 통합 테스트는 백엔드 루트의 `.env.tidb-test`만 읽는다. 파일에 TiDB Cloud Connect 또는 DBeaver의 호스트, 포트, 접두사를 포함한 사용자명과 DB 비밀번호를 넣는다. `DB_MODE=tidb`와 `DB_NAME=medilingo`를 확인한다. 파일은 Git에서 무시되며 기존 `.env`는 건드리지 않는다.

```powershell
go test -tags tidb_integration -run '^TestTiDBIntegration$' -count=1 -v .
```

테스트는 Go 연결에서 TLS를 검증하고 기존 API 핸들러를 메모리에서 실행한다. 대상 TiDB에 임시 카드 4건을 등록하고, 각 테스트 카드만 삭제한다. 제약 조건 검사 SQL은 롤백한다. 테스트가 중단된 경우 출력된 임시 카드 이름으로 남은 행이 있는지 확인할 수 있다.

- 두 개의 별도 DB 세션에서 같은 DB를 선택하고 `SELECT GET_LOCK(SHA2(CONCAT(DATABASE(), ':medilingo-cards'), 256), 5);`를 실행한다. 첫 세션이 `1`을 반환한 상태에서 두 번째 세션은 제한 시간 후 `0`을 반환해야 한다. 첫 세션에서 `SELECT RELEASE_LOCK(SHA2(CONCAT(DATABASE(), ':medilingo-cards'), 256));`으로 해제한 뒤 두 번째 세션에서 다시 획득하고 해제한다.
- 카드 저장·수정·삭제는 같은 DB 세션에서 공통 잠금을 획득한 뒤 트랜잭션을 시작한다. 기존 `MAX(translation_id) + 1`은 이 잠금을 거치는 쓰기끼리 직렬화된다. 가져오기나 직접 SQL 쓰기는 같은 잠금을 자동으로 쓰지 않으므로 앱이 쓰지 않는 시간에 실행한다. 잠금 대기 5초 초과, 잠금 해제 실패, signed INT 상한은 현재 방식의 운영상 한계다.
- 대상 DB에서 카드 동시 생성·수정·삭제, 실패 시 카드와 번역의 동시 롤백, 수정 시각, 한글 검색 및 기본 디자인 3종의 API·화면 표시를 확인한다. 새 카드의 생성 시각은 숫자형 Unix 초이고 `mod_at`은 수정 전까지 비어 있어야 한다.
- 운영 전환 전에 TiDB의 **Usage this month**에서 RU와 저장소 여유를 확인한다. 무료 한도에 도달하면 새 연결이 거부되고 기존 연결도 제한될 수 있다.
