# Decisions

## Current (Active)
- 공개 API는 `Calculator` 중심으로 구성 - 위치 고정 계산을 재사용하기 쉽고 예제 코드가 단순해짐.
- 박명/일출/일몰이 없는 경우는 에러 대신 `nil` 이벤트로 표현 - 극지방 날짜를 자연스럽게 다룰 수 있음.
- "timezone aware" 검증은 zero `time.Time` 거부로 보완 - Go 표준 `time.Time` 자체에는 naive 상태가 없기 때문.

## Change Log
### 2026-03-12
- Changed: `Calculator`, `DailyEvents`, `Position` 중심 API와 `nil` 이벤트 정책 채택.
- Reason: 명세 요구사항을 단순한 메소드 집합으로 제공하고, 박명 부재 날짜를 표현해야 하기 때문.

### 2026-03-12
- Changed: zero `time.Time`을 잘못된 시간 입력으로 취급하는 방침 채택.
- Reason: Go에서는 naive `time.Time`을 직접 표현할 수 없어 명세의 timezone-aware 요구를 실질적으로 검증 가능한 형태로 반영해야 하기 때문.
