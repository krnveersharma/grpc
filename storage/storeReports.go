package storage

import (
	"sync"

	"github.com/krnveersharma/grpc/logger"
)

type ReportStore struct {
	mtx    sync.RWMutex
	store  map[string][]string
	logger *logger.Logger
}

func NewReportStore(logger *logger.Logger) *ReportStore {
	return &ReportStore{
		store:  make(map[string][]string),
		logger: logger,
	}
}

func (r *ReportStore) Save(userId, reportId string) {
	r.mtx.Lock()
	defer r.mtx.Unlock()
	r.store[userId] = append(r.store[userId], reportId)
}

func (r *ReportStore) Get(userId string) []string {
	r.mtx.RLock()
	defer r.mtx.RUnlock()
	return r.store[userId]
}
