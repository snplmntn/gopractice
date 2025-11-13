package phase2

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func DbCall(i int, dbData []string, wg *sync.WaitGroup, rw *sync.RWMutex, results *[]string) {
	var delay float32 = rand.Float32()*2000
	time.Sleep(time.Duration(delay)*time.Millisecond)
	// fmt.Println("The result from the database is: ", dbData[i])
	save(results, dbData[i], rw)
	logResults(*results, rw)
	wg.Done()
}

func save(results *[]string, result string, rw *sync.RWMutex) {
	rw.Lock()
	*results = append(*results, result)
	rw.Unlock()
}

func logResults(results []string, rw *sync.RWMutex) {
	rw.RLock()
	fmt.Printf("\nCurrent Values: %v", results)
	rw.RUnlock()
}