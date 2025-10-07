package main

import (
    "encoding/json"
    "net/http"
    "strconv"
)

type Response struct {
    Result float64 `json:"result"`
}

func multiplyHandler(w http.ResponseWriter, r *http.Request) {
    // Parse query parameters
    num1Str := r.URL.Query().Get("num1")
    num2Str := r.URL.Query().Get("num2")

    // Convert query parameters to float64
    num1, err1 := strconv.ParseFloat(num1Str, 64)
    num2, err2 := strconv.ParseFloat(num2Str, 64)

    if err1 != nil || err2 != nil {
        http.Error(w, "Invalid input. Please provide valid numbers.", http.StatusBadRequest)
        return
    }

    // Calculate multiplication
    result := num1 * num2

    // Create response
    response := Response{Result: result}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}

func main() {
    http.HandleFunc("/multiply", multiplyHandler)

    // Start the server
    http.ListenAndServe(":8080", nil)
}