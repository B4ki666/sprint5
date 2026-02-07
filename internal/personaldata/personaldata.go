package personaldata

import "fmt"

// Personal представляет информацию о пользователе фитнес-трекера
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Метод Print печатает имя, вес и рост пользователя.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
