package system

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wyw14/cry-118/internal/brine"
	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/flush"
	"github.com/wyw14/cry-118/internal/intake"
	"github.com/wyw14/cry-118/internal/interlock"
	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/pretreat"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
	"github.com/wyw14/cry-118/internal/quality"
	"github.com/wyw14/cry-118/internal/train"
)

type Config struct {
	DataRoot         string
	TrainIDs         []string
	FilterIDs        []string
	IntakeCapacity   float64
	ManifoldCapacity int
}

type Application struct {
	Config         Config
	Journal        *journal.FileStore
	Snapshots      *journal.SnapshotStore
	Commands       *journal.CommandLedger
	Intake         *intake.Service
	Pretreatment   *pretreat.BackwashService
	Quality        *quality.Receiver
	Rinses         *quality.RinseRegistry
	Membranes      *membrane.Registry
	Isolations     *membrane.IsolationStore
	Fouling        *membrane.FoulingMonitor
	Pumps          *pump.Controller
	PumpStates     *pump.StateStore
	PumpRecovery   *pump.Recovery
	Energy         *energy.Controller
	EnergyStates   *energy.StateStore
	EnergyListener *energy.Listener
	Handovers      *energy.HandoverCoordinator
	Brine          *brine.ValveController
	BrineStates    *brine.Store
	Product        *product.ValveController
	Permits        *product.PermitStore
	Manifold       *product.Manifold
	Switches       *product.SwitchCoordinator
	Flushes        *flush.Coordinator
	Soaks          *flush.SoakManager
	Trains         *train.Coordinator
	Interlocks     *interlock.Service
	clock          func() time.Time
}

func Open(config Config, clock func() time.Time) (*Application, error) {
	if clock == nil {
		clock = time.Now
	}
	if config.DataRoot == "" || len(config.TrainIDs) == 0 || len(config.FilterIDs) == 0 {
		return nil, errors.New("data root, trains and filters are required")
	}
	if err := os.MkdirAll(config.DataRoot, 0o755); err != nil {
		return nil, err
	}
	app := &Application{Config: config, clock: clock}
	var err error
	app.Journal, err = journal.OpenFileStore(filepath.Join(config.DataRoot, "journal"))
	if err != nil {
		return nil, err
	}
	app.Snapshots, err = journal.NewSnapshotStore(filepath.Join(config.DataRoot, "journal"))
	if err != nil {
		return nil, err
	}
	app.Commands = journal.NewCommandLedger(app.Journal, clock)
	pool, err := intake.NewCapacityPool(config.IntakeCapacity)
	if err != nil {
		return nil, err
	}
	app.Intake = intake.NewService(pool, clock)
	filterBank, err := pretreat.NewFilterBank(config.FilterIDs, clock)
	if err != nil {
		return nil, err
	}
	app.Pretreatment = pretreat.NewBackwashService(filterBank, pretreat.NewProofStore(clock))
	app.Quality = quality.NewReceiver(clock)
	app.Rinses = quality.NewRinseRegistry()
	app.Membranes, err = membrane.NewRegistry(config.TrainIDs, clock())
	if err != nil {
		return nil, err
	}
	app.Isolations = membrane.NewIsolationStore()
	app.Fouling, err = membrane.NewFoulingMonitor(membrane.FoulingPolicy{WarningDifferential: 1.8, IsolationDifferential: 2.5, MinimumSamples: 3}, clock)
	if err != nil {
		return nil, err
	}
	pumpIDs := prefixed(config.TrainIDs, "hp-")
	energyIDs := prefixed(config.TrainIDs, "px-")
	app.PumpStates, err = pump.NewStateStore(pumpIDs, clock())
	if err != nil {
		return nil, err
	}
	app.Pumps = pump.NewController(app.PumpStates, clock)
	app.PumpRecovery = pump.NewRecovery(app.PumpStates)
	app.EnergyStates, err = energy.NewStateStore(energyIDs, clock())
	if err != nil {
		return nil, err
	}
	app.Energy = energy.NewController(app.EnergyStates, app.Commands, clock)
	app.Handovers = energy.NewHandoverCoordinator(app.Energy, clock)
	app.EnergyListener = energy.NewListener(app.EnergyStates, app.Pumps, clock)
	app.Pumps.BindEnergy(app.EnergyListener)
	app.BrineStates, err = brine.NewStore(config.TrainIDs, clock())
	if err != nil {
		return nil, err
	}
	app.Brine = brine.NewValveController(app.BrineStates, brine.NewMemoryDriver(), clock)
	app.Product, err = product.NewValveController(config.TrainIDs, product.NewMemoryValveDriver(), clock)
	if err != nil {
		return nil, err
	}
	app.Permits = product.NewPermitStore(clock)
	app.Manifold, err = product.NewManifold(config.ManifoldCapacity, clock)
	if err != nil {
		return nil, err
	}
	app.Switches = product.NewSwitchCoordinator(app.Product, app.Brine)
	app.Soaks = flush.NewSoakManager(clock)
	barrier, err := flush.NewCompletionBarrier(app.Rinses, 1000, clock)
	if err != nil {
		return nil, err
	}
	app.Flushes = flush.NewCoordinator(app.Soaks, barrier, clock)
	readiness := train.NewReadiness(app.Pretreatment, app.Isolations)
	admission := train.NewAdmission(app.Intake)
	starter := train.NewStarter(readiness, admission, app.Manifold, app.Pumps, clock)
	transitions := train.NewTransitions(app.Membranes, app.Permits, app.Manifold, clock)
	app.Trains, err = train.NewCoordinator(config.TrainIDs, starter, transitions, clock)
	if err != nil {
		return nil, err
	}
	facts := interlock.NewFactSource(app.Membranes, app.PumpStates, app.EnergyStates, app.BrineStates, app.Product, app.Intake, app.Isolations, clock)
	arbiter := interlock.NewArbiter(interlock.Policy{MaximumDifferential: 3, MaximumPressure: 80, MinimumEnergyEfficiency: 0.2}, clock)
	app.Interlocks = interlock.NewService(facts, arbiter)
	if err := app.initializeQuality(); err != nil {
		return nil, err
	}
	if err := app.restore(); err != nil {
		return nil, err
	}
	if err := app.PumpRecovery.Restore(app.PumpStates.States()); err != nil {
		return nil, err
	}
	for _, state := range app.PumpRecovery.States() {
		if _, err := app.PumpRecovery.SafeState(state.DeviceID); err != nil {
			return nil, err
		}
	}
	return app, nil
}

