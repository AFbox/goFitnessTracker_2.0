package personaldata

import "fmt"

// Литерал сообщения
const (
	messageTemplate = "" +
		"Имя: %s\n" +
		"Вес: %.2f кг.\n" +
		"Рост: %.2f м.\n"
)

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	fmt.Printf(messageTemplate,
		p.Name,
		p.Weight,
		p.Height,
	)
}
