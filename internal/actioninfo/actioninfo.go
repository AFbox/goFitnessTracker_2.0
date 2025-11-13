package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Принимаем слайс строк с данными о прогулках и тенеровках
// И для каждого релализуем метод Parse() и ActionInfo()
func Info(dataset []string, dp DataParser) {

	for _, data := range dataset {

		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}

		str, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Println(str)

	}
}
