export function authError(error) {
  return error instanceof TypeError
    ? "Сервер недоступен. Попробуйте ещё раз."
    : error.message;
}
