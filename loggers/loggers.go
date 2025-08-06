package loggers

import (
	"sync"

	"go.uber.org/zap"
)

var (
	Logger *zap.Logger
	once   sync.Once
)

func Init() error {
	var err error
	once.Do(func() {
		Logger, err = zap.NewProduction()
		
	})
	if err != nil {
		return err
	}
	return nil

}
