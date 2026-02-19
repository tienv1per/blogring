package services

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRedis(t *testing.T) (*redis.Client, *miniredis.Miniredis) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	return client, mr
}

func TestCacheService_SetAndGet(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	type testData struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	data := testData{Name: "Test", Age: 25}
	err := svc.Set(ctx, "test_key", data, 5*time.Minute)
	require.NoError(t, err)

	var result testData
	err = svc.Get(ctx, "test_key", &result)
	require.NoError(t, err)
	assert.Equal(t, "Test", result.Name)
	assert.Equal(t, 25, result.Age)
}

func TestCacheService_Get_NotFound(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	var result string
	err := svc.Get(ctx, "missing_key", &result)
	assert.Error(t, err)
}

func TestCacheService_Delete(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	_ = svc.Set(ctx, "delete_me", "value", 5*time.Minute)

	err := svc.Delete(ctx, "delete_me")
	require.NoError(t, err)

	var result string
	err = svc.Get(ctx, "delete_me", &result)
	assert.Error(t, err)
}

func TestCacheService_DeleteByPattern(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	_ = svc.Set(ctx, "post:1", "data1", 5*time.Minute)
	_ = svc.Set(ctx, "post:2", "data2", 5*time.Minute)
	_ = svc.Set(ctx, "other:1", "data3", 5*time.Minute)

	err := svc.DeleteByPattern(ctx, "post:*")
	require.NoError(t, err)

	var result string
	err = svc.Get(ctx, "post:1", &result)
	assert.Error(t, err)

	err = svc.Get(ctx, "post:2", &result)
	assert.Error(t, err)

	// other:1 should still exist
	err = svc.Get(ctx, "other:1", &result)
	require.NoError(t, err)
	assert.Equal(t, "data3", result)
}

func TestCacheService_Set_ComplexTypes(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	// Test with slice
	data := []string{"one", "two", "three"}
	err := svc.Set(ctx, "slice_key", data, 5*time.Minute)
	require.NoError(t, err)

	var result []string
	err = svc.Get(ctx, "slice_key", &result)
	require.NoError(t, err)
	assert.Equal(t, data, result)
}

func TestCacheService_Set_Map(t *testing.T) {
	client, _ := setupTestRedis(t)
	svc := NewCacheService(client)
	ctx := context.Background()

	data := map[string]int{"a": 1, "b": 2}
	err := svc.Set(ctx, "map_key", data, 5*time.Minute)
	require.NoError(t, err)

	var result map[string]int
	err = svc.Get(ctx, "map_key", &result)
	require.NoError(t, err)
	assert.Equal(t, data, result)
}
