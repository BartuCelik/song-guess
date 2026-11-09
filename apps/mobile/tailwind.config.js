/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ['./src/**/*.{js,jsx,ts,tsx}'],
  presets: [require('nativewind/preset')],
  // 'media' (the default) crashes on web: react-native-css-interop 0.2.7 calls colorScheme.set()
  // itself once the CSS loads, and set() throws in 'media' mode. On native, 'dark:' still follows
  // the system theme with 'class'; on web, dark mode only applies if <html> has the "dark" class.
  darkMode: 'class',
  theme: {
    extend: {},
  },
  plugins: [],
};
