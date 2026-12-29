package main

import "fmt"

func main(){
 student := map[string]int {
  "Ajay" : 94,
  "Rahul" : 93,
  "Aman" : 92,
 }

 student["aditi"] = 91
 
 for names,marks := range student{
  fmt.Println(names,marks)
 }
}