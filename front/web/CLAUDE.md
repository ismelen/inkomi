# Web (`front/web`) — reglas

Mismo producto que `front/mobile` (mismo funcionamiento y contratos con el backend); lee también su `CLAUDE.md`. Aquí solo lo que cambia en la web.

## Stack y comandos

- Vite + React 19 + TypeScript estricto, react-router 7, zustand 5 + immer, Tailwind CSS v4, i18next, `idb` (IndexedDB), dnd-kit.
- `npm run dev` (proxy de `/auth`, `/users`, `/books`, `/uploads`, `/ws` y `/app` a la api local (`back/api`, `localhost:3000`), o a `DEV_BACKEND` si se define) · `npm run build` (incluye `tsc`) · `npm run typecheck` · `npx prettier --check .`.
- Sin backend: `npm run mock` (backend falso en memoria, `dev/mock-backend.mjs`, puerto 8080) y `npm run dev:mock` (Vite con `.env.mock`). Si cambia un contrato del backend, actualiza también el mock.
- Variables en `.env` (ver `.env.template`): `VITE_BACKEND_URL` (vacío = mismo origen), `VITE_GOOGLE_WEB_CLIENT_ID`. Solo se leen en `src/config.ts`.

## Layout

```
src/main.tsx · src/router.tsx    sin sesión cualquier ruta muestra el login; con sesión AppLayout
src/pages/                       list, activity, search, settings, login
src/components/layout/           AppLayout (arranca WS + sync + perfil), Sidebar + Brand, PageHeader
src/components/ui/               primitivas (Button, Modal, Menu, Switch, Slider, TextInput…)
src/components/<dominio>/        list (filas, dnd, modales), options, activity, history, upload
src/api/ · src/models/ · src/utils/ · src/i18n/locales/   espejo de móvil (ver abajo)
src/services/ · src/stores/      como en móvil, con las adaptaciones de plataforma
```

## Código compartido con móvil

- `api/types/*`, `api/{auth,books,uploads,users}-api.ts`, `api/api-error.ts`, `models/*` y `utils/format.ts` son copia de los de móvil. Un cambio de DTO o de lógica pura se hace en los dos. Única diferencia: `FileItem` guarda `file: File` en vez de `uri`.
- `es.json`/`en.json` parten de los de móvil más las claves de la web (`nav`, `list`, `md5`…).

## Diseño

- UX (estructura y flujos): frame **"Web"** de `docs/ideas.excalidraw` (escritorio, ≥1024 px). En tablet la sidebar queda en iconos y el panel de opciones pasa a modal; en teléfono (<768 px, `phoneQuery`) no hay sidebar y la navegación es la de la app: cabecera de la lista con el icono y los botones Historial / En curso (badge) / Ajustes, buscador + adjuntar debajo, barra inferior Enviar (Borrar / Mover al seleccionar), y subpantallas con chevron de volver (`PageHeader back`). En curso (`/activity`) e Historial (`/history`) son pantallas separadas en teléfono; en escritorio `/history` redirige a `/activity`. El excalidraw **no** marca los estilos.
- Estilos: `front/DESIGN.md` (los de la app). Índigo "Manga Ink" como primario, superficies frías, tarjetas blancas sin borde con sombra suave (`shadow-card`), radios 16 px tarjetas / 12 px inputs y botones (`rounded-input`) / 8 px chips, Inter (titulares en bold con tracking negativo) y JetBrains Mono para metadatos técnicos (tamaños, md5, valores). Icono de la app: `public/icon.png` (copia de `front/mobile/assets/icon.png`), con `Brand` en `components/layout/nav.tsx`.
- Colores y sombras solo con los tokens de `src/index.css` (`bg`, `card`, `subtle`, `surface`, `variant`, `fg`, `muted`, `faint`, `line`, `primary`, `accent`, `selected`, `success`, `info`, `warning`, `danger`…, `shadow-card/raised/modal/bar`), que cambian en tema oscuro (`data-theme` en `<html>`; "Sistema" sigue `prefers-color-scheme`). Nada de colores sueltos.
- Iconos solo con `Icon` (`components/icons/icons.ts`, mismos paths que móvil).
- Mensajes con `useToast`/`showError` en lugar de los `Alert` de la app.

## Plataforma (diferencias con móvil)

- Tokens y `deviceId` en `localStorage`; todas las pestañas comparten sesión (evento `storage`). El refresh, además de single-flight, va dentro de `navigator.locks` (`inkomi-refresh`) y relee el token: otra pestaña puede haberlo rotado ya.
- WebSocket: el navegador no manda cabeceras, así que el token va como subprotocolo `['bearer', token]` (lo acepta `back/api/internal/platform/httpauth` y el upgrader del módulo transactions lo devuelve). Solo la pestaña con el lock `inkomi-ws` abre el WS y sincroniza; las demás ven los cambios por la BD compartida (`BroadcastChannel`). El backoff solo se reinicia si la conexión duró >30 s (el servidor admite una conexión por usuario).
- Actividad en IndexedDB (`services/activity-db.ts`, misma API que la versión SQLite). El borrador de la lista se persiste en IndexedDB sin JSON para conservar los `File`. Preferencias en `localStorage` (el tema se aplica antes de React en `index.html`).
- Subida: `PUT` con `XMLHttpRequest` (progreso y `abort`); `beforeunload` avisa mientras sube. Necesita CORS del bucket R2 (`deploy/SERVERS.md`).
- Descarga: se pide el enlace en cada clic y se navega a él. No hay "Compartir".
- Google: Google Identity Services (botón propio de Google).
- Kobo: en Ajustes, `components/settings/kobo-card.tsx` muestra el enlace de `GET /uploads/kobo-link` (página pública de solo lectura `/k/{código}` que sirve la api) con Copiar y Generar otro (`POST /uploads/kobo-link/rotate`).
- Notificaciones: `Notification` del navegador cuando un fichero pasa a `sent` por el WS, solo en la pestaña líder y sin foco. Sin FCM web.

## Despliegue

- `Dockerfile` (build con Node, nginx sin root en 8080 con fallback a `index.html`) ; pipeline manual `.github/workflows/deploy-web.yml`, que publica `inkomi-web:latest` y el stack de `back/api/docker-compose.yml` la sirve detrás de Caddy. Mismo dominio que la API.

## Nombres y estilo

- Como en móvil: ficheros kebab-case, componentes PascalCase con export nombrado, stores `use-<dominio>.ts`. Prettier del proyecto. Commits con scope `web`: `feat(web): ...`.
