
package main

import (
    "fmt"

    "pocketcloud/internal/app"
)

func main() {
    fmt.Println("================================")
    fmt.Println("       Welcome to PocketCloud")
    fmt.Println("================================")

    status := app.Status()

    fmt.Println("Backend status:", status)
}
