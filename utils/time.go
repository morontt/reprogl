package utils

import "time"

type MicroTime time.Time

func RuMonthName(m time.Month, genitive bool) (res string) {
	months := []string{
		"Янв",
		"Февр",
		"Март",
		"Апр",
		"Май",
		"Июнь",
		"Июль",
		"Авг",
		"Сент",
		"Окт",
		"Нояб",
		"Дек",
	}

	if genitive {
		months[2] = "Марта"
		months[4] = "Мая"
		months[5] = "Июня"
		months[6] = "Июля"
	}

	return months[int(m)-1]
}

func (mt MicroTime) MarshalText() ([]byte, error) {
	t := time.Time(mt)

	return []byte(t.Format("2006-01-02T15:04:05.999999Z07:00")), nil
}
