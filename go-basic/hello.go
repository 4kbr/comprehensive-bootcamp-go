// dalam project golang, package main adalah required, jika tanpa package main maka program tidak akan jalan
package main

import "fmt"

// ```go run hello.go``` - untuk menjalankan program hello.go
// ```go build hello.go``` - untuk compile program hello.go menjadi file binary yang bisa dijalankan dimana saja
// ```./hello``` - menjalankan file binary yang sudah dibuat
func main() {
	fmt.Println("hellow world!")
}
