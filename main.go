package main

import "fmt"

type Employee struct {
  Name string
  Salary int
}

func (e Employee) display(){
  fmt.Println(e.Name , e.Salary)
}

func (e *Employee) increaseSalary(amount int){
  e.Salary += amount
}

func main(){
  emp := Employee{"Ajay", 30000}

  emp.display()
  emp.increaseSalary(5000)

  emp.display()
}