func prefixed(values []string, prefix string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, prefix+value)
	}
	return result
}

func (a *Application) initializeQuality() error {
	for _, trainID := range a.Config.TrainIDs {
		if err := a.Quality.Register(trainID, "conductivity", quality.WindowConfig{MinimumSamples: 3, MaximumSpread: 1, MaximumAge: 5 * time.Minute, Limit: 50}); err != nil {
			return err
		}
		if err := a.Quality.Register(trainID, "rinse_conductivity", quality.WindowConfig{MinimumSamples: 3, MaximumSpread: 2, MaximumAge: 5 * time.Minute, Limit: 100}); err != nil {
			return err
		}
	}
	return nil
}

func DefaultConfig(dataRoot string) Config {
	return Config{DataRoot: dataRoot, TrainIDs: []string{"train-1", "train-2", "train-3", "train-4", "train-5"}, FilterIDs: []string{"filter-1", "filter-2", "filter-3"}, IntakeCapacity: 5000, ManifoldCapacity: 3}
}

func (a *Application) Snapshot() model.SystemSnapshot {
	snapshot := model.NewSystemSnapshot(a.clock())
	for _, current := range a.Trains.Trains() {
		snapshot.Trains[current.ID] = current
	}
	for _, trainID := range a.Config.TrainIDs {
		snapshot.Isolations[trainID] = a.Isolations.Active(trainID)
		if state, ok := a.Soaks.State(trainID); ok {
			snapshot.Soaks[trainID] = state
		}
	}
	for _, command := range a.Commands.Commands() {
		snapshot.Commands[command.Key()] = command
	}
	return snapshot
}

func (a *Application) Close() error {
	return a.Snapshots.Save(a.Snapshot())
}
