package log

import (
	"io"
	"os"
	"testing"

	api "github.com/rom6621/proglog/api/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestLog(t *testing.T) {
	for scenario, fn := range map[string]func(t *testing.T, log *Log){
		"append and read a record succeeds": testAppendRead,
		"offset out of range error":         testOutOfRangeErr,
		"init with existing segments":       testInitExisting,
		"reader":                            testReader,
		"truncate":                          testTruncate,
	} {
		t.Run(scenario, func(t *testing.T) {
			dir, err := os.MkdirTemp("", "store-test")
			require.NoError(t, err)
			defer os.RemoveAll(dir)

			c := Config{}
			// 1セグメントに1レコードしか入らない大きさにして、セグメントの切り替えも通す
			c.Segment.MaxStoreBytes = 16
			log, err := NewLog(dir, c)
			require.NoError(t, err)

			fn(t, log)
		})
	}
}

func testAppendRead(t *testing.T, log *Log) {
	want := &api.Record{Value: []byte("hello world")}
	off, err := log.Append(want)
	require.NoError(t, err)
	require.Equal(t, uint64(0), off)

	read, err := log.Read(off)
	require.NoError(t, err)
	require.Equal(t, want.Value, read.Value)
}

func testOutOfRangeErr(t *testing.T, log *Log) {
	read, err := log.Read(1)
	require.Nil(t, read)
	require.Error(t, err)
}

func testInitExisting(t *testing.T, o *Log) {
	want := &api.Record{Value: []byte("hello world")}
	for range 3 {
		_, err := o.Append(want)
		require.NoError(t, err)
	}
	require.NoError(t, o.Close())

	off, err := o.LowestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(0), off)
	off, err = o.HighestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(2), off)

	// 同じディレクトリから作り直すと、ファイルから元の状態に戻る
	n, err := NewLog(o.Dir, o.Config)
	require.NoError(t, err)

	off, err = n.LowestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(0), off)
	off, err = n.HighestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(2), off)

	for i := range 3 {
		read, err := n.Read(uint64(i))
		require.NoError(t, err)
		require.Equal(t, want.Value, read.Value)
	}
}

func testReader(t *testing.T, log *Log) {
	want := &api.Record{Value: []byte("hello world")}
	off, err := log.Append(want)
	require.NoError(t, err)
	require.Equal(t, uint64(0), off)

	reader := log.Reader()
	b, err := io.ReadAll(reader)
	require.NoError(t, err)

	// store の中身は [長さ8バイト][本体] なので、先頭の長さを飛ばして Unmarshal する
	read := &api.Record{}
	err = proto.Unmarshal(b[lenWidth:], read)
	require.NoError(t, err)
	require.Equal(t, want.Value, read.Value)
}

func testTruncate(t *testing.T, log *Log) {
	want := &api.Record{Value: []byte("hello world")}
	for range 3 {
		_, err := log.Append(want)
		require.NoError(t, err)
	}

	// オフセット 1 より前（= 0）だけを持つセグメントが消える
	require.NoError(t, log.Truncate(1))

	_, err := log.Read(0)
	require.Error(t, err)

	read, err := log.Read(1)
	require.NoError(t, err)
	require.Equal(t, want.Value, read.Value)
}
