package main

import "fmt"

func main(){
  arr := [4]int{10,20,30,40}

  for _,value := range arr {
	fmt.Println(value)
  }
}