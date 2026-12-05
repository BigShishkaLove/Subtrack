import React from "react";
import { CircleAlert } from "lucide-react";

const settingsHints = {
  name: "Введите имя профиля.",
  login: "Введите логин.",
  newPassword: "Введите не менее 8 символов для нового пароля.",
  days: "Укажите целое число от 0 до 30.",
  email: "Укажите электронную почту, например name@example.com.",
  telegram:
      "Введите ID чата: от 1 до 20 цифр. Перед цифрами возможен минус.",
  whatsapp: "Введите номер с кодом страны: от 7 до 15 цифр, без пробелов.",
};

export function SettingsWarning({ id, children }) {
  return (
      <span className="settings-warning" id={id} role="alert">
      <span className="warning-icon" aria-hidden="true">
        <CircleAlert size={17} />
      </span>
      <span>{children}</span>
    </span>
  );
}

export function SettingsInput({ name, warningField, ...props }) {
  const invalid = warningField === name;
  const hintId = "settings-hint-" + name;
  return (
      <>
        <input
            {...props}
            name={name}
            aria-invalid={invalid || undefined}
            aria-describedby={invalid ? hintId : undefined}
        />
        {invalid && (
            <SettingsWarning id={hintId}>{settingsHints[name]}</SettingsWarning>
        )}
      </>
  );
}
