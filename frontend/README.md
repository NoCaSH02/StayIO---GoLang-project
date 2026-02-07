# catalog-fe

React + Vite + TypeScript frontend for your Go (Gin) catalog/cart/auth backend.

## Setup
1) Copy env:
```bash
cp .env.example .env
```

2) Install + run:
```bash
npm install
npm run dev
```

## Notes
- Uses `VITE_API_BASE` to talk to the backend (default `http://localhost:8080`).
- Cart id is stored in `localStorage` as `cart_id`.
- Auth token is stored in `localStorage` as `token`.
- Admin "Add item" page currently targets `/admin/products` which in your backend is protected by `X-Admin-Key`.
  If you move product CRUD behind JWT `requireAdmin`, you can remove `VITE_ADMIN_KEY` completely.
