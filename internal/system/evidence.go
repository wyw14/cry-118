package system

import (
	"time"

	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/model"
)

func journalRecordForEvidence(evidence model.Evidence, now time.Time) (journal.Record, error) {
	partition := "evidence"
	if evidence.TrainID != "" {
		partition = "train-" + evidence.TrainID
	}
	return journal.NewRecord(partition, "evidence.recorded", evidence.TrainID, evidence.CycleID, evidence, now)
}
