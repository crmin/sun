# sun

`sun`은 위도, 경도, 날짜를 기준으로 태양의 고도와 방위각, 박명/일출/일몰 시각을 계산하는 Go 패키지다.

## 제공 기능
- 날짜별 시민박명, 항해박명, 천문박명의 시작/종료 시각 계산
- 날짜별 일출(`고도 = 0`)과 일몰 시각 계산
- 날짜별 태양 남중 시각과 그때의 고도/방위각 계산
- 특정 날짜에 태양이 임의의 고도와 방위각을 지나는 시각 계산
- 특정 날짜가 속한 연도 안에서 태양이 임의의 고도와 방위각을 지나는 모든 시각 계산

## 사용 예시

```go
package main

import (
	"fmt"
	"time"

	"github.com/crmin/sun"
)

func main() {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		panic(err)
	}

	calc, err := sun.NewCalculator(37.539401, 127.123682)
	if err != nil {
		panic(err)
	}

	date := time.Date(2026, time.March, 12, 0, 0, 0, 0, loc)

	events, err := calc.DailyEvents(date)
	if err != nil {
		panic(err)
	}

	transit, err := calc.Transit(date)
	if err != nil {
		panic(err)
	}

	position, err := calc.PositionAt(time.Date(2026, time.March, 12, 9, 0, 0, 0, loc))
	if err != nil {
		panic(err)
	}

	crossing, err := calc.CrossingTime(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		panic(err)
	}

	crossings, err := calc.CrossingTimesInYear(date, transit.Altitude, transit.Azimuth)
	if err != nil {
		panic(err)
	}

	fmt.Println("sunrise:", events.Sunrise)
	fmt.Println("transit:", transit.Time, transit.Altitude, transit.Azimuth)
	fmt.Println("position:", position.Time, position.Altitude, position.Azimuth)
	fmt.Println("crossing:", crossing)
	fmt.Println("annual crossings:", len(crossings))
	fmt.Println("sunset:", events.Sunset)
}
```

실행 가능한 종합 예제는 [examples/basic/main.go](/Users/crmin/workspace/crmin/pkg/sun/examples/basic/main.go)에 있다. 이 예제는 `NewCalculator`, `DailyEvents`, `Transit`, `PositionAt`, `CrossingTime`, `CrossingTimesInYear`를 모두 사용한다.

연간 동일 고도·방위각 시각 조회 전용 CLI 예제는 [examples/annual-crossings/main.go](/Users/crmin/workspace/crmin/pkg/sun/examples/annual-crossings/main.go)에 있다.

```bash
go run ./examples/annual-crossings 37.539401 127.123682 2026-03-12 45.5 180
```

이 CLI는 `date`를 `Asia/Seoul` 기준 `YYYY-MM-DD`로 해석하고, 해당 연도 안에서 태양이 지정한 `alt`, `az`를 지나는 모든 시각을 출력한다.

좌표 입력 예시에 `lat=127.123682`, `lon=37.539401`처럼 위도/경도가 뒤바뀌면 위도 범위를 벗어나므로, 문서와 예제는 한국 위치에 맞는 `lat=37.539401`, `lon=127.123682`를 사용한다.

## 입력 시간대
- 계산은 항상 `Calculator`의 위도/경도 기준으로 수행된다.
- 반환 시각은 입력 `time.Time`의 타임존을 유지한다.
- Go의 `time.Time`은 naive 값을 직접 표현하지 못하므로, 이 패키지는 zero `time.Time`을 잘못된 시간 입력으로 간주한다.
