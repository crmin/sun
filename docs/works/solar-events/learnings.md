# Learnings

## TL;DR
- 초기 저장소에는 `spec.md`와 `go.mod`만 존재하며 패키지 구현은 비어 있음.
- 요구사항은 일 단위 태양 위치 계산, 타임존 보존, 예제 코드 제공까지 포함함.
- 태양 위치는 적경/적위를 기반으로 계산하고, 일일 이벤트와 임의 통과 시각은 수치 탐색으로 구하는 구조가 요구사항과 테스트를 모두 만족함.

## 2026-03-12
- 확인 내용: 초기 상태에서는 `README.md`가 없고 모듈명은 `github.com/crmin/sun`이었음.
- 확인 내용: 입력 타임존은 위경도와 독립적이어야 하며, 계산 기준 위치와 반환 타임존을 분리해야 함.
- 구현 내용: `DailyEvents`는 박명/일출/일몰이 없는 날짜를 `nil`로 표현하고, `Transit`과 `CrossingTime`은 같은 위치 계산 코어를 재사용함.
- 검증 결과: `just test --cover` 기준 루트 패키지 92.2%, `examples/basic` 81.0% coverage를 확인했고 `go build .`도 통과함.
- 재사용 키워드: solar-position, twilight, timezone-aware, transit, crossing-time
