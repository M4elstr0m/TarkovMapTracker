import i18n from "i18next";
import { initReactI18next } from "react-i18next";

import en from "@locales/en/translation.json";
import fr from "@locales/fr/translation.json";
import zh from "@locales/zh/translation.json";
import ru from "@locales/ru/translation.json";

export const SUPPORTED_LOCALES = ["en", "fr", "zh", "ru"];

i18n.use(initReactI18next).init({
  resources: {
    en: { translation: en },
    fr: { translation: fr },
    zh: { translation: zh },
    ru: { translation: ru },
  },
  lng: "en",
  fallbackLng: "en",
  interpolation: {
    escapeValue: false,
  },
});

export default i18n;
