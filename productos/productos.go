package productos

import (
	"errors"
	"fmt"
	"strings"
)

// Producto representa un artículo del catálogo GoShop.
// Sus atributos son privados para aplicar encapsulación.
type Producto struct {
	codigo int
	nombre string
	precio float64
}

// NuevoProducto funciona como constructor de Producto.
func NuevoProducto(codigo int, nombre string, precio float64) (*Producto, error) {

	if codigo <= 0 {
		return nil, errors.New("el código debe ser mayor que cero")
	}

	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre no puede estar vacío")
	}

	if precio <= 0 {
		return nil, errors.New("el precio debe ser mayor que cero")
	}

	return &Producto{
		codigo: codigo,
		nombre: strings.TrimSpace(nombre),
		precio: precio,
	}, nil
}

// Métodos getters: permiten consultar los atributos privados.
func (p *Producto) Codigo() int {
	return p.codigo
}

func (p *Producto) Nombre() string {
	return p.nombre
}

func (p *Producto) Precio() float64 {
	return p.precio
}

// Setter: permite modificar el nombre de forma controlada.
func (p *Producto) SetNombre(nombre string) error {

	if strings.TrimSpace(nombre) == "" {
		return errors.New("el nombre no puede estar vacío")
	}

	p.nombre = strings.TrimSpace(nombre)
	return nil
}

// Setter: permite modificar el precio de forma controlada.
func (p *Producto) SetPrecio(precio float64) error {

	if precio <= 0 {
		return errors.New("el precio debe ser mayor que cero")
	}

	p.precio = precio
	return nil
}

// Catálogo de productos utilizando un mapa.
var catalogo = map[int]*Producto{
	1: {codigo: 1, nombre: "Laptop", precio: 650.00},
	2: {codigo: 2, nombre: "Mouse", precio: 15.00},
	3: {codigo: 3, nombre: "Teclado", precio: 25.00},
	4: {codigo: 4, nombre: "Monitor", precio: 180.00},
}

// MostrarProductos presenta todos los artículos disponibles.
func MostrarProductos() {

	fmt.Println("===== CATALOGO GOSHOP =====")

	// Slice que conserva el orden de presentación.
	codigos := []int{1, 2, 3, 4}

	for _, codigo := range codigos {
		p := catalogo[codigo]
		fmt.Printf("%d. %s - $%.2f\n", p.Codigo(), p.Nombre(), p.Precio())
	}
}

// ObtenerProducto busca un producto por su código.
func ObtenerProducto(codigo int) (*Producto, error) {

	producto, existe := catalogo[codigo]

	if !existe {
		return nil, errors.New("el producto no existe")
	}

	return producto, nil
}

// Funciones de compatibilidad con la versión anterior.
func ObtenerNombre(codigo int) string {
	producto, err := ObtenerProducto(codigo)
	if err != nil {
		return "Producto no encontrado"
	}
	return producto.Nombre()
}

func ObtenerPrecio(codigo int) float64 {
	producto, err := ObtenerProducto(codigo)
	if err != nil {
		return 0
	}
	return producto.Precio()
}

func ProductoValido(codigo int) bool {
	_, err := ObtenerProducto(codigo)
	return err == nil
}
