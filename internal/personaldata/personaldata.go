package personaldata

import (
	"errors"
	"fmt"
)

var (
	ErrWrongInputData     = errors.New("wrong input data")
	ErrValLessOrEqualZero = errors.New("the value is less or equal to zero")
	ErrWrongTrainingType  = errors.New("неизвестный тип тренировки") // unknown type of training
)

type Personal struct {
	Name   string  // Имя
	Weight float64 // Вес
	Height float64 // Рост
}

func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
