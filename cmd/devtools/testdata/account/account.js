// web/account.js for the test: no server, and the state it is in is the
// second word of the window's name (measure.js)
const [, state] = window.name.split(" ");
const signedIn = ["kept", "failing", "elsewhere"].includes(state);
const refuses = (status) => async () => {
  throw Object.assign(new Error("refused"), { status });
};
const nothing = () => {};

export const hasProgress = () => state !== "new" && state !== "wrong";
export const hasAccount = () => signedIn;
export const unread = () => state === "elsewhere";
export const gameElsewhere = unread;
export const knownAccount = () => state === "back";
export const accountCode = () => signedIn ? "mwqk-7d4h-n8wm-3pzg" : null;
export const savedAt = () =>
  state === "kept" ? "2026-09-28T12:34:00Z" : null;
export const failing = () => state === "failing";
export const lastAccountInfo = () => ({
  kept: { passkeyar: 12, kode: true },
  failing: { passkeyar: 0, kode: false },
  elsewhere: { passkeyar: 1, kode: true },
})[state] ?? null;
export const onOwnSite = () => true;
export const canPasskey = () => true;
export const playerName = () => ({
  kept: "Kristoffer-Aleksander",
  failing: "Wilhelmina Konstantinopolitanskaja Dahl",
})[state] ?? "";
export const setPlayerName = nothing, send = nothing;
export const makePasskey = refuses(500), makeCode = refuses(500);
export const addPasskey = refuses(500), replaceCode = refuses(500);
export const signIn = refuses(state === "back" ? 500 : 404);
export const signInWithCode = signIn;
export const accountInfo = async () => undefined;
export const signOut = async () => false;
export const classes = async () => ({ elev: ({
  kept: [{ id: "1", namn: "Musikk 2B Ungdomsskulen på Nordfjordeid" }],
  failing: [{ id: "1", namn: "Instrumentalundervisningsgruppene" }],
})[state] ?? [] });
export const joinClass = refuses(404), leaveClass = refuses(500);
