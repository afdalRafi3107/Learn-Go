package main

import (
	"fmt"
)

func main() {
	Type()
}
func bool() {
	fmt.Println(len("afdal"))
	fmt.Println("Muhammad Afdal Rafi"[1])
}

func variable(){
	var(
		name string
		lastName string
	)


	name = "muhammad Rolando"
	fmt.Println(name)
	name = "anisa MArwa"
	fmt.Println(name)

	lastName = "afdal rafi"
	fmt.Println(lastName)

}

func convetion(){
	var nilai32 int32 = 327683
	var nilai64 int64 = int64(nilai32)
	var nilai16 int16 = int16(nilai32)

	fmt.Println(nilai32)
	fmt.Println(nilai64)
	fmt.Println(nilai16)
}


func convetion2(){
	var(
		name = "afdal rafi"
		e = name[0]
		estring  = string(e)
	)

	fmt.Println(name)
	fmt.Println(e)
	fmt.Println(estring)
}

func Type(){
	type NoKTP string

	var ktpAfdal NoKTP = "1111111111"
	var contoh string = "2222222222"
	var contohKTP NoKTP = NoKTP(contoh)

	fmt.Println(ktpAfdal)
	fmt.Println(contohKTP)
}