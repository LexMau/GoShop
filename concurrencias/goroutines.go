package concurrencia

import (
	"fmt"
	"sync"
)

func Saludar(mensaje string) {
	fmt.Println(mensaje)
}

func EjecutarEjemplo() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)

		go func(numero int) {
			defer wg.Done()

			fmt.Println("Goroutine", numero, "finalizada")
		}(i)
	}

	wg.Wait()

	fmt.Println("Todas las tareas terminaron")
}
