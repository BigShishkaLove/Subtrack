export const read = (k, fallback) => {
  try {
    return JSON.parse(localStorage.getItem("subtrack." + k)) ?? fallback;
  } catch {
    return fallback;
  }
};
export const stash = (k, v) =>
  localStorage.setItem("subtrack." + k, JSON.stringify(v));
