// dom/elementUtils.js

/**
 * Creates a new DOM element with specified attributes and children.
 *
 * @param {string} tagName - The type of the element to create.
 * @param {Object} [attributes={}] - An object of attributes to set on the element.
 * @param {Array|string|Node} [children=[]] - The children to append to the element.
 * @param {boolean} [condition=true] - Condition to determine whether to create the element.
 * @returns {HTMLElement|DocumentFragment} - The created DOM element or a DocumentFragment.
 */
export function createElement(tagName, attributes = {}, children = [], condition = true) {
    if (!condition) {
        return document.createDocumentFragment();
    }

    const element = document.createElement(tagName);

    // Set attributes and event listeners
    Object.keys(attributes).forEach(key => {
        if (key.startsWith('on') && typeof attributes[key] === 'function') {
            // It's an event listener
            const eventType = key.substring(2).toLowerCase();
            element.addEventListener(eventType, attributes[key]);
        } else {
            // It's a regular attribute
            element.setAttribute(key, attributes[key]);
            handleSpecialAttributes(element, key, attributes[key]);
        }
    });

    // Ensure children is always an array
    const safeChildren = Array.isArray(children) ? children : [children];

    // Recursively append children
    appendChildren(element, safeChildren);

    return element;
}

/**
 * Handles special attributes for specific HTML elements.
 *
 * @param {HTMLElement} element - The DOM element to modify.
 * @param {string} key - The attribute key.
 * @param {any} value - The attribute value.
 */
function handleSpecialAttributes(element, key, value) {
    if (element.tagName === 'INPUT' && key === 'checked' && !value) {
        element.removeAttribute('checked');
    }
    if (element.tagName === 'BUTTON' && key === 'disabled' && value) {
        element.removeAttribute('disabled');
    }
    if (element.tagName === 'AUDIO' && key === 'loop' && !value) {
        element.removeAttribute('loop');
    }
}

/**
 * Recursively appends children to a parent element.
 *
 * @param {HTMLElement} parent - The parent element.
 * @param {Array} children - The children to append.
 */
function appendChildren(parent, children) {
    children.forEach(child => {
        if (typeof child === 'string') {
            parent.appendChild(document.createTextNode(child));
        } else if (Array.isArray(child)) {
            // If child is an array, recursively append its elements
            appendChildren(parent, child);
        } else if (child instanceof Node) {
            parent.appendChild(child);
        } else if (child === null || child === undefined) {
            // Optionally handle null or undefined children
        } else {
            console.warn('Unsupported child type:', child);
        }
    });
}

// dom/listenerManager.js

let listenerIdCounter = 0;
const elementListenersMap = new Map();

/**
 * Adds an event listener to an element.
 *
 * @param {HTMLElement} element - The DOM element to add the listener to.
 * @param {string} eventType - The type of the event (e.g., 'click').
 * @param {Function} listener - The event listener function.
 */
export function addListener(element, eventType, listener) {
    if (!element) {
        console.error('Attempted to add a listener to a non-existent element');
        return;
    }

    // Initialize element._listenerId if it doesn't exist
    if (!element._listenerId) {
        element._listenerId = ++listenerIdCounter;
    }

    // Retrieve existing listeners for the element, or initialize if none exist
    const listeners = elementListenersMap.get(element._listenerId) || {};
    
    // Check if there's already a listener array for the event type, if not, initialize it
    if (!listeners[eventType]) {
        listeners[eventType] = [];
    } else if (!Array.isArray(listeners[eventType])) {
        // If the existing listener is not an array, convert it into an array
        listeners[eventType] = [listeners[eventType]];
    }

    // Add the new listener to the array for the eventType
    listeners[eventType].push(listener);
    element.addEventListener(eventType, listener);

    // Update the map with the new or updated listeners object
    elementListenersMap.set(element._listenerId, listeners);
}

/**
 * Removes all event listeners from an element.
 *
 * @param {HTMLElement} element - The DOM element to remove listeners from.
 */
export function removeListeners(element) {
    if (!element._listenerId) return;
    const listeners = elementListenersMap.get(element._listenerId);
    if (listeners) {
        Object.keys(listeners).forEach(eventType => {
            const eventListeners = listeners[eventType];
            if (Array.isArray(eventListeners)) {
                eventListeners.forEach(listener => element.removeEventListener(eventType, listener));
            } else {
                element.removeEventListener(eventType, eventListeners);
            }
        });
    }
    elementListenersMap.delete(element._listenerId);
}

// dom/updateElement.js


/**
 * Updates a DOM element with new properties.
 *
 * @param {HTMLElement} element - The DOM element to update.
 * @param {Object} updates - The updates to apply to the element.
 * @returns {HTMLElement} - The updated DOM element.
 */
export function updateElement(element, updates) {
    console.log("updateElement", element, updates);

    // Update text content
    if (typeof updates.text !== 'undefined') {
        element.textContent = updates.text;
    }

    // Update styles
    if (typeof updates.style !== 'undefined') {
        Object.assign(element.style, updates.style);
    }

    // Update attributes
    if (typeof updates.attributes !== 'undefined') {
        Object.keys(updates.attributes).forEach(attr => {
            element.setAttribute(attr, updates.attributes[attr]);
        });
    }

    // Update event listeners
    if (typeof updates.listeners !== 'undefined') {
        removeListeners(element);  // Remove existing listeners
        Object.keys(updates.listeners).forEach(eventType => {
            addListener(element, eventType, updates.listeners[eventType]);
        });
    }

    return element;
}
