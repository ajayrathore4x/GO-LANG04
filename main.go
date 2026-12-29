package main

import "fmt"

func Square(a int)int{
  return a*a
}

func main(){
  var val int

  fmt.Print("Enter Your Value")
  fmt.Scan(&val)

  result := Square(val)

  fmt .Println(result)
}