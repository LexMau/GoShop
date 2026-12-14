package concurrencia

import "fmt"

func EjecutarCanal() {
	ch := make(chan string, 3)

	ch <- "Primer mensaje"
	ch <- "Segundo mensaje"
	ch <- "Tercer mensaje"

	close(ch)

	for mensaje := range ch {
		fmt.Println(mensaje)
	}

	fmt.Println("Todos los mensajes fueron recibidos")
}
