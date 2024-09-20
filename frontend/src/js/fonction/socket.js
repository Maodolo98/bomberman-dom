class Socket {
    constructor(url, callback) {
        // Use the provided URL or default to the current host
        this.ws = new WebSocket(url || `ws://${window.location.host}/gamesocket`);

        // Execute the callback if provided
        if (callback) {
            callback(this.ws);
        }
    }

    // Method to send data over the WebSocket connection
    send(data) {
        if (this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(data));
        } else {
            console.error('WebSocket is not open. Unable to send data.');
        }
    }

    // Method to set up a callback for incoming messages
    onMessage(callback) {
        this.ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                // console.log("-----------------",data)
                if (callback) {
                    callback(data);
                }
            } catch (error) {
                console.error('Error parsing message data:', error);
            }
        };
    }
}

// Export a singleton instance of Socket
export const ws = new Socket();
