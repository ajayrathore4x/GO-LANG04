package main

import "fmt"

func main(){
  student := make(map[string]int)

  student["ajay"]=94
  student["rahul"]=93

  fmt.Println(student)
}