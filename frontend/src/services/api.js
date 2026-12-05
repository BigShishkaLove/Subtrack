export const hosted = import.meta.env.VITE_SITES_ACCOUNT === "1";

export async function api(path, method = "GET", data) {
  const response = await fetch("/api/v1/" + path, {
    method,
    headers: data ? { "Content-Type": "application/json" } : {},
    credentials: "same-origin",
    body: data ? JSON.stringify(data) : undefined,
  });
  if (response.status === 204) return null;

  const loginPage = hosted && response.headers.get("content-type")?.includes("text/html");
  const checkingCredentials = path === "login" || path === "register";
  if (!checkingCredentials && (response.status === 401 || loginPage)) {
    window.dispatchEvent(new Event("subtrack:expired"));
    throw Object.assign(new Error("Войдите в аккаунт"), { status: 401 });
  }

  const result = await response.json().catch(() => {
    throw new Error("Сервер временно недоступен");
  });
  if (!response.ok) {
    throw Object.assign(new Error(result.error || "Ошибка сервера"), {
      status: response.status,
    });
  }
  return result;
}
