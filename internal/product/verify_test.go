package product_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-118/internal/brine"
	"github.com/wyw14/cry-118/internal/product"
)

func TestProductSwitchPropagatesBrineValveFailure(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	brineStore, err := brine.NewStore([]string{"train-3"}, now)
	if err != nil {
		t.Fatal(err)
	}
	brineDriver := brine.NewMemoryDriver()
	brineDriver.Fail("brine-train-3", errors.New("actuator jammed"))
	brineController := brine.NewValveController(brineStore, brineDriver, func() time.Time { return now })
	productDriver := product.NewMemoryValveDriver()
	productController, err := product.NewValveController([]string{"train-3"}, productDriver, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	coordinator := product.NewSwitchCoordinator(productController, brineController)
	result, err := coordinator.ToProduct("train-3")
	if err == nil || !errors.Is(err, errors.New("actuator jammed")) && result.Brine.Fault != "actuator jammed" {
		t.Fatalf("brine failure was not propagated: result=%+v err=%v", result, err)
	}
	productState, _ := productController.State("train-3")
	brineState, _ := brineStore.Get("train-3")
	if productState.Open || !brineState.Open {
		t.Fatalf("safe cleanup did not restore drain path: product=%+v brine=%+v", productState, brineState)
	}
}
