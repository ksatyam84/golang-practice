package main

import (
    "encoding/csv"
    "fmt"
    "os"
)

func main() {
    f, err := os.Open("data.csv")
    if err != nil { panic(err) }
    defer f.Close()

    r := csv.NewReader(f)
    for {
        record, err := r.Read()
        if err != nil {
            if err.Error() == "EOF" { break }
            panic(err)
        }
        fmt.Println(record)
    }
}