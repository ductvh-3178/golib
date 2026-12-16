package importer

import (
	"sync"
	"sync/atomic"
)

func ImportAll(lines []string, workers int, st *SafeStore) (added, bad int) {
	var addedCount, badCount atomic.Int64
	jobs := make(chan string)

	var wg sync.WaitGroup
	for range max(workers, 1) {
		wg.Go(func() {
			for line := range jobs {
				b, err := parseLine(line)
				if err != nil {
					badCount.Add(1)
					continue
				}
				if st.Add(b) {
					addedCount.Add(1)
				}
			}
		})
	}

	for _, line := range lines {
		jobs <- line
	}
	close(jobs)
	wg.Wait()
	return int(addedCount.Load()), int(badCount.Load())
}
