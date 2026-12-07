# 🛒 GoShop
### Sistema de Gestión de Comercio Electrónico

<p align="center">
  **Proyecto académico desarrollado en Go (Golang)**

Aplicación de consola que simula las operaciones básicas de una tienda virtual mediante programación orientada a objetos.
</p>

---

## 📌 Descripción del proyecto

**GoShop** es un sistema de gestión de comercio electrónico desarrollado con el lenguaje de programación Go. Permite consultar un catálogo de productos, agregar artículos a un carrito de compras, seleccionar cantidades y calcular automáticamente los valores de una compra.

El proyecto aplica conceptos de programación orientada a objetos, estructuras de datos, encapsulación, manejo de errores e interfaces.

## 🎯 Objetivos

- Implementar estructuras y métodos utilizando Go.
- Aplicar encapsulación mediante atributos privados.
- Utilizar métodos getters y setters.
- Implementar constructores y validaciones.
- Incorporar manejo de errores.
- Desarrollar interfaces y demostrar polimorfismo.
- Organizar el código mediante paquetes independientes.

## ⚙️ Tecnologías utilizadas

| Tecnología | Aplicación |
|---|---|
| Go (Golang) | Lenguaje de programación |
| GoLand | Entorno de desarrollo |
| Git | Control de versiones |
| GitHub | Repositorio del proyecto |

## ✨ Funcionalidades principales

| Funcionalidad | Descripción |
|---|---|
| 📦 Catálogo | Visualización de productos disponibles |
| 🛍️ Carrito | Agregar productos y cantidades |
| 🧮 Subtotales | Cálculo automático por producto |
| 💰 IVA | Aplicación del impuesto académico del 15 % |
| 🆓 Compra exenta | Cálculo sin impuesto |
| ⚠️ Validaciones | Control de datos y operaciones incorrectas |
| 📋 Resumen | Presentación del total de la compra |

## 🏗️ Estructura del proyecto

```text
GoShop/
│
├── main.go
├── go.mod
├── README.md
│
├── productos/
│   ├── productos.go
│   └── productos_test.go
│
├── carrito/
│   ├── carrito.go
│   └── carrito_test.go
│
└── compras/
    ├── compras.go
    └── compras_test.go
```

### 📂 Descripción de los módulos

**1. Productos (`productos/`)**

Administra el catálogo de artículos. Implementa la estructura `Producto`, constructores, métodos getters, setters y validaciones.

**2. Carrito (`carrito/`)**

Gestiona los productos seleccionados, almacena cantidades mediante slices y calcula los subtotales de cada artículo y de la compra.

**3. Compras (`compras/`)**

Administra el cálculo de impuestos mediante interfaces. Implementa las estructuras `IVA` e `ImpuestoExento`.

**4. Programa principal (`main.go`)**

Coordina el funcionamiento del sistema mediante un menú interactivo y conecta los diferentes paquetes.

## 🧠 Conceptos de POO implementados

### 1. Structs y métodos

Se utilizan estructuras para representar los objetos principales del sistema, como productos, carritos e impuestos.

### 2. Encapsulación

Los atributos privados comienzan con letra minúscula, evitando su modificación directa desde otros paquetes.

### 3. Métodos Getters y Setters

Permiten consultar y modificar los atributos de los objetos de manera controlada.

### 4. Constructores

Se utilizan funciones constructoras para inicializar objetos y validar sus datos.

### 5. Manejo de errores

Se implementan validaciones y mensajes de error para controlar situaciones como:

- Productos inexistentes.
- Cantidades iguales o menores que cero.
- Nombres vacíos.
- Precios inválidos.
- Porcentajes de impuestos incorrectos.
- Subtotales negativos.

### 6. Interfaces y polimorfismo

Se implementó la interfaz `CalculadorImpuesto`, que define el método `Calcular()`.

Sus implementaciones son:

- `IVA`: calcula el impuesto del 15 %.
- `ImpuestoExento`: establece un impuesto del 0 %.

Ambas estructuras implementan la misma interfaz, pero producen resultados diferentes. Esto demuestra el polimorfismo mediante interfaces en Go.

## 💵 Ejemplo de funcionamiento

Se realiza una compra con los siguientes productos:

| Producto | Cantidad | Subtotal |
|---|---:|---:|
| Laptop | 1 | $650.00 |
| Mouse | 2 | $30.00 |
| Teclado | 1 | $25.00 |
| **Subtotal** | | **$705.00** |

### Compra con IVA del 15 %

```text
Subtotal: $705.00
IVA:      $105.75
TOTAL:    $810.75
```

### Compra exenta de IVA

```text
Subtotal: $705.00
IVA:      $0.00
TOTAL:    $705.00
```

> Nota: El 15 % se utiliza como supuesto académico para demostrar el funcionamiento del sistema.

## 🚀 Instalación y ejecución

### Requisitos previos

- Tener Go instalado.
- Contar con GoLand o Visual Studio Code.
- Descargar o clonar el proyecto.

### 1. Clonar el repositorio

```bash
git clone URL_DEL_REPOSITORIO
```

### 2. Acceder a la carpeta

```bash
cd GoShop
```

### 3. Ejecutar el sistema

```bash
go run .
```

## 🧪 Pruebas y verificación

Para comprobar el funcionamiento del proyecto se utilizan los siguientes comandos:

**Aplicar formato:**

```bash
go fmt ./...
```

**Compilar el proyecto:**

```bash
go build ./...
```

**Analizar posibles errores:**

```bash
go vet ./...
```

**Ejecutar las pruebas automatizadas:**

```bash
go test ./...
```

Las pruebas automatizadas permiten verificar la creación de productos, validaciones, operaciones del carrito y cálculos de impuestos.

## ⚠️ Limitaciones del proyecto

- Aplicación desarrollada para consola.
- Catálogo de productos definido en el código.
- No utiliza una base de datos.
- No conserva información después de cerrar el programa.
- No procesa pagos electrónicos reales.
- No administra envíos ni cuentas de usuario.

## 👨‍💻 Autor

**Alexander Mauricio Macias Medina**

Universidad Internacional del Ecuador

Asignatura: Programación con Go

Proyecto académico: GoShop – Sistema de Gestión de Comercio Electrónico.

---

<p align="center">
  **GoShop | Desarrollado con Go 💙**

*Aplicando programación orientada a objetos en un sistema real de ejemplo.*
</p>