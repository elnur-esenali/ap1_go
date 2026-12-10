package main

import (
	"errors"
	"fmt"
)


func factorial(n int) (int, error){
	if n < 0{
		return 0, errors.New("Negative number")
	}
	if n == 0{
		return 1, nil
	}
	res, err := factorial(n-1)
	if err != nil {
		return 0, err
	}
	return n * res, nil
}



func main(){

	count := 4

	fmt.Println(factorial(count))

}		



	