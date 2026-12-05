import { Bell, ChartColumnIncreasing, Plus } from "lucide-react";

export const guideSteps = [
  { page: "overview", title: "Добро пожаловать в Subtrack!" },
  { page: "overview", target: "add", section: "Обзор", title: "Добавьте подписку", Icon: Plus },
  { page: "analytics", target: "period", section: "Аналитика", title: "Посмотрите расходы за год", Icon: ChartColumnIncreasing },
  { page: "settings", target: "days", section: "Настройки", title: "Выберите срок напоминания", Icon: Bell },
];
