package storage

import (
	"fmt"
	"testing"
	"unsafe"
)

func BenchmarkRawRowsShardsFlush(b *testing.B) {
	for _, rowsPerShard := range []int{3, maxRawRowsPerShard / 10, maxRawRowsPerShard / 2} {
		b.Run(fmt.Sprintf("rowsPerShard_%d", rowsPerShard), func(b *testing.B) {
			var rrss rawRowsShards
			rrss.init()
			rows := make([]rawRow, rowsPerShard)
			flushedRows := 0
			flush := func(rowss [][]rawRow) {
				for _, rows := range rowss {
					flushedRows += len(rows)
				}
			}
			b.ReportAllocs()
			b.SetBytes(int64(rowsPerShard * len(rrss.shards) * int(unsafe.Sizeof(rawRow{}))))
			b.ResetTimer()
			for b.Loop() {
				for i := range rrss.shards {
					rrss.shards[i].addRows(rows)
				}
				rrss.flush(flush, true)
			}
			if flushedRows == 0 {
				b.Fatalf("no rows were flushed")
			}
		})
	}
}
