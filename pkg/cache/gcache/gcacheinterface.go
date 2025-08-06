package gcacheinterface

type GCache interface {
	Set(key, value interface{}) error
	Get(key interface{}) (interface{}, error)
	Remove(key interface{}) bool
}
