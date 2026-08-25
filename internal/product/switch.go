package product

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-118/internal/brine"
)

type SwitchResult struct {
	Product ValveState  `json:"product"`
	Brine   brine.State `json:"brine"`
	Safe    bool        `json:"safe"`
}

type SwitchCoordinator struct {
	product *ValveController
	brine   *brine.ValveController
}

func NewSwitchCoordinator(product *ValveController, brineController *brine.ValveController) *SwitchCoordinator {
	return &SwitchCoordinator{product: product, brine: brineController}
}

func (c *SwitchCoordinator) ToProduct(trainID string) (SwitchResult, error) {
	var result SwitchResult
	var productErr error
	var brineErr error
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		result.Product, productErr = c.product.Set(trainID, true)
	}()
	go func() {
		defer wait.Done()
		result.Brine, brineErr = c.brine.Set(trainID, false)
	}()
	wait.Wait()
	combined := errors.Join(productErr, brineErr)
	if combined != nil {
		_, productCloseErr := c.product.Set(trainID, false)
		_, brineOpenErr := c.brine.SafeOpen(trainID)
		return result, errors.Join(combined, productCloseErr, brineOpenErr)
	}
	result.Safe = result.Product.Open && !result.Brine.Open
	if !result.Safe {
		_, productCloseErr := c.product.Set(trainID, false)
		_, brineOpenErr := c.brine.SafeOpen(trainID)
		return result, errors.Join(errors.New("valves did not reach product position"), productCloseErr, brineOpenErr)
	}
	return result, nil
}

func (c *SwitchCoordinator) ToDrain(trainID string) (SwitchResult, error) {
	productState, productErr := c.product.Set(trainID, false)
	brineState, brineErr := c.brine.SafeOpen(trainID)
	result := SwitchResult{Product: productState, Brine: brineState, Safe: !productState.Open && brineState.Open}
	return result, errors.Join(productErr, brineErr)
}
