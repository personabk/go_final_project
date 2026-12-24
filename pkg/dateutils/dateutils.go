package dateutils

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const layout = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// парсим в часовом поясе now, чтобы сравнение было честным
	date, err := time.ParseInLocation(layout, dstart, now.Location())
	if err != nil {
		return "", errors.New("некорректный формат начальной даты")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("правило повторения не указано")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("неверный формат правила: ожидается d <число>")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("интервал d должен быть числом от 1 до 400")
		}
		// следующий шаг всегда минимум на один интервал от даты задачи
		date = date.AddDate(0, 0, days)
		// а если результат всё ещё не позже now — шагаем дальше
		for !date.After(now) {
			date = date.AddDate(0, 0, days)
		}
	case "y":
		date = date.AddDate(1, 0, 0)
		for !date.After(now) {
			date = date.AddDate(1, 0, 0)
		}
	default:
		return "", errors.New("неподдерживаемый формат правила повторения")
	}

	return date.Format(layout), nil
}
