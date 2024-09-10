package main

import (
    "log"
    "net/http"
    "bomberman-dom/internal/network" // Import the network package to start the WebSocket server
)

func main() {
    // Serve static files from the /frontend directory
    fs := http.FileServer(http.Dir("./frontend"))
    http.Handle("/", fs)

	http.HandleFunc("/ws", network.HandleConnections)
    go network.HandleBroadcasts()

    // Start the HTTP server to serve frontend files and WebSocket connections
    log.Println("Server started on :8080")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        log.Fatalf("Server failed: %s", err)
    }
}
