// Import core modules
import {
    createElement,
    updateElement,
    addListener,
    removeListeners,
} from './dom.js';

import {
    StateManager,
    bind
} from  './state.js';

import Router from './router.js';

import Component from './components.js';


/**
 * Renders a component into the given container in the DOM.
 *
 * @param {Component} component - The component to render.
 * @param {HTMLElement} container - The DOM container to render the component into.
 */

// Export the framework's public API
export default {
    createElement, // Function to create DOM elements
    updateElement, // Function to update DOM elements
    addListener, // Function to add event listeners
    removeListeners, // Function to remove event listeners
    StateManager, // State management functionality
    bind, // Function for state binding
    Component, // Base class for framework components
    Router, // Router class
};

