// dom/bind.js

/**
 * Binds a DOM element to a property in a state manager.
 *
 * @param {HTMLElement} element - The DOM element to bind.
 * @param {string} property - The state property to bind to.
 * @param {StateManager} stateManager - The state manager instance.
 */
function bind(element, property, stateManager) {
    // Initial sync from state to UI
    if (element.tagName === 'INPUT' || element.tagName === 'TEXTAREA' || element.tagName === 'SELECT') {
        element.value = stateManager.state[property];
    } else {
        element.textContent = stateManager.state[property];
    }

    // Update state on UI change
    element.addEventListener('input', (e) => {
        stateManager.setState({ [property]: e.target.value });
    });

    // Subscribe element to state changes
    stateManager.addListener(property, (newValue) => {
        if (element.tagName === 'INPUT' || element.tagName === 'TEXTAREA' || element.tagName === 'SELECT') {
            if (element.value !== newValue) {
                element.value = newValue;
            }
        } else {
            if (element.textContent !== newValue) {
                element.textContent = newValue;
            }
        }
    });
}

// state/StateManager.js

/**
 * Manages the state and provides mechanisms for listening to state changes.
 */
 class StateManager {
    /**
     * Creates an instance of the StateManager.
     * @param {Object} initialState - The initial state object.
     */
    constructor(initialState = {}) {
        this.state = initialState; // The current state
        this.listeners = new Map(); // Map of property listeners
        this.bindings = []; // Array to store bindings for re-rendering
    }

    /**
     * Updates the state and notifies listeners of changed properties.
     * @param {Object} newState - A partial state object with updates.
     */
    setState(newState) {
        let shouldRender = false;

        for (const key in newState) {
            if (this.state[key] !== newState[key]) {
                this.state[key] = newState[key]; // Update the state
                shouldRender = true; // Flag to indicate a re-render is needed
                this.notifyListeners(key); // Notify listeners of the change
            }
        }

        if (shouldRender) {
            this.bindings.forEach(binding => {
                binding.render(); // Re-render bound components or elements
            });
        }
    }

    /**
     * Adds a listener for changes to a specific property.
     * @param {string} property - The property name to listen for.
     * @param {Function} listener - The callback to execute on property changes.
     */
    addListener(property, listener) {
        if (!this.listeners.has(property)) {
            this.listeners.set(property, new Set()); // Initialize a new set of listeners for the property
        }
        this.listeners.get(property).add(listener); // Add the listener to the set
    }

    /**
     * Notifies all listeners about a change to a specific property.
     * @param {string} property - The property name that changed.
     */
    notifyListeners(property) {
        if (this.listeners.has(property)) {
            for (const listener of this.listeners.get(property)) {
                listener(this.state[property]); // Execute each listener with the new property value
            }
        }
    }

    /**
     * Removes a listener for a specific property.
     * @param {string} property - The property name to remove the listener for.
     * @param {Function} listener - The listener function to remove.
     */
    removeListener(property, listener) {
        if (this.listeners.has(property)) {
            const listeners = this.listeners.get(property);
            listeners.delete(listener); // Remove the listener from the set

            if (listeners.size === 0) {
                this.listeners.delete(property); // Clean up the property from the map if no listeners remain
            }
        }
    }
}
 
export {StateManager, bind}