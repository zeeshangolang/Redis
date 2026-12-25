package benchmark_test

import (
	"os"
	"testing"
)

func FileLength(f string, bufsize int) (int, error) {
	file, err := os.Open(f)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	count := 0
	buf := make([]byte, bufsize)
	for {

		num, err := file.Read(buf)
		count += num
		if err != nil {
			break
		}
	}
	return count, nil
}

var blackhole int

func Benchmark(b *testing.B) {

	for i := 0; i < b.N; i++ {
		result, err := FileLength("waste.txt", 800)
		if err != nil {
			b.Fatal(err)
		}
		blackhole = result
	}
}
