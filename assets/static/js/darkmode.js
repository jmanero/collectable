/*
* Color mode toggler
* Copyright 2026 John Manero
*/

(() => {
  'use strict';

  // Enable theme updates from media-query events
  let system = true;

  function setTheme(value) {
    if (value == null || value == '') return;

    // Resolve system to light or dark if `system` is selected; toggle updates from media-query events
    system = (value == 'system');
    if (system) {
      value = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
      console.log(`Set document theme from system: ${value}`);
    } else {
      console.log(`Set document theme: ${value}`);
    }

    // Set data attribute to toggle bootstrap light/dark theme
    document.documentElement.setAttribute('data-bs-theme', value);
  }

  // Update theme from system preference change
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (ev) => {
    if (!system) return; // Only if `system` is selected

    const value = ev.matches ? 'dark' : 'light';
    console.log(`Set document theme from system update: ${value}`);
    document.documentElement.setAttribute('data-bs-theme', value);
  });

  window.addEventListener('DOMContentLoaded', () => {
    // Restore a previously selected theme on page load; default to `system`
    const value = localStorage.getItem('theme') || 'system';
    setTheme(value);

    // Get a set of radio-type inputs named `darkmode`
    document.querySelectorAll('input[type=radio][name=darkmode]')
      .forEach(radio => {
        // Check the radio input for the stored theme
        if (radio.id == value) {
          radio.checked = true;
        }

        // The `change` event fires on the selected radio element
        radio.addEventListener('change', (ev) => {
          // Filter in case of multiple events
          if (!ev.target.checked) return;

          // Store selected theme for page reloads
          localStorage.setItem('theme', ev.target.id)
          setTheme(ev.target.id);
        });
      });
  })
})()
