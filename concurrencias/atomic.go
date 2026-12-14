package concurrencia

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func EjecutarAtomic() int64 {
	var contador int64
	var wg sync.WaitGroup

	// Crear 10 goroutines que incrementarán el contador.
	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			atomic.AddInt64(&contador, 1)
		}()
	}

	// Esperar a que todas las goroutines terminen.
	wg.Wait()

	// Leer el resultado de forma atómica.
	resultado := atomic.LoadInt64(&contador)

	fmt.Println("Contador final:", resultado)

	return resultado
}
