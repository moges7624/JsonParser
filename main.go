package main

import (
	"fmt"
	"os"

	"github.com/moges7624/JsonParser/repl"
)

func main() {
  fmt.Println("Feel free to type in a json")
  repl.Start(os.Stdin, os.Stdout)
}
