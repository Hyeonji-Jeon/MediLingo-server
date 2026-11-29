# TiDB 월별 번역 사용량

기존 TiDB 인스턴스에서는 관리자 계정으로 `medilingo`를 선택하고 [테이블 생성 SQL](tidb_translation_monthly_usage.sql), [운영 계정 권한 SQL](tidb_translation_monthly_usage_grants.sql) 순서로 실행한다. 기존 운영 계정의 실제 접두사를 SQL 편집기에서 입력한다. 새 인스턴스의 전체 스키마와 신규 운영 계정 생성 SQL에도 포함되어 있다.

| 컬럼 | 타입 | 용도 |
| --- | --- | --- |
| `provider` | `VARCHAR(32)` | 사용량 유형. Google Basic NMT는 `google_basic_nmt`. |
| `usage_month` | `CHAR(7)` | 미국 태평양 시간 기준 `YYYY-MM`. |
| `reserved_chars` | `BIGINT UNSIGNED` | 해당 월의 누적 예약 문자 수. |
| `reg_at` | `BIGINT` | 행 생성 시각, Unix 초. |
| `mod_at` | `BIGINT` | 마지막 예약 시각, Unix 초. |

기본 키는 `(provider, usage_month)`다. 운영 계정에는 이 테이블의 SELECT, INSERT, UPDATE만 부여한다.

기본 한도는 450,000자이며 `GOOGLE_TRANSLATE_MONTHLY_LIMIT`로 1~450,000 사이에서 낮출 수 있다. 원문의 Unicode 코드 포인트 수에 영어·중국어 간체·일본어 세 언어를 곱하고, Google 호출 전에 DB 예약을 커밋한다. 실패나 타임아웃 때도 예약을 반환하지 않는다. 월 종료까지 45초 이하로 남아 월 경계를 넘을 수 있는 요청은 잠시 차단한다. DB 오류가 나면 요청을 차단한다.

월 중간에 전환할 때는 적용 전 사용량을 먼저 확인한다. 기존 파일과 같은 과금 범위의 Google 사용량을 대조해 중복 없이 안전한 시작값을 산정한다. 외부 사용량을 확인하기 어렵다면 다음 달에 전환한다. 기존 파일은 참고용으로 보존하며 자동으로 가져오지 않는다.

이 SQL은 번역 API를 활성화하지 않는다. 운영 활성화는 별도 승인 후 진행한다.
