package json

import (
	"encoding/json"
	"fmt"
	"os"
)

// Producto representa un producto que puede almacenarse en JSON.
type Producto struct {
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// EjecutarJSON convierte un producto a formato JSON y lo muestra.
func EjecutarJSON() {
	producto := Producto{
		Nombre: "Laptop MSI",
		Precio: 810.75,
		Stock:  5,
	}

	datos, err := json.MarshalIndent(producto, "", "  ")
	if err != nil {
		fmt.Println("Error al convertir a JSON:", err)
		return
	}

	fmt.Println("PRODUCTO CONVERTIDO A JSON:")
	fmt.Println(string(datos))
}

// GuardarJSON guarda el producto de ejemplo en productos.json.
func GuardarJSON() error {
	producto := Producto{
		Nombre: "Laptop MSI",
		Precio: 810.75,
		Stock:  5,
	}

	return GuardarJSONEn("productos.json", producto)
}

// GuardarJSONEn guarda un producto en la ruta indicada.
func GuardarJSONEn(ruta string, producto Producto) error {
	datos, err := json.MarshalIndent(producto, "", "  ")
	if err != nil {
		return fmt.Errorf("error al convertir a JSON: %w", err)
	}

	err = os.WriteFile(ruta, datos, 0644)
	if err != nil {
		return fmt.Errorf("error al guardar el archivo: %w", err)
	}

	return nil
}

// LeerJSON recupera el producto almacenado en productos.json.
func LeerJSON() error {
	producto, err := LeerJSONDesde("productos.json")
	if err != nil {
		return err
	}

	fmt.Println("PRODUCTO RECUPERADO:")
	fmt.Println("Nombre:", producto.Nombre)
	fmt.Println("Precio:", producto.Precio)
	fmt.Println("Stock:", producto.Stock)

	return nil
}

// LeerJSONDesde recupera un producto desde la ruta indicada.
func LeerJSONDesde(ruta string) (Producto, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return Producto{}, fmt.Errorf("error al leer el archivo: %w", err)
	}

	var producto Producto

	err = json.Unmarshal(datos, &producto)
	if err != nil {
		return Producto{}, fmt.Errorf("error al convertir JSON: %w", err)
	}

	return producto, nil
}
