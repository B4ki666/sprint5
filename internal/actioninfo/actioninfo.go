package actioninfo

import (
	"fmt"
	"log"
)

// DataParser включает в себя два метода, Parse для обработки строк и метод ActionInfo для вывода результата на экран.
type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// Функция Info предназначена для обработки набора строк с использованием интерфейса DataParser.
// Обрабатывает строки методом Parse, если ошибок не возникает, выполняет метод ActionInfo, выводя результат на экран.
// Если возникают ошибки на любом из этапов, они регистрируются и функция переходит к следующей строке.
func Info(dataset []string, dp DataParser) {
	for _, value := range dataset {
		err := dp.Parse(value)
		if err != nil {
			log.Println(err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(result)
	}
}
