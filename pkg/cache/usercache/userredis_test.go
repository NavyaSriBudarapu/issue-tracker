package usercache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	userpb "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"
	"github.com/go-redis/redismock/v9" // Mock Redis client provider
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetUser(t *testing.T) {
	ctx := context.Background()

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}
	ttl := 24 * time.Hour
	tests := []struct {
		name      string
		user      *userpb.User
		mocksetup func(mock redismock.ClientMock, user *userpb.User)
		wantErr   bool
	}{
		{
			name: "user set success",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				data, _ := json.Marshal(user)
				mock.ExpectSet(key, data, ttl).SetVal("OK")
			},
			wantErr: false,
		},
		{
			name: "user set failure",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				data, _ := json.Marshal(user)
				mock.ExpectSet(key, data, ttl).SetErr(fmt.Errorf("redis set failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewUserRedisCache(db)

			tt.mocksetup(mock, tt.user)
			err := cache.SetUser(ctx, tt.user)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())

		})
	}
}

func TestGetUserByID(t *testing.T) {
	ctx := context.Background()

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}
	tests := []struct {
		name      string
		user      *userpb.User
		mocksetup func(mock redismock.ClientMock, user *userpb.User)
		wantErr   bool
	}{
		{
			name: "user get success",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				data, _ := json.Marshal(user)
				mock.ExpectGet(key).SetVal(string(data))
			},
			wantErr: false,
		},
		{
			name: "user get failure",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				mock.ExpectGet(key).SetErr(fmt.Errorf("redis get failed"))
			},
			wantErr: true,
		},
		{
			name: "user get unmarshal failure",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				mock.ExpectGet(key).SetVal("this is not valid json")
			},
			wantErr: true,
		},
		{
			name: "redis nil",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + user.UserId
				mock.ExpectGet(key).RedisNil()
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewUserRedisCache(db)

			tt.mocksetup(mock, tt.user)
			result, err := cache.GetUserByID(ctx, tt.user.UserId)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if result != nil {
					assert.Equal(t, tt.user.UserId, result.UserId)
					assert.Equal(t, tt.user.EmailAddress, result.EmailAddress)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeleteUser(t *testing.T) {
	ctx := context.Background()

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}

	tests := []struct {
		name      string
		user      *userpb.User
		mocksetup func(mock redismock.ClientMock, user *userpb.User)
		wantErr   bool
	}{
		{
			name: "delete success",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + userObj.UserId
				mock.ExpectDel(key).SetVal(1)
			},
			wantErr: false,
		},
		{
			name: "delete failed",
			user: userObj,
			mocksetup: func(mock redismock.ClientMock, user *userpb.User) {
				key := userCacheKeyPrefix + userObj.UserId
				mock.ExpectDel(key).SetErr(fmt.Errorf("failed to delete"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			cache := NewUserRedisCache(db)
			tt.mocksetup(mock, tt.user)

			err := cache.DeleteUser(ctx, tt.user.UserId)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestSetUser_Success(t *testing.T) {
	ctx := context.Background()

	db, mock := redismock.NewClientMock()

	cache := NewUserRedisCache(db)

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya sri",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}

	key := "user:" + userObj.UserId

	data, _ := json.Marshal(userObj)

	mock.ExpectSet(key, data, 24*time.Hour).SetVal("OK")
	err := cache.SetUser(ctx, userObj)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByID_Success(t *testing.T) {
	ctx := context.Background()
	db, mock := redismock.NewClientMock()
	cache := NewUserRedisCache(db)

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}
	key := "user:" + userObj.UserId

	jsonData, err := json.Marshal(userObj)
	require.NoError(t, err) //fails here if the marshaling fails

	mock.ExpectGet(key).SetVal(string(jsonData))

	result, err := cache.GetUserByID(ctx, userObj.UserId)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, userObj.UserId, result.UserId)
	assert.Equal(t, userObj.EmailAddress, result.EmailAddress)
	assert.NoError(t, mock.ExpectationsWereMet())

}

func TestDeleteUser_Success(t *testing.T) {
	ctx := context.Background()

	db, mock := redismock.NewClientMock()
	cache := NewUserRedisCache(db)

	userObj := &userpb.User{
		UserId:       "u123",
		FirstName:    "navya",
		LastName:     "budarapu",
		EmailAddress: "navya@gmail.com",
	}
	key := "user:" + userObj.UserId

	// jsonData , _ := json.Marshal(userObj)

	mock.ExpectDel(key).SetVal(1)

	err := cache.DeleteUser(ctx, userObj.UserId)
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())

}
