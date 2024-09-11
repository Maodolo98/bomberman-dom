//dom/createElement.js
//dom/index.js
// dom related code here
export * from './createElement.js';
export * from './updateElement.js';
export * from './listenerManager.js'; // Export the listener management functionalities


function createElement(tagName, attributes = {}, children = [], condition = true) {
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
            if (element.tagName === 'INPUT' && key === 'checked' && !attributes[key]) {
                // Special case for input elements
                element.removeAttribute('checked');
            }

            if (element.tagName === "BUTTON" && key === 'disabled' && attributes[key]) {
                // Special case for button elements
                element.removeAttribute('disabled');
            }
            if (element.tagName === "AUDIO" && key === "loop" && !attributes[key]) {
                // Special case for audio elements
                element.removeAttribute("loop");
            }

        }
    });

    // Ensure children is always an array
    const safeChildren = Array.isArray(children) ? children : [children];

    // Recursively append children
    const appendChildren = (parent, children) => {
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
                // For example, by ignoring them or appending a placeholder
                // This part is up to your requirements
            } else {
                console.warn('Unsupported child type:', child);
            }
        });
    };

    // Append children to the element
    appendChildren(element, safeChildren);

    return element;
}




// dom/listenersManager

let listenerIdCounter = 0;
const elementListenersMap = new Map();

function addListener(element, eventType, listener) {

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
        // If the existing listener is not an array (for backward compatibility), convert it into an array
        listeners[eventType] = [listeners[eventType]];
    }

    // Add the new listener to the array for the eventType
    listeners[eventType].push(listener);
    element.addEventListener(eventType, listener);

    // Update the map with the new or updated listeners object
    elementListenersMap.set(element._listenerId, listeners);
}

function removeListeners(element) {
    if (!element._listenerId) return;
    const listeners = elementListenersMap.get(element._listenerId);
    if (listeners) {
        Object.keys(listeners).forEach(eventType => {
            // Assuming each eventType can have multiple listeners
            const eventListeners = listeners[eventType];
            if (Array.isArray(eventListeners)) {
                eventListeners.forEach(listener => element.removeEventListener(eventType, listener));
            } else {
                // Handle the case where it's a single function directly
                element.removeEventListener(eventType, eventListeners);
            }
        });
    }
    elementListenersMap.delete(element._listenerId);
}


//dom/updateElement

import { addListener, removeListeners } from './listenerManager.js';

function updateElement(element, updates) {
    console.log("updateElement", element, updates)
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

export { updateElement}
export { createElement };
export { addListener, removeListeners }
