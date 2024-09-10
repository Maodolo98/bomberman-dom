// WebSocket connection
let socket;

// ConnectWebSocket establishes the WebSocket connection to the server
function ConnectWebSocket() {
    socket = new WebSocket("ws://localhost:8080/ws");

    // On receiving a message from the server
    socket.onmessage = function (event) {
        const data = JSON.parse(event.data);

        // Log the data for debugging
        console.log("Received data from server:", data);

        // Check if the message is a game state update
        if (data.type === "gameState") {
            RenderGameState(data.gameState);
        }

        // Check if the message is a chat message
        if (data.type === "chatMessage") {
            DisplayChatMessage(data.message);
        }
    };

    // On WebSocket connection open
    socket.onopen = function () {
        console.log("Connected to the WebSocket server");
    };

    // On WebSocket error
    socket.onerror = function (error) {
        console.error("WebSocket error: ", error);
    };

    // On WebSocket connection close
    socket.onclose = function () {
        console.log("WebSocket connection closed");
    };
}

// RenderGameState updates the game UI with the latest state from the server
function RenderGameState(gameState) {
    const players = gameState.players;
    const bombs = gameState.bombs;
    const powerUps = gameState.powerUps;
    const map = gameState.map;

    // Clear the current game display (implement your specific game display clearing logic)
    clearGameBoard();

    // Render players
    players.forEach(player => {
        drawPlayer(player);
    });

    // Render bombs
    bombs.forEach(bomb => {
        drawBomb(bomb);
    });

    // Render power-ups
    powerUps.forEach(powerUp => {
        drawPowerUp(powerUp);
    });

    // Render map (walls, destructible blocks, etc.)
    renderMap(map);
}

// HandlePlayerInput captures keyboard events (arrow keys for movement, space for placing bombs)
function HandlePlayerInput(event) {
    let action = {};

    // Capture movement inputs
    switch (event.key) {
        case "ArrowUp":
            action = { action: "move", direction: "up" };
            break;
        case "ArrowDown":
            action = { action: "move", direction: "down" };
            break;
        case "ArrowLeft":
            action = { action: "move", direction: "left" };
            break;
        case "ArrowRight":
            action = { action: "move", direction: "right" };
            break;
        case " ":
            action = { action: "place_bomb" }; // Spacebar to place a bomb
            break;
        default:
            return;
    }

    // Send the player's action to the server
    socket.send(JSON.stringify(action));
}

// DisplayChatMessage displays a chat message in the game chat UI
function DisplayChatMessage(message) {
    const chatBox = document.getElementById("chat-box");
    const messageElement = document.createElement("p");
    messageElement.innerText = message;
    chatBox.appendChild(messageElement);

    // Scroll chat to the latest message
    chatBox.scrollTop = chatBox.scrollHeight;
}

// SendChatMessage sends the chat message to the server via WebSocket
function SendChatMessage(message) {
    const chatMessage = {
        type: "chatMessage",
        message: message
    };

    // Log the message before sending it for debugging
    console.log("Sending chat message:", chatMessage);

    socket.send(JSON.stringify(chatMessage));
}

// Utility function to clear the game board before rendering a new game state
function clearGameBoard() {
    const gameBoard = document.getElementById("game-board");
    gameBoard.innerHTML = ""; // Clear previous elements
}

// Utility function to render the player on the game board
function drawPlayer(player) {
    const gameBoard = document.getElementById("game-board");
    const playerElement = document.createElement("div");
    playerElement.className = "player";
    playerElement.style.left = player.position.x * 32 + "px"; // Adjust according to your game grid size
    playerElement.style.top = player.position.y * 32 + "px";
    gameBoard.appendChild(playerElement);
}

// Utility function to render a bomb on the game board
function drawBomb(bomb) {
    const gameBoard = document.getElementById("game-board");
    const bombElement = document.createElement("div");
    bombElement.className = "bomb";
    bombElement.style.left = bomb.position.x * 32 + "px";
    bombElement.style.top = bomb.position.y * 32 + "px";
    gameBoard.appendChild(bombElement);
}

// Utility function to render a power-up on the game board
function drawPowerUp(powerUp) {
    const gameBoard = document.getElementById("game-board");
    const powerUpElement = document.createElement("div");
    powerUpElement.className = "power-up " + powerUp.type;
    powerUpElement.style.left = powerUp.position.x * 32 + "px";
    powerUpElement.style.top = powerUp.position.y * 32 + "px";
    gameBoard.appendChild(powerUpElement);
}

// Utility function to render the map (walls, destructible blocks)
function renderMap(map) {
    const gameBoard = document.getElementById("game-board");
    for (let y = 0; y < map.length; y++) {
        for (let x = 0; x < map[y].length; x++) {
            const tile = map[y][x];
            if (tile === 1) {
                const wallElement = document.createElement("div");
                wallElement.className = "wall";
                wallElement.style.left = x * 32 + "px";
                wallElement.style.top = y * 32 + "px";
                gameBoard.appendChild(wallElement);
            } else if (tile === 2) {
                const blockElement = document.createElement("div");
                blockElement.className = "block";
                blockElement.style.left = x * 32 + "px";
                blockElement.style.top = y * 32 + "px";
                gameBoard.appendChild(blockElement);
            }
        }
    }
}

// Attach event listeners for player input and chat
document.addEventListener("keydown", HandlePlayerInput);
document.getElementById("send-chat-button").addEventListener("click", function () {
    const messageInput = document.getElementById("chat-input");
    SendChatMessage(messageInput.value);
    messageInput.value = ""; // Clear chat input field after sending
});

// Initialize WebSocket connection
ConnectWebSocket();
