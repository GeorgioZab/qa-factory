package memory_test

import (
	"testing"

	"github.com/GeorgioZab/qa-factory/backend/internal/devdata"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/memory"
	"github.com/GeorgioZab/qa-factory/backend/internal/storage/storagetest"
)

func TestContract(t *testing.T) {
	storagetest.Run(t, func(*testing.T) storagetest.Store { return memory.New(devdata.Runs, devdata.Findings) })
}
