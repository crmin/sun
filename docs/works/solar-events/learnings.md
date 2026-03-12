# Learnings

## TL;DR
- 초기 저장소에는 `spec.md`와 `go.mod`만 존재하며 패키지 구현은 비어 있음.
- 요구사항은 일 단위 태양 위치 계산, 타임존 보존, 예제 코드 제공까지 포함함.
- 태양 위치는 적경/적위를 기반으로 계산하고, 일일 이벤트와 임의 통과 시각은 수치 탐색으로 구하는 구조가 요구사항과 테스트를 모두 만족함.

## 2026-03-12
- 확인 내용: 초기 상태에서는 `README.md`가 없고 모듈명은 `github.com/crmin/sun`이었음.
- 확인 내용: 입력 타임존은 위경도와 독립적이어야 하며, 계산 기준 위치와 반환 타임존을 분리해야 함.
- 구현 내용: `DailyEvents`는 박명/일출/일몰이 없는 날짜를 `nil`로 표현하고, `Transit`과 `CrossingTime`은 같은 위치 계산 코어를 재사용함.
- 구현 내용: 예제는 `Asia/Seoul` 기준 2026-03-12와 `lat=37.539401`, `lon=127.123682`를 사용하도록 맞췄고, 모든 공개 메소드를 한 번씩 호출하도록 확장함.
- 구현 내용: 연 단위 탐색은 입력 날짜의 연도 전체를 순회하면서 날짜별 `CrossingTime`을 재사용해 모든 일치 시각을 수집함.
- 구현 내용: `examples/annual-crossings`는 `lat`, `lon`, `date(YYYY-MM-DD)`, `alt`, `az`를 받는 CLI로 추가했고, `Asia/Seoul` 기준으로 날짜를 해석해 연간 일치 시각 목록을 출력함.
- 확인 내용: 사용자 제공 좌표 표기 `lat=127.123682`, `lon=37.539401`는 위도 범위를 벗어나므로 실제 예제에는 위경도를 교정해 반영함.
- 검증 결과: `just test --cover` 기준 루트 패키지 91.1%, `examples/annual-crossings` 80.0%, `examples/basic` 84.8% coverage를 확인했고 `go build ./...`도 통과함.
- 재사용 키워드: solar-position, twilight, timezone-aware, transit, crossing-time
