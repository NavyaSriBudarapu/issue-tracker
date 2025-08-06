package gcachemocks

import "github.com/stretchr/testify/mock"

// usermocks/mock_gcache.go
type MockGCache struct {
	mock.Mock
}

func (m *MockGCache) Set(key, value interface{}) error {
	args := m.Called(key, value)
	return args.Error(0)
}

func (m *MockGCache) Get(key interface{}) (interface{}, error) {
	args := m.Called(key)
	return args.Get(0), args.Error(1)
}

func (m *MockGCache) Remove(key interface{}) bool {
	args := m.Called(key)
	return args.Bool(0)
}
