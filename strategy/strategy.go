package strategy

import (
	"errors"
)

type IShippingStrategy interface {
	CalculateShippingCost(weight, distace float64) (float64, error)
}

type (
	StandartShippingStrategy     struct{}
	ExpressShippingStrategy      struct{}
	InternationalShippinStrategy struct{}
	NightShippingStrategy        struct{}
)

func (s StandartShippingStrategy) CalculateShippingCost(weight, distace float64) (float64, error) {
	if weight < 0 || distace < 0 {
		return 0, errors.New("Weight and distace must be not negative")
	}
	return weight*15 + distace*5, nil
}

func (e ExpressShippingStrategy) CalculateShippingCost(weight, distace float64) (float64, error) {
	if weight < 0 || distace < 0 {
		return 0, errors.New("Weight and distace must be not negative")
	}
	return weight*22.5 + distace*10 + 10_000, nil
}

func (i InternationalShippinStrategy) CalculateShippingCost(weight, distace float64) (float64, error) {
	if weight < 0 || distace < 0 {
		return 0, errors.New("Weight and distace must be not negative")
	}
	return weight*30 + distace*50 + 20_000, nil
}

func (n NightShippingStrategy) CalculateShippingCost(weight, distace float64) (float64, error) {
	if weight < 0 || distace < 0 {
		return 0, errors.New("Weight and distace must be not negative")
	}
	return weight*19 + distace*7.5 + 5_000, nil
}
