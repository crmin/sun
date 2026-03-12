# sun

`sun`은 위도, 경도, 날짜를 기준으로 태양의 고도와 방위각, 박명/일출/일몰 시각을 계산하는 Go 패키지다.

## 제공 기능
- 날짜별 시민박명, 항해박명, 천문박명의 시작/종료 시각 계산
- 날짜별 일출(`고도 = 0`)과 일몰 시각 계산
- 날짜별 태양 남중 시각과 그때의 고도/방위각 계산
- 특정 날짜에 태양이 임의의 고도와 방위각을 지나는 시각 계산

## 사용 예시

```go
package main

import (
	"fmt"
	"time"

	"github.com/crmin/sun"
)

func main() {
	calc, err := sun.NewCalculator(37.5665, 126.9780)
	if err != nil {
		panic(err)
	}

	date := time.Date(2026, time.March, 20, 0, 0, 0, 0, time.UTC)

	events, err := calc.DailyEvents(date)
	if err != nil {
		panic(err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		panic(err)
	}

	fmt.Println("sunrise:", events.Sunrise)
	fmt.Println("sunset:", events.Sunset)
	fmt.Println("transit:", transit.Time, transit.Altitude, transit.Azimuth)
}
```

실행 가능한 예제는 [examples/basic/main.go](/Users/crmin/workspace/crmin/pkg/sun/examples/basic/main.go)에 있다.

## 입력 시간대
- 계산은 항상 `Calculator`의 위도/경도 기준으로 수행된다.
- 반환 시각은 입력 `time.Time`의 타임존을 유지한다.
- Go의 `time.Time`은 naive 값을 직접 표현하지 못하므로, 이 패키지는 zero `time.Time`을 잘못된 시간 입력으로 간주한다.
