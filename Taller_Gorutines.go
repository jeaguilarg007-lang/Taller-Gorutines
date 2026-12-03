
package main

import "fmt"

func main() {

    // Lista de numeros
    numeros := []int{5, 8, 2, 10, 7, 4}

    // Crear canales
    maxChan := make(chan int)
    productoChan := make(chan int)
    paresChan := make(chan int)

    // Goroutine para encontrar el maximo
    go func() {
        mayor := numeros[0]

        for i := 1; i < len(numeros); i++ {
            if numeros[i] > mayor {
                mayor = numeros[i]
            }
        }

        maxChan <- mayor
    }()

    // Goroutine para calcular el producto
    go func() {
        producto := 1

        for _, numero := range numeros {
            producto = producto * numero
        }

        productoChan <- producto
    }()

    // Goroutine para contar numeros pares
    go func() {
        contador := 0

        for _, numero := range numeros {
            if numero%2 == 0 {
                contador++
            }
        }

        paresChan <- contador
    }()

    // Recibir resultados
    maximo := <-maxChan
    producto := <-productoChan
    pares := <-paresChan

    // Mostrar resultados
    fmt.Println("Lista de numeros:", numeros)
    fmt.Println("El numero mayor es:", maximo)
    fmt.Println("El producto es:", producto)
    fmt.Println("La cantidad de pares es:", pares)
}

