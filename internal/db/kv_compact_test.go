package db

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKVAutoCompact(t *testing.T) {
	kv := KV{}
	kv.Options.Dirpath = "test_db"
	kv.Options.LogThreshold = 1
	kv.Options.AutoCompact = true
	defer os.RemoveAll(kv.Options.Dirpath)

	os.RemoveAll(kv.Options.Dirpath)
	err := kv.Open()
	require.Nil(t, err)

	N := 20
	for i := 0; i < N; i++ {
		data := fmt.Sprintf("k%d", i)
		updated, err := kv.Set([]byte(data), []byte(data))
		assert.True(t, updated && err == nil)
	}
	kv.Close()

	time.Sleep(time.Millisecond * 10)
	assert.True(t, kv.version > 10)
}

func TestKVClosing(t *testing.T) {
	kv := KV{}
	kv.Options.Dirpath = "test_db"
	kv.Options.AutoCompact = true
	defer os.RemoveAll(kv.Options.Dirpath)

	os.RemoveAll(kv.Options.Dirpath)
	err := kv.Open()
	require.Nil(t, err)

	updated, err := kv.Set([]byte("k1"), []byte("v1"))
	require.True(t, updated && err == nil)

	t0 := time.Now()
	started := make(chan struct{}, 1)
	go func() {
		tx := kv.NewTX()
		defer tx.Abort()
		started <- struct{}{}
		time.Sleep(20 * time.Millisecond)
		val, ok, err := kv.Get([]byte("k1"))
		assert.True(t, err == nil && ok && string(val) == "v1")
	}()
	<-started

	err = kv.Close()
	require.Nil(t, err)
	duration := time.Since(t0).Milliseconds()
	assert.True(t, duration >= 20)
}
