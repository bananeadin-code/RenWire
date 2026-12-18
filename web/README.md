# RenWire web

The RenWire dashboard, built with React, TypeScript, Vite and Tailwind CSS.

## Development

Start the brain first, then run npm install and npm run dev from this folder and open http://localhost:5173. Requests to /api are proxied to the brain on 127.0.0.1:8080.

## Checks

Run npm run lint, npm test and npm run build before opening a pull request.

## Styling

All colors, fonts and theme values live in src/styles/tokens.css. The default Tailwind palette, radii and shadows are disabled on purpose, so only the project tokens can be used.