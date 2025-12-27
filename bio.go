package main

import "fmt"

func main() {
    fmt.Println("===ABOUT ME===")

    //name
    var name string
    fmt.Println("Username")
    fmt.Scanln(&name)

    if name == "" {
        name = "Anomaly"
    }

    //age
    var age string
    fmt.Println("Age")
    fmt.Scanln(&age)

    if age == "" {
        age = "dead"
    }

    //Hobby
    var hobby string
    fmt.Println("Hobby (for space use '_')")
    fmt.Scanln(&hobby)

     if hobby == "" {
         hobby = "vvibu"
    }

    //City
    var city string
    fmt.Println("city")
    fmt.Scanln(&city)

     if city == "" {
         city = "Homeless"
    }

    //OUTPUT
    fmt.Println("hello my name is", name, ",",
    "i am", age, "years old,", 
    "My hobby is", hobby,",", 
    "And i am from", city)
}