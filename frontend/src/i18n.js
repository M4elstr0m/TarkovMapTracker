import i18n from "i18next";
import { initReactI18next } from "react-i18next";

import en from "@locales/en/translation.json";
import fr from "@locales/fr/translation.json";
import de from "@locales/de/translation.json";
import es from "@locales/es/translation.json";
import pt from "@locales/pt/translation.json";
import nl from "@locales/nl/translation.json";
import pl from "@locales/pl/translation.json";
import sv from "@locales/sv/translation.json";
import fi from "@locales/fi/translation.json";
import nb from "@locales/nb/translation.json";
import ru from "@locales/ru/translation.json";
import zh from "@locales/zh/translation.json";
import ja from "@locales/ja/translation.json";

export const SUPPORTED_LOCALES = [
  "en",
  "fr",
  "de",
  "es",
  "pt",
  "nl",
  "pl",
  "sv",
  "fi",
  "nb",
  "ru",
  "zh",
  "ja",
];

i18n.use(initReactI18next).init({
  resources: {
    en: { translation: en },
    fr: { translation: fr },
    de: { translation: de },
    es: { translation: es },
    pt: { translation: pt },
    nl: { translation: nl },
    pl: { translation: pl },
    sv: { translation: sv },
    fi: { translation: fi },
    nb: { translation: nb },
    ru: { translation: ru },
    zh: { translation: zh },
    ja: { translation: ja },
  },
  lng: "en",
  fallbackLng: "en",
  interpolation: {
    escapeValue: false,
  },
});

export default i18n;
