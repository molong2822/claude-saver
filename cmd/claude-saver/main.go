package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "claude-saver is running on :4949")
    })
    fmt.Println("Listening on http://127.0.0.1:4949")
    if err := http.ListenAndServe("127.0.0.1:4949", nil); err != nil {
        panic(err)
    }
}
