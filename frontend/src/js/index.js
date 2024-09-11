import router from "../mini-framework/index.js";
import engine from "./bomber/index.js";

// Create a new StateManager instance to manage the application state
const stateManager = new router.StateManager();

// Define routes and map them to components
const routes = {
    '/': engine.Home,
    '/waiting-room': engine.WaitingRoom,
    '/game': engine.Game
};

// Add an event listener to initialize the router when the DOM content is loaded
router.addListener(document, "DOMContentLoaded", () => {
    // Create a new Router instance with the state manager and routes
    new router.Router(stateManager, routes);
});

















