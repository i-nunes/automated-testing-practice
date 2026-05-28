package main

import (
    "flag"
    "fmt"
    "sync"
    "time"
)

func main() {
    mode := flag.String("mode", "parallel", "parallel or sequential")
    n := flag.Int("n", 10, "number of fake tests")
    d := flag.Duration("d", 200*time.Millisecond, "duration per test")
    flag.Parse()

    start := time.Now()
    if *mode == "sequential" {
        for i := 0; i < *n; i++ {
            time.Sleep(*d)
        }
    } else {
        var wg sync.WaitGroup
        for i := 0; i < *n; i++ {
            wg.Add(1)
            go func() {
                defer wg.Done()
                time.Sleep(*d)
            }()
        }
        wg.Wait()
    }

    fmt.Printf("Mode=%s n=%d d=%s total=%s\n", *mode, *n, *d, time.Since(start))
}