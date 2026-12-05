// Where the app runs. Local install (default): the backend is on the user's own computer.
// Hosted (VITE_API_BASE set at build time): the backend runs on the LegalEase server.
// Privacy wording must match reality, so pages pick their text with here(...).
export const HOSTED = Boolean(import.meta.env.VITE_API_BASE)

// here(L, ['local en', 'local hi'], ['hosted en', 'hosted hi'])
export const here = (L, local, hosted) => (HOSTED ? L(...hosted) : L(...local))
