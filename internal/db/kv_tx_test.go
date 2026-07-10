package db

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKVSeek(t *testing.T) {
	kv := KV{}
	kv.Options.Dirpath = "test_db"
	defer os.RemoveAll(kv.Options.Dirpath)

	os.RemoveAll(kv.Options.Dirpath)
	err := kv.Open()
	assert.Nil(t, err)
	defer kv.Close()

	keys := []string{"c", "e", "g"}
	vals := []string{"3", "5", "7"}
	for i := range keys {
		_, _ = kv.Set([]byte(keys[i]), []byte(vals[i]))
	}

	tx := kv.NewTX()
	iter, err := tx.Seek([]byte("a"))
	require.Nil(t, err)
	for i := range keys {
		assert.True(t, iter.Valid())
		assert.Equal(t, []byte(keys[i]), iter.Key())
		assert.Equal(t, []byte(vals[i]), iter.Val())
		err = iter.Next()
		require.Nil(t, err)
	}
	assert.False(t, iter.Valid())

	err = iter.Prev()
	require.Nil(t, err)
	for i := len(keys) - 1; i >= 0; i-- {
		assert.True(t, iter.Valid())
		assert.Equal(t, []byte(keys[i]), iter.Key())
		assert.Equal(t, []byte(vals[i]), iter.Val())
		err = iter.Prev()
		require.Nil(t, err)
	}
	assert.False(t, iter.Valid())

	iter, err = tx.Seek([]byte("f"))
	require.Nil(t, err)
	assert.True(t, iter.Valid())
	assert.Equal(t, []byte("g"), iter.Key())

	iter, err = tx.Seek([]byte("g"))
	require.Nil(t, err)
	assert.True(t, iter.Valid())
	assert.Equal(t, []byte("g"), iter.Key())

	iter, err = tx.Seek([]byte("h"))
	require.Nil(t, err)
	assert.False(t, iter.Valid())
	tx.Abort()
}

func TestKVSnapshot(t *testing.T) {
	kv := KV{}
	kv.Options.Dirpath = "test_db"
	defer os.RemoveAll(kv.Options.Dirpath)

	os.RemoveAll(kv.Options.Dirpath)
	err := kv.Open()
	require.Nil(t, err)
	defer kv.Close()

	updated, err := kv.Set([]byte("k1"), []byte("v1"))
	assert.True(t, updated && err == nil)
	updated, err = kv.Set([]byte("k2"), []byte("v2"))
	assert.True(t, updated && err == nil)

	tx1, tx2 := kv.NewTX(), kv.NewTX()
	val, ok, err := tx1.Get([]byte("k1"))
	assert.True(t, string(val) == "v1" && ok && err == nil)
	val, ok, err = tx1.Get([]byte("k2"))
	assert.True(t, string(val) == "v2" && ok && err == nil)

	updated, err = tx2.Del([]byte("k1"))
	assert.True(t, updated && err == nil)
	updated, err = tx2.Set([]byte("k2"), []byte("xxx"))
	assert.True(t, updated && err == nil)

	val, ok, err = tx1.Get([]byte("k1"))
	assert.True(t, string(val) == "v1" && ok && err == nil)
	val, ok, err = tx1.Get([]byte("k2"))
	assert.True(t, string(val) == "v2" && ok && err == nil)

	_, ok, err = tx2.Get([]byte("k1"))
	assert.True(t, !ok && err == nil)
	val, ok, err = tx2.Get([]byte("k2"))
	assert.True(t, string(val) == "xxx" && ok && err == nil)

	err = tx2.Commit()
	require.Nil(t, err)

	_, ok, err = kv.Get([]byte("k1"))
	assert.True(t, !ok && err == nil)
	val, ok, err = kv.Get([]byte("k2"))
	assert.True(t, string(val) == "xxx" && ok && err == nil)

	val, ok, err = tx1.Get([]byte("k1"))
	assert.True(t, string(val) == "v1" && ok && err == nil)
	val, ok, err = tx1.Get([]byte("k2"))
	assert.True(t, string(val) == "v2" && ok && err == nil)
	tx1.Abort()
}

func TestTXConflict(t *testing.T) {
	kv := KV{}
	kv.Options.Dirpath = "test_db"
	defer os.RemoveAll(kv.Options.Dirpath)

	os.RemoveAll(kv.Options.Dirpath)
	err := kv.Open()
	require.Nil(t, err)
	defer kv.Close()

	updated, err := kv.Set([]byte("k1"), []byte("v1"))
	assert.True(t, updated && err == nil)

	tx1, tx2 := kv.NewTX(), kv.NewTX()
	updated, err = tx1.Set([]byte("k1"), []byte("x"))
	assert.True(t, updated && err == nil)
	updated, err = tx2.Set([]byte("k1"), []byte("y"))
	assert.True(t, updated && err == nil)

	err = tx1.Commit()
	assert.Nil(t, err)
	err = tx2.Commit()
	assert.Equal(t, ErrTXConflict, err)

	updated, err = kv.Set([]byte("k1"), []byte("z"))
	assert.True(t, updated && err == nil)
}
