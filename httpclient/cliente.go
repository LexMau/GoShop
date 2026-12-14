package httpclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ConsultarServicio realiza una solicitud GET y devuelve su respuesta.
func ConsultarServicio(ctx context.Context, cliente *http.Client, url string) (int, []byte, error) {
	if cliente == nil {
		return 0, nil, fmt.Errorf("el cliente HTTP no puede ser nulo")
	}

	solicitud, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("error al crear solicitud: %w", err)
	}

	respuesta, err := cliente.Do(solicitud)
	if err != nil {
		return 0, nil, fmt.Errorf("error al consumir servicio: %w", err)
	}
	defer respuesta.Body.Close()

	datos, err := io.ReadAll(respuesta.Body)
	if err != nil {
		return respuesta.StatusCode, nil, fmt.Errorf("error al leer respuesta: %w", err)
	}

	return respuesta.StatusCode, datos, nil
}

// EjecutarClienteHTTP consume un servicio externo y muestra su respuesta.
func EjecutarClienteHTTP() {
	fmt.Println("===== CLIENTE HTTP =====")

	cliente := &http.Client{
		Timeout: 10 * time.Second,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := "https://jsonplaceholder.typicode.com/posts/1"

	codigo, datos, err := ConsultarServicio(ctx, cliente, url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Código de estado:", codigo)
	fmt.Println("Respuesta del servicio:")
	fmt.Println(string(datos))
}
