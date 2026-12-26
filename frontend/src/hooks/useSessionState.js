import { useState, useEffect } from "react";

const readSessionValue = (key, defaultValue) => {
  // Check if we're in a browser environment
  if (typeof window === "undefined") return defaultValue;

  const saved = sessionStorage.getItem(key);
  return saved !== null ? JSON.parse(saved) : defaultValue;
};

export function useSessionState(key, defaultValue) {
  const [value, setValue] = useState(() => readSessionValue(key, defaultValue));

  useEffect(() => {
    sessionStorage.setItem(key, JSON.stringify(value));
  }, [key, value]);

  return [value, setValue];
}
