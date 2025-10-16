package contex

import (
	"errors"

	"lab06/strategy"
)

type DeliveryContext struct {
	strategy strategy.IShippingStrategy
}

func (d *DeliveryContext) SetShippingStrategy(s strategy.IShippingStrategy) {
	d.strategy = s
}

func (d *DeliveryContext) CalculateCost(weight, distance float64) (float64, error) {
	if d.strategy == nil {
		return 0, errors.New("strategy delivery not set")
	}
	return d.strategy.CalculateShippingCost(weight, distance)
}